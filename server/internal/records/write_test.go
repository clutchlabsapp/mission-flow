package records

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func countRows(t *testing.T, f *fixture, query string, args ...any) int {
	t.Helper()
	var n int
	if err := f.d.Read.QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCreateSavesSealsIndexesAndLogs(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	created, err := s.Create(ctx, f.schemas["account"], meta.Data{"name": "Initech", "tier": "bronze", "pin": "9999"}, &[]string{otherID}[0])
	if err != nil {
		t.Fatal(err)
	}
	if created.Data["name"] != "Initech" || created.Data["pin"] != "9999" || *created.OwnerID != meID || created.CreatedAt == nil {
		t.Errorf("created = %+v", created)
	}
	var stored string
	f.d.Read.QueryRowContext(ctx, `SELECT data FROM records WHERE id = $1`, f.d.ID(created.ID)).Scan(&stored)
	if strings.Contains(stored, "9999") || strings.Contains(stored, "bronze") {
		t.Errorf("stored = %s (pin should be sealed, hidden tier ignored)", stored)
	}
	if countRows(t, f, `SELECT COUNT(*) FROM events WHERE type = 'created' AND record_id = $1`, f.d.ID(created.ID)) != 1 {
		t.Error("no created event")
	}
	if page, _ := s.List(ctx, f.schemas["account"], ListQuery{Search: "nitec"}); page.Total != 1 {
		t.Error("new record is not searchable")
	}

	admin := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: meID, IsAdmin: true}}
	given, err := admin.Create(ctx, f.schemas["account"], meta.Data{"name": "Hooli"}, &[]string{strings.ToLower(otherID)}[0])
	if err != nil || *given.OwnerID != otherID {
		t.Errorf("admin owner = %+v, %v", given, err)
	}
	if _, err := admin.Create(ctx, f.schemas["account"], meta.Data{"name": "X"}, &[]string{"nobody"}[0]); err == nil {
		t.Error("an unknown owner was accepted")
	}
}

func TestCreateIsRefusedWholeOnAnyProblem(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	before := countRows(t, f, `SELECT COUNT(*) FROM records`)
	_, err := f.as(meID, nil).Create(ctx, f.schemas["contact"], meta.Data{"account": "0F8FAD5B-D9CB-469F-A165-000000000000"}, nil)
	var failure api.ValidationFailure
	if !errors.As(err, &failure) || len(failure.Errors) != 1 {
		t.Errorf("err = %v", err)
	}
	readOnly := f.as(meID, map[string]meta.ObjectPermission{"contact": {Read: true}})
	if _, err := readOnly.Create(ctx, f.schemas["contact"], meta.Data{"name": "X"}, nil); api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("without create: %v", err)
	}
	if countRows(t, f, `SELECT COUNT(*) FROM records`) != before || countRows(t, f, `SELECT COUNT(*) FROM events`) != 0 {
		t.Error("a refused create left something behind")
	}
}

func TestUpdateChangesOnlyWhatWasGiven(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	updated, err := s.Update(ctx, f.schemas["account"], strings.ToLower(f.mine), meta.Data{"name": "Acme Ltd"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Data["name"] != "Acme Ltd" || updated.Data["pin"] != "1234" {
		t.Errorf("updated = %+v", updated.Data)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM field_history WHERE change_type = 'updated' AND field_api_name = 'name'`); n != 1 {
		t.Errorf("history rows = %d", n)
	}
	if _, err := s.Update(ctx, f.schemas["account"], f.mine, meta.Data{"name": "Acme Ltd"}, nil); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM events`); n != 1 {
		t.Errorf("a save that changed nothing was logged: %d events", n)
	}
	if _, err := s.Update(ctx, f.schemas["account"], f.theirs, meta.Data{"name": "Mine now"}, nil); api.StatusOf(err) != http.StatusNotFound && api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("their account: %v", err)
	}
	if _, err := s.Update(ctx, f.schemas["contact"], f.toMine, meta.Data{"name": "Z"}, nil); api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("someone else's contact: %v", err)
	}
	if _, err := s.Update(ctx, f.schemas["account"], f.mine, meta.Data{"name": ""}, nil); err == nil {
		t.Error("a required field was cleared")
	}
}

func TestUpdateReassignsOnlyWithModifyAll(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	same, _ := s.Update(ctx, f.schemas["account"], f.mine, meta.Data{}, &[]string{otherID}[0])
	if *same.OwnerID != meID {
		t.Error("a standard user reassigned a record")
	}
	boss := f.as(meID, map[string]meta.ObjectPermission{"account": {Read: true, Edit: true, ModifyAll: true}})
	moved, err := boss.Update(ctx, f.schemas["account"], f.mine, meta.Data{}, &[]string{otherID}[0])
	if err != nil || *moved.OwnerID != otherID {
		t.Fatalf("moved = %+v, %v", moved, err)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM field_history WHERE change_type = 'ownerChanged'`); n != 1 {
		t.Errorf("owner history = %d", n)
	}
}

func TestWriteRollsBackEveryRecordTogether(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	before := countRows(t, f, `SELECT COUNT(*) FROM records`)
	err := s.Write(ctx, "batch", func(tx *db.Tx) error {
		if _, err := s.CreateIn(ctx, tx, f.schemas["account"], meta.Data{"name": "First"}, nil); err != nil {
			return err
		}
		_, err := s.CreateIn(ctx, tx, f.schemas["account"], meta.Data{}, nil)
		return err
	})
	if err == nil {
		t.Fatal("the second create should have failed")
	}
	if countRows(t, f, `SELECT COUNT(*) FROM records`) != before {
		t.Error("the first create survived the failed batch")
	}
}
