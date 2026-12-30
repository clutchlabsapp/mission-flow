package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestWhatCannotBeWrittenAsJSONIsNotSaved(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	if err := WriteAudit(ctx, d, AuditEntry{Action: "x", Detail: map[string]any{"a": make(chan int)}}); err == nil {
		t.Error("audited a detail that can't be written")
	}
	if err := SaveSetting(ctx, d.Write, d, "x", make(chan int), nil, time.Now()); err == nil {
		t.Error("saved a setting that can't be written")
	}
	if err := new(NavItem).UnmarshalJSON([]byte(`{"type":5}`)); err == nil {
		t.Error("read a link with no kind")
	}
}

func TestStoredValuesThatCannotBeReadAreReported(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	exec(t, d, `INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, 'gift', $2, $3)`, db.NewID(),
		`{"apiName":"gift","label":"Gift","labelPlural":"Gifts","nameField":"name","fields":[
			{"apiName":"name","label":"Name","type":"text"},
			{"apiName":"last","label":"Last","type":"rollup","rollup":{"object":"part","via":"gift","function":"last","field":"name"}}]}`, true)
	exec(t, d, `INSERT INTO views (id, name, object_api_name, definition, visibility, visible_to_profiles, is_default)
		VALUES ($1, 'All', 'gift', '{"objectApiName":"gift","columns":["name"]}', 'public', '[]', $2)`, db.NewID(), false)
	id := db.NewID()
	exec(t, d, `INSERT INTO users (id, email, password_hash, name, is_admin, is_active, mfa_pending) VALUES ($1, 'm@x.org', 'x', 'M', $2, $3, 'sealed')`,
		d.ID(id), false, true)
	page := Page{Kind: PageHome, Name: "Home", IsDefault: true}
	shown := page
	if err := SavePage(ctx, d, &shown); err != nil {
		t.Fatal(err)
	}
	exec(t, d, `INSERT INTO profiles (id, name, permissions, home_page_id) VALUES ($1, 'P', '{}', $2)`, d.ID(db.NewID()), d.ID(shown.ID))
	for name, work := range map[string]func(d *db.DB) error{
		"one object":     func(d *db.DB) error { _, err := Schema(ctx, d, "gift"); return err },
		"views":          func(d *db.DB) error { _, err := Views(ctx, d, "gift"); return err },
		"two-step setup": func(d *db.DB) error { return EnableMFA(ctx, d, id, "sealed", 1, []string{"a"}) },
		"pages":          func(d *db.DB) error { _, err := Pages(ctx, d, PageHome); return err },
		"a page":         func(d *db.DB) error { p := page; return SavePage(ctx, d, &p) },
	} {
		dbtest.Take(t, d).Sweep(t, dbtest.SweepOptions{Name: name}, func(d *db.DB) dbtest.Outcome {
			return dbtest.Outcome{Failed: work(d) != nil}
		})
	}
	exec(t, d, `UPDATE views SET visible_to_profiles = '5'`)
	if _, err := Views(ctx, d, "gift"); err == nil {
		t.Error("read a view that doesn't say who sees it")
	}
}

// A lock that is refused stops the save. SQLite, which has no such lock,
// refuses it here.
func TestAPageIsNotSavedWithoutItsLock(t *testing.T) {
	d := testdb.Migrated(t)
	if d.Flavor != db.SQLite {
		t.Skip("needs SQLite")
	}
	as := *d
	as.Flavor = db.Postgres
	if err := SavePage(context.Background(), &as, &Page{Kind: PageHome, Name: "Home", IsDefault: true}); err == nil {
		t.Error("saved a default page without the lock")
	}
}

func TestAnOlderTwoStepSetupIsNotTurnedOn(t *testing.T) {
	d := testdb.Migrated(t)
	id := db.NewID()
	exec(t, d, `INSERT INTO users (id, email, password_hash, name, is_admin, is_active, mfa_pending) VALUES ($1, 'm@x.org', 'x', 'M', $2, $3, 'newer')`,
		d.ID(id), false, true)
	if err := EnableMFA(context.Background(), d, id, "older", 1, nil); !errors.Is(err, ErrMFAChanged) {
		t.Errorf("got %v", err)
	}
}
