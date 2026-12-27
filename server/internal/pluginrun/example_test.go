package pluginrun

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// The plugin in testdata/loans is read from its files, as an install reads one
// from its repository, and then used.
func TestAPluginWorksFromItsFiles(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, 'a@b.c', 'x', 'Admin', $2, $3)`,
		d.ID(adminID), true, true); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	admin := objects.Admin{DB: d, Cipher: &cipher.Cipher{}, Log: log}
	installer := plugins.Installer{DB: d, Objects: admin}
	release, err := plugins.ReadRelease(os.DirFS("testdata/loans"), "https://example.com/loans")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := installer.Plan(ctx, release)
	if err != nil {
		t.Fatal(err)
	}
	plan.Enabled = true
	if _, err := installer.Install(ctx, plan, nil); err != nil {
		t.Fatal(err)
	}
	runner := &Runner{DB: d, Cipher: &cipher.Cipher{}, Log: log}
	viewer := &auth.Context{UserID: adminID, Name: "Admin", IsAdmin: true}
	service := runner.Service(viewer)
	schema := func(name string) meta.ObjectSchema {
		found, err := admin.Find(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		return found.Schema
	}
	items, loans := schema("loans__item"), schema("loans__loan")

	// Objects and logic: a loan that goes out gets a due date; a bad deposit is refused.
	tent, err := service.Create(ctx, items, meta.Data{"name": "Tent"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := service.Create(ctx, loans, meta.Data{"name": "Camp", "item": tent.ID, "deposit": 50.0, "status": "out"}, nil)
	if err != nil || out.Data["dueDate"] == nil {
		t.Fatalf("out = %v, %v", out.Data, err)
	}
	if _, err := service.Create(ctx, loans, meta.Data{"name": "Bad", "deposit": -1.0}, nil); err == nil {
		t.Fatal("a negative deposit was saved")
	}
	if _, err := service.Create(ctx, loans, meta.Data{"name": "Fair", "status": "reserved"}, nil); err != nil {
		t.Fatal(err)
	}

	// The screen: drawn, then narrowed to a status in the background.
	links, err := runner.ScreenLinks(ctx, viewer)
	if err != nil || len(links) != 1 || links[0].Title != "Loans by status" {
		t.Fatalf("links = %+v, %v", links, err)
	}
	first, err := runner.Screen(ctx, viewer, "loans", "overview", ScreenRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if stats := find(first.View, "stats"); stats == nil || stats.Items[0].Value != 2.0 || stats.Items[1].Value != "$50" {
		t.Fatalf("first draw = %s", mustJSON(first.View))
	}
	narrowed, err := runner.Screen(ctx, viewer, "loans", "overview", ScreenRequest{State: first.State, Token: first.Token,
		Event: &ScreenEvent{Handler: "pickStatus", Name: "status", Value: "out"}})
	if err != nil {
		t.Fatal(err)
	}
	table := find(narrowed.View, "table")
	if table == nil || len(table.Rows) != 1 || table.Rows[0]["name"] != "Camp" || table.Rows[0]["item"] != "Tent" || find(narrowed.View, "button") == nil {
		t.Fatalf("narrowed = %s", mustJSON(narrowed.View))
	}

	// A state changed in the browser is refused.
	forged := strings.Replace(narrowed.State, "out", "reserved", 1)
	if forged == narrowed.State {
		t.Fatalf("nothing to forge in %s", narrowed.State)
	}
	if _, err := runner.Screen(ctx, viewer, "loans", "overview", ScreenRequest{State: forged, Token: narrowed.Token}); err == nil {
		t.Fatal("a changed state was accepted")
	}
	// Someone who may not read loans sees none, though the plugin may.
	reader := &auth.Context{UserID: adminID, Name: "Reader", Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"loans__item": {Read: true, ViewAll: true}}}}
	limited, err := runner.Screen(ctx, reader, "loans", "overview", ScreenRequest{})
	if err == nil {
		t.Fatalf("a viewer without loans drew %s", mustJSON(limited.View))
	}
}

func find(nodes []Node, kind string) *Node {
	for i := range nodes {
		if nodes[i].Type == kind {
			return &nodes[i]
		}
		if found := find(nodes[i].Children, kind); found != nil {
			return found
		}
	}
	return nil
}

func mustJSON(v any) string {
	out, _ := json.Marshal(v)
	return string(out)
}

func TestScreenViewsAreChecked(t *testing.T) {
	for raw, want := range map[string]string{
		`[{"type":"script"}]`:                                                     "unknown screen piece",
		`[{"type":"text","html":"<b>x</b>"}]`:                                     "unknown field",
		`[{"type":"button","onClick":"a b"}]`:                                     "handler's name",
		`[{"type":"text","tone":"neon"}]`:                                         "unknown tone",
		`{"type":"text"}`:                                                         "list of screen pieces",
		`[{"type":"row","children":[{"type":"x"}]}]`:                              "unknown screen piece",
		`[{"type":"kanban","field":"stage","lanes":[{"value":"a","label":"A"}]}]`: "needs columns",
		`[{"type":"kanban","columns":[{"key":"name","label":"Name"}],"lanes":[{"value":"a","label":"A"}]}]`:                          "field to place",
		`[{"type":"kanban","columns":[{"key":"name","label":"Name"}],"field":"stage"}]`:                                              "needs lanes",
		`[{"type":"calendar","columns":[{"key":"name","label":"Name"}]}]`:                                                            "field to place",
		`[{"type":"grid","columns":[{"key":"name","label":"Name"}],"onSave":"save"}]`:                                                "needs a name",
		`[{"type":"grid","name":"g","columns":[{"key":"name","label":"Name"}],"onSave":"a b"}]`:                                      "handler's name",
		`[{"type":"grid","columns":[{"key":"name","label":"Name","edit":true,"inputType":"colour"}]}]`:                               "unknown input type",
		`[{"type":"calendar","columns":[{"key":"name","label":"Name"}],"field":"day","rows":[{"name":"No id","day":"2027-01-01"}]}]`: "needs an id",
	} {
		if _, err := readView(json.RawMessage(raw)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", raw, err, want)
		}
	}
	nodes, err := readView(json.RawMessage(`[{"type":"heading","text":"Hi","level":9}]`))
	if err != nil || nodes[0].Level != 2 {
		t.Errorf("a heading's level = %+v, %v", nodes, err)
	}
	// One of each new part, as a plugin would draw it.
	nodes, err = readView(json.RawMessage(`[
		{"type":"kanban","name":"board","object":"grants__grant","field":"stage","onMove":"move",
		 "lanes":[{"value":"draft","label":"Draft"},{"value":"sent","label":"Sent"}],
		 "columns":[{"key":"name","label":"Grant"},{"key":"amount","label":"Amount"}],
		 "rows":[{"id":"1","name":"Arts","stage":"draft","amount":500}]},
		{"type":"calendar","field":"due","end":"until","columns":[{"key":"name","label":"Grant"}],
		 "rows":[{"id":"1","name":"Arts","due":"2027-03-01T15:00:00Z"}]},
		{"type":"grid","name":"rows","onSave":"save","errors":{"1":"Too much"},
		 "columns":[{"key":"name","label":"Grant","edit":true},{"key":"amount","label":"Amount","edit":true,"inputType":"number"},
		  {"key":"stage","label":"Stage","edit":true,"options":[{"value":"draft","label":"Draft"}]}],
		 "rows":[{"id":"1","name":"Arts","amount":500,"stage":"draft"}]}]`))
	if err != nil || len(nodes) != 3 || nodes[0].Lanes[1].Label != "Sent" || nodes[1].End != "until" ||
		!nodes[2].Columns[1].Edit || nodes[2].Errors["1"] != "Too much" {
		t.Errorf("kanban, calendar and grid = %+v, %v", nodes, err)
	}
}
