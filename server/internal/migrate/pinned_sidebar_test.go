package migrate

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
)

// The pages people pinned above their sidebar keep their order when the
// column is renamed.
func TestSidebarPinsSurviveTheRename(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	all := All()
	var before []Migration
	for i, m := range all {
		if m.Name == "0031_pinned_sidebar" {
			before, all = all[:i], all[:i+1]
		}
	}
	if before == nil {
		t.Fatal("there is no 0031_pinned_sidebar migration")
	}
	if _, err := Run(ctx, d, before); err != nil {
		t.Fatal(err)
	}
	user := db.NewID()
	const pins = `[{"type":"view","ref":"5FECF18C-C5E5-470E-95B2-9E1920D9D189"},{"type":"help","ref":"forms"}]`
	if _, err := d.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active, pins) VALUES ($1, 'p@x', 'h', 'P', FALSE, TRUE, $2)`,
		d.ID(user), pins); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(ctx, d, all); err != nil {
		t.Fatal(err)
	}
	var kept string
	if err := d.Read.QueryRow(`SELECT pinned_sidebar FROM users WHERE id = $1`, d.ID(user)).Scan(&kept); err != nil {
		t.Fatal(err)
	}
	// Compared as JSON, since Postgres may space it out differently.
	var want, got any
	if err := json.Unmarshal([]byte(pins), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(kept), &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("pinned_sidebar = %s (%v)", kept, err)
	}
}
