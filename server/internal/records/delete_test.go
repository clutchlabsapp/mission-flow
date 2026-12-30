package records

import (
	"context"
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func live(t *testing.T, f *fixture, id string) bool {
	return countRows(t, f, `SELECT COUNT(*) FROM records WHERE id = $1 AND deleted_at IS NULL`, f.d.ID(id)) == 1
}

func TestDeleteAppliesEachLookupsRule(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	child := f.insert(t, "account", meID, meta.Data{"name": "Child", "parent": f.mine}, 5)
	// A cycle: the parent also points at its child.
	exec(t, f.d, `UPDATE records SET data = $1 WHERE id = $2`, `{"name":"Acme","parent":"`+child+`"}`, f.d.ID(f.mine))
	note := f.insert(t, "note", meID, meta.Data{"title": "Hello", "account": f.mine}, 6)

	if err := s.Delete(ctx, f.schemas["account"], f.mine); err != nil {
		t.Fatal(err)
	}
	if live(t, f, f.mine) || live(t, f, child) || live(t, f, f.toMine) {
		t.Error("cascade left a record behind")
	}
	if !live(t, f, note) || !live(t, f, f.theirs) {
		t.Error("cascade went too far")
	}
	got, err := s.Get(ctx, f.schemas["note"], note)
	if err != nil || got.Data["account"] != nil || got.Data["title"] != "Hello" {
		t.Errorf("note = %+v, %v", got.Data, err)
	}
	batch := countRows(t, f, `SELECT COUNT(*) FROM records WHERE delete_batch = $1`, f.d.ID(f.mine))
	if batch != 3 {
		t.Errorf("batch holds %d records", batch)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM events WHERE type = 'deleted'`); n != 3 {
		t.Errorf("deleted events = %d", n)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM events WHERE type = 'updated'`); n != 1 {
		t.Errorf("cleared lookups logged = %d", n)
	}
	if err := s.Delete(ctx, f.schemas["account"], f.mine); api.StatusOf(err) != http.StatusNotFound {
		t.Errorf("deleting twice: %v", err)
	}
}

func TestRestrictUndoesTheWholeDelete(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	f.insert(t, "task", meID, meta.Data{"title": "Call", "contact": f.toMine}, 5)
	err := s.Delete(ctx, f.schemas["account"], f.mine)
	if api.StatusOf(err) != http.StatusConflict || err.Error() != "Cannot delete: 1 Tasks still reference this record" {
		t.Fatalf("err = %v", err)
	}
	if !live(t, f, f.mine) || !live(t, f, f.toMine) {
		t.Error("a refused delete removed records")
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM events`); n != 0 {
		t.Errorf("a refused delete logged %d events", n)
	}
}

func TestDeleteNeedsPermission(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.as(meID, nil).Delete(ctx, f.schemas["contact"], f.toMine); api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("someone else's record: %v", err)
	}
	noDelete := f.as(meID, map[string]meta.ObjectPermission{"contact": {Read: true, Edit: true}})
	if err := noDelete.Delete(ctx, f.schemas["contact"], f.toTheirs); api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("without delete: %v", err)
	}
}
