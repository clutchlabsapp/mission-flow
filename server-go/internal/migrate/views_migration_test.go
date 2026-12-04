package migrate

import (
	"context"
	"testing"
)

// A database from before views had saved reports; each becomes a shared
// view of the object it named, with the view defaults filled in.
func TestReportsBecomeSharedViews(t *testing.T) {
	ctx := context.Background()
	d := openSQLite(t)
	all := All(noDefaultViews)
	if _, err := Run(ctx, d, all[:6]); err != nil {
		t.Fatal(err)
	}
	_, err := d.Write.Exec(`INSERT INTO reports (id, name, definition) VALUES
		('0B3C1E2A-9F7A-4C55-8E1D-2A6B4C3D5E6F', 'Open deals', '{"objectApiName":"deal","columns":["name"]}')`)
	if err != nil {
		t.Fatal(err)
	}
	ensured := false
	all = All(func(context.Context, *Tx) error { ensured = true; return nil })
	if _, err := Run(ctx, d, all); err != nil {
		t.Fatal(err)
	}
	var object, visibility, profiles, definition string
	err = d.Read.QueryRow(`SELECT object_api_name, visibility, visible_to_profiles, definition FROM views
		WHERE id = '0B3C1E2A-9F7A-4C55-8E1D-2A6B4C3D5E6F'`).Scan(&object, &visibility, &profiles, &definition)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"objectApiName":"deal","columns":["name"],"filters":[],"sorts":[],"rowLimit":500,"summarizeBy":[],"aggregates":[],"showRows":true}`
	if object != "deal" || visibility != "shared" || profiles != "[]" || definition != want {
		t.Errorf("%s %s %s %s", object, visibility, profiles, definition)
	}
	if !ensured {
		t.Error("existing objects were not given default views")
	}
}
