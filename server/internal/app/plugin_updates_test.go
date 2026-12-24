package app

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// releasedPlugins serves several releases of one plugin, each with its own
// object file and commit.
type releasedPlugins struct {
	fields map[string]string
	fails  error
}

func (f *releasedPlugins) Releases(context.Context, string, string) ([]string, error) {
	var tags []string
	for _, tag := range []string{"v2.0.0", "v1.0.0"} {
		if _, ok := f.fields[tag]; ok {
			tags = append(tags, tag)
		}
	}
	return tags, f.fails
}

func (f *releasedPlugins) Fetch(_ context.Context, repoURL, tag, _ string) (plugins.Release, error) {
	file := strings.Replace(fakeFunder, `"type": "text"}`, `"type": "text"}`+f.fields[tag], 1)
	return plugins.Release{URL: repoURL, Tag: tag, Commit: commitOf(tag), Manifest: plugins.Manifest{Format: 1, ID: "grants", Name: "Grants",
		Version: tag[1:], Setup: plugins.Setup{Objects: []string{"funder.json"}}}, Files: map[string][]byte{"funder.json": []byte(file)}}, f.fails
}

func commitOf(tag string) string { return strings.Repeat(tag[1:2], 40) }

func TestPluginUpdates(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	source := &releasedPlugins{fields: map[string]string{"v1.0.0": ""}}
	a.PluginSource = source
	admin := &auth.Context{UserID: adaID, Email: "ada@example.com", IsAdmin: true}
	var updates []pluginUpdate
	ok := func(method, path, body string, out any) {
		t.Helper()
		if out == &updates {
			updates = nil
		}
		if w := callAs(t, a, admin, method, path, body, out); w.Code != http.StatusOK {
			t.Fatalf("%s %s = %d %s", method, path, w.Code, w.Body)
		}
	}
	refused := func(status int, method, path, body, says string) {
		t.Helper()
		if w := callAs(t, a, admin, method, path, body, nil); w.Code != status || !strings.Contains(w.Body.String(), says) {
			t.Errorf("%s %s = %d %s", method, path, w.Code, w.Body)
		}
	}
	install := func(tag string) string {
		return `{"repository": "github.com/acme/grants", "tag": "` + tag + `", "commit": "` + commitOf(tag) + `"}`
	}
	ok("POST", "/api/admin/plugins/install", install("v1.0.0"), nil)

	// The object it added is locked, but for what administrators add.
	const object = "/api/admin/objects/grants__funder"
	var owner plugins.Owner
	ok("GET", object+"/plugin", "", &owner)
	if owner.Name != "Grants" || !owner.Known || strings.Join(owner.Fields, " ") != "name" {
		t.Errorf("owner = %+v", owner)
	}
	definition := func(name, more string) string {
		return `{"apiName": "grants__funder", "label": "Funder", "labelPlural": "Funders", "nameField": "name", "sharingModel": "private",
			"fields": [{"apiName": "name", "label": "` + name + `", "type": "text"}` + more + `]}`
	}
	const stage = `, {"apiName": "stage", "label": "Our stage", "type": "text"}`
	refused(http.StatusConflict, "PUT", object, definition("Renamed", ""), "came with the plugin Grants")
	refused(http.StatusConflict, "DELETE", object, "", "remove the plugin")
	refused(http.StatusConflict, "DELETE", object+"/fields/name", "", "came with the plugin")
	refused(http.StatusConflict, "POST", object+"/fields/name/rename", `{"apiName": "title"}`, "came with the plugin")
	ok("PUT", object, definition("Name", stage), nil)
	ok("POST", "/api/records/grants__funder", `{"data": {"name": "Acme", "stage": "lots"}}`, nil)

	// Nothing newer yet.
	ok("GET", "/api/admin/plugin-updates", "", &updates)
	if len(updates) != 0 {
		t.Errorf("before a check = %+v", updates)
	}
	ok("POST", "/api/admin/plugins/check-updates", "", &updates)
	if len(updates) != 1 || updates[0].Tag != "" || updates[0].Problem != "" || updates[0].CheckedAt.IsZero() {
		t.Errorf("nothing newer = %+v", updates)
	}

	// A release that wants the name of the custom field.
	source.fields["v2.0.0"] = `, {"apiName": "stage", "label": "Stage", "type": "text"}`
	ok("POST", "/api/admin/plugins/check-updates", "", &updates)
	if u := updates[0]; u.Tag != "v2.0.0" || u.From != "v1.0.0" || u.Commit != commitOf("v2.0.0") || len(u.Problems) != 1 || u.Problems[0].Kind != plugins.ProblemName {
		t.Fatalf("a conflict = %+v", u)
	}
	refused(http.StatusConflict, "POST", "/api/admin/plugins/install", install("v2.0.0"), "Rename or delete the custom field first")
	refused(http.StatusBadRequest, "POST", object+"/fields/stage/rename", `{"apiName": "no spaces"}`, "")
	refused(http.StatusNotFound, "POST", object+"/fields/nothing/rename", `{"apiName": "x"}`, "")
	ok("POST", object+"/fields/stage/rename", `{"apiName": "our_stage"}`, nil)
	ok("GET", "/api/admin/plugin-updates", "", &updates)
	if len(updates[0].Problems) != 0 || len(updates[0].Changes) != 1 {
		t.Errorf("after renaming = %+v", updates[0])
	}
	var preview pluginPreview
	ok("POST", "/api/admin/plugins/preview", install("v2.0.0"), &preview)
	if !preview.Update || preview.From != "v1.0.0" || len(preview.Changes) != 1 {
		t.Errorf("preview = %+v", preview)
	}
	ok("POST", "/api/admin/plugins/install", install("v2.0.0"), nil)
	ok("GET", "/api/admin/plugin-updates", "", &updates)
	if updates[0].Tag != "" {
		t.Errorf("after updating = %+v", updates[0])
	}
	var records struct {
		Records []struct{ Data map[string]any }
	}
	ok("GET", "/api/records/grants__funder", "", &records)
	if len(records.Records) != 1 || records.Records[0].Data["our_stage"] != "lots" {
		t.Errorf("records = %+v", records)
	}
	ok("DELETE", object+"/fields/our_stage", "", nil)
	refused(http.StatusNotFound, "DELETE", object+"/fields/our_stage", "", "not a field")
	var logged int
	if err := a.DB.Read.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = 'plugin.updated'`).Scan(&logged); err != nil || logged != 1 {
		t.Errorf("logged %d updates, %v", logged, err)
	}
}

func TestUpdatesThatCannotBeRead(t *testing.T) {
	a := testApp(t, config.Config{PluginCatalogURL: "https://example.com/plugins.yaml"})
	seedAda(t, a, "x")
	source := &releasedPlugins{fields: map[string]string{"v1.0.0": "", "v2.0.0": ""}}
	a.PluginSource = source
	list := strings.NewReplacer("v1.0.0", "v2.0.0", strings.Repeat("a", 40), commitOf("v2.0.0")).Replace(catalogYAML)
	var listFails error
	a.FetchCatalog = func(context.Context, string) ([]byte, error) { return []byte(list), listFails }
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/install",
		`{"repository": "github.com/acme/grants", "tag": "v1.0.0", "commit": "`+commitOf("v1.0.0")+`"}`, nil); w.Code != http.StatusOK {
		t.Fatal(w.Body)
	}
	ctx := context.Background()
	check := func() pluginUpdate {
		t.Helper()
		if err := a.DailyPluginCheck(ctx); err != nil {
			t.Fatal(err)
		}
		all, err := a.updatesFor(ctx, admin)
		if err != nil || len(all) != 1 {
			t.Fatal(all, err)
		}
		return all[0]
	}
	if u := check(); u.Tag != "v2.0.0" || u.Problem != "" {
		t.Errorf("listed = %+v", u)
	}
	// The tag points to other code than the catalog's reviewers read.
	list = strings.Replace(list, commitOf("v2.0.0"), strings.Repeat("e", 40), 1)
	if u := check(); u.Tag != "v2.0.0" || !strings.Contains(u.Problem, "no longer the code") {
		t.Errorf("moved = %+v", u)
	}
	source.fails = errors.New("no answer")
	if u := check(); u.Problem != "no answer" {
		t.Errorf("no answer = %+v", u)
	}
	listFails = errors.New("offline")
	if u := check(); u.Problem != "no answer" {
		t.Errorf("no catalog either = %+v", u)
	}
	// A server set not to use the catalog asks nobody on its own.
	source.fails = nil
	a.Config.PluginCatalogURL = ""
	if u := check(); u.Problem != "no answer" {
		t.Errorf("checked anyway = %+v", u)
	}
	if err := a.CheckPluginUpdates(ctx); err != nil {
		t.Fatal(err)
	}
	if all, _ := a.updatesFor(ctx, admin); all[0].Tag != "v2.0.0" || all[0].Problem != "" {
		t.Errorf("asked by hand = %+v", all[0])
	}
	// A plugin from before its fields were kept is read again.
	if _, err := a.DB.Write.Exec(`UPDATE plugins SET shipped = NULL`); err != nil {
		t.Fatal(err)
	}
	if err := a.CheckPluginUpdates(ctx); err != nil {
		t.Fatal(err)
	}
	if owner, err := a.pluginInstaller().Owner(ctx, "grants__funder"); err != nil || !owner.Known {
		t.Errorf("owner = %+v, %v", owner, err)
	}
}

func TestOnlyThoseWhoMaySeeRecordsSeeWhatDoesNotFit(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	source := &releasedPlugins{fields: map[string]string{
		"v1.0.0": `, {"apiName": "size", "label": "Size", "type": "text"}`, "v2.0.0": `, {"apiName": "size", "label": "Size", "type": "number"}`}}
	a.PluginSource = source
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	body := func(tag string) string {
		return `{"repository": "github.com/acme/grants", "tag": "` + tag + `", "commit": "` + commitOf(tag) + `"}`
	}
	callAs(t, a, admin, "POST", "/api/admin/plugins/install", body("v1.0.0"), nil)
	callAs(t, a, admin, "POST", "/api/records/grants__funder", `{"data": {"name": "Hidden Name", "size": "vast"}}`, nil)
	some := func(object meta.ObjectPermission, fields map[string]meta.FieldAccess) *auth.Context {
		return &auth.Context{UserID: adaID, Permissions: meta.PermissionSet{AdminTypes: []meta.AdminType{meta.AdminPlugins},
			Objects: map[string]meta.ObjectPermission{"grants__funder": object}, Fields: fields}}
	}
	for name, c := range map[string]struct {
		caller *auth.Context
		sees   bool
	}{
		"an administrator":              {admin, true},
		"no access":                     {some(meta.ObjectPermission{}, nil), false},
		"only some records":             {some(meta.ObjectPermission{Read: true}, nil), false},
		"every record":                  {some(meta.ObjectPermission{Read: true, ViewAll: true}, nil), true},
		"every record, not the field":   {some(meta.ObjectPermission{Read: true, ViewAll: true}, map[string]meta.FieldAccess{"grants__funder.size": meta.FieldHidden}), false},
		"every record, not their names": {some(meta.ObjectPermission{Read: true, ViewAll: true}, map[string]meta.FieldAccess{"grants__funder.name": meta.FieldHidden}), false},
	} {
		w := callAs(t, a, c.caller, "POST", "/api/admin/plugins/preview", body("v2.0.0"), nil)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"count":1`) ||
			strings.Contains(w.Body.String(), "vast") != c.sees || strings.Contains(w.Body.String(), "Hidden Name") != c.sees {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
}

