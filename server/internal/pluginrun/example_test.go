package pluginrun

import (
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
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

// examplePlugin is the sample plugin in examples/plugins/grants, read from
// disk as Fetch would read it from its repository.
const examplePlugin = "../../../examples/plugins/grants"

func readExample(t *testing.T) plugins.Release {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(examplePlugin, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		rel, _ := filepath.Rel(examplePlugin, path)
		files[filepath.ToSlash(rel)] = data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := plugins.ParseManifest(files[plugins.ManifestFile])
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string][]byte{}
	code := map[string]string{}
	for name, data := range files {
		if strings.HasPrefix(name, "logic/") {
			sources[name], code[name] = data, string(data)
		}
	}
	bundle, err := plugins.Bundle(sources, manifest.Logic.Entry)
	if err != nil {
		t.Fatal(err)
	}
	return plugins.Release{URL: "https://example.com/grants", Tag: "v" + manifest.Version, Commit: strings.Repeat("e", 40),
		Manifest: manifest, Files: files, Code: plugins.Code{Logic: bundle, Sources: code}}
}

func TestTheExamplePluginWorks(t *testing.T) {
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
	plan, err := installer.Plan(ctx, readExample(t))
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
	funders, grants := schema("grants__funder"), schema("grants__grant")

	// Objects and logic: an awarded grant gets a deadline; a bad amount is refused.
	arts, err := service.Create(ctx, funders, meta.Data{"name": "Arts Council"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Create(ctx, funders, meta.Data{"name": "City Fund"}, nil); err != nil {
		t.Fatal(err)
	}
	awarded, err := service.Create(ctx, grants, meta.Data{"name": "Murals", "funder": arts.ID, "amount": 5000.0, "status": "awarded"}, nil)
	if err != nil || awarded.Data["deadline"] == nil {
		t.Fatalf("awarded = %v, %v", awarded.Data, err)
	}
	if _, err := service.Create(ctx, grants, meta.Data{"name": "Bad", "amount": -1.0}, nil); err == nil {
		t.Fatal("a negative amount was saved")
	}
	if _, err := service.Create(ctx, grants, meta.Data{"name": "Pending", "status": "applied"}, nil); err != nil {
		t.Fatal(err)
	}

	// The screen: drawn, then narrowed to a funder in the background.
	links, err := runner.ScreenLinks(ctx, viewer)
	if err != nil || len(links) != 1 || links[0].Title != "Grants by funder" {
		t.Fatalf("links = %+v, %v", links, err)
	}
	first, err := runner.Screen(ctx, viewer, "grants", "overview", ScreenRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if stats := find(first.View, "stats"); stats == nil || stats.Items[0].Value != 2.0 || stats.Items[1].Value != "$5,000" {
		t.Fatalf("first draw = %s", mustJSON(first.View))
	}
	narrowed, err := runner.Screen(ctx, viewer, "grants", "overview", ScreenRequest{State: first.State, Token: first.Token,
		Event: &ScreenEvent{Handler: "pickStatus", Name: "status", Value: "applied"}})
	if err != nil {
		t.Fatal(err)
	}
	table := find(narrowed.View, "table")
	if table == nil || len(table.Rows) != 1 || table.Rows[0]["name"] != "Pending" || find(narrowed.View, "button") == nil {
		t.Fatalf("narrowed = %s", mustJSON(narrowed.View))
	}

	// A state changed in the browser is refused.
	forged := strings.Replace(narrowed.State, "applied", "awarded", 1)
	if _, err := runner.Screen(ctx, viewer, "grants", "overview", ScreenRequest{State: forged, Token: narrowed.Token}); err == nil {
		t.Fatal("a changed state was accepted")
	}
	// Someone who may not read grants sees none, though the plugin may.
	reader := &auth.Context{UserID: adminID, Name: "Reader", Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"grants__funder": {Read: true, ViewAll: true}}}}
	limited, err := runner.Screen(ctx, reader, "grants", "overview", ScreenRequest{})
	if err == nil {
		t.Fatalf("a viewer without grants drew %s", mustJSON(limited.View))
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
		`[{"type":"script"}]`:                        "unknown screen piece",
		`[{"type":"text","html":"<b>x</b>"}]`:        "unknown field",
		`[{"type":"button","onClick":"a b"}]`:        "handler's name",
		`[{"type":"text","tone":"neon"}]`:            "unknown tone",
		`{"type":"text"}`:                            "list of screen pieces",
		`[{"type":"row","children":[{"type":"x"}]}]`: "unknown screen piece",
	} {
		if _, err := readView(json.RawMessage(raw)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", raw, err, want)
		}
	}
	nodes, err := readView(json.RawMessage(`[{"type":"heading","text":"Hi","level":9}]`))
	if err != nil || nodes[0].Level != 2 {
		t.Errorf("a heading's level = %+v, %v", nodes, err)
	}
}