func TestDeletingFieldsByLeavingThemOutIsConfirmed(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	pet := func(more string) string {
		return `{"apiName": "pet", "label": "Pet", "labelPlural": "Pets", "nameField": "name", "sharingModel": "publicRead",
			"fields": [{"apiName": "name", "label": "Name", "type": "text"}` + more + `]}`
	}
	const toys = `, {"apiName": "toys", "label": "Toys", "type": "repeat", "fields": [{"apiName": "kind", "label": "Kind", "type": "text"}%s]}`
	both, one := strings.Replace(toys, "%s", `, {"apiName": "cost", "label": "Cost", "type": "number"}`, 1), strings.Replace(toys, "%s", "", 1)
	if w := callAs(t, a, admin, "POST", "/api/admin/objects", pet(both+`, {"apiName": "age", "label": "Age", "type": "number"}`), nil); w.Code != http.StatusOK {
		t.Fatal(w.Body)
	}
	for _, c := range []struct {
		query, body string
		status      int
	}{
		{"", pet(one), http.StatusConflict}, {"?deleteFields=age", pet(one), http.StatusConflict}, {"?deleteFields=toys.cost", pet(one), http.StatusConflict},
		{"?deleteFields=age,toys.cost", pet(one), http.StatusOK}, {"", pet(one), http.StatusOK},
	} {
		if w := callAs(t, a, admin, "PUT", "/api/admin/objects/pet"+c.query, c.body, nil); w.Code != c.status {
			t.Errorf("%q = %d %s", c.query, w.Code, w.Body)
		}
	}
}

// serverPlugins offers a plugin whose second release needs a server.
type serverPlugins struct{ releasedPlugins }

func (f *serverPlugins) Fetch(ctx context.Context, repoURL, tag, token string) (plugins.Release, error) {
	release, err := f.releasedPlugins.Fetch(ctx, repoURL, tag, token)
	if tag == "v2.0.0" {
		release.Manifest.SignIn = &plugins.SignIn{Label: "Example"}
	}
	return release, err
}

func TestTheDesktopAppRefusesPluginsThatNeedAServer(t *testing.T) {
	a := testApp(t, config.Config{PluginCatalogURL: "https://example.com/plugins.yaml"})
	seedAda(t, a, "x")
	a.PluginSource = &serverPlugins{releasedPlugins{fields: map[string]string{"v1.0.0": "", "v2.0.0": ""}}}
	a.FetchCatalog = func(context.Context, string) ([]byte, error) {
		return []byte(strings.Replace(catalogYAML, "    repo:", "    server: true\n    repo:", 1)), nil
	}
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	body := func(tag string) string {
		return `{"repository": "github.com/acme/grants", "tag": "` + tag + `", "commit": "` + commitOf(tag) + `"}`
	}
	preview := func(tag string) (out pluginPreview) {
		t.Helper()
		if w := callAs(t, a, admin, "POST", "/api/admin/plugins/preview", body(tag), &out); w.Code != http.StatusOK {
			t.Fatalf("preview = %d %s", w.Code, w.Body)
		}
		return out
	}
	var catalog pluginCatalog
	callAs(t, a, admin, "GET", "/api/admin/plugin-catalog", "", &catalog)
	if len(preview("v2.0.0").NoDesktop) != 0 || len(catalog.Plugins) == 0 || catalog.Plugins[0].NoDesktop {
		t.Errorf("on a server: %+v", catalog)
	}

	a.Config.Desktop = true
	if got := preview("v2.0.0").NoDesktop; len(got) != 1 || got[0] != plugins.NeedsSignIn {
		t.Errorf("needs %v", got)
	}
	callAs(t, a, admin, "GET", "/api/admin/plugin-catalog", "", &catalog)
	if !catalog.Plugins[0].NoDesktop {
		t.Errorf("listed as %+v", catalog.Plugins[0])
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/install", body("v2.0.0"), nil); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "desktop") {
		t.Errorf("installed: %d %s", w.Code, w.Body)
	}
	// The release before it works, and stays when the newer one doesn't.
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/install", body("v1.0.0"), nil); w.Code != http.StatusOK {
		t.Fatalf("install = %d %s", w.Code, w.Body)
	}
	var updates []pluginUpdate
	a.Config.PluginCatalogURL = ""
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/check-updates", "{}", &updates); w.Code != http.StatusOK || len(updates) != 1 ||
		!strings.Contains(updates[0].Problem, "desktop") {
		t.Errorf("updates = %d %+v", w.Code, updates)
	}
}
