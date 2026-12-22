package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// fakePlugins serves one plugin's releases without a repository.
type fakePlugins struct {
	commit string
	token  string
}

const fakeFunder = `{"apiName": "grants__funder", "label": "Funder", "labelPlural": "Funders", "nameField": "name",
	"fields": [{"apiName": "name", "label": "Name", "type": "text"}]}`

func (f *fakePlugins) Releases(_ context.Context, repoURL, token string) ([]string, error) {
	f.token = token
	return []string{"v1.0.0"}, nil
}

func (f *fakePlugins) Fetch(_ context.Context, repoURL, tag, token string) (plugins.Release, error) {
	return plugins.Release{URL: repoURL, Tag: tag, Commit: f.commit,
		Manifest: plugins.Manifest{Format: 1, ID: "grants", Name: "Grants", Version: "1.0.0",
			Setup: plugins.Setup{Objects: []string{"funder.json"}}, Logic: &plugins.Logic{Entry: "logic/index.js"}},
		Files: map[string][]byte{"funder.json": []byte(fakeFunder)},
		Code:  plugins.Code{Logic: "var __plugin = {}", Sources: map[string]string{"logic/index.js": "export {}"}}}, nil
}

func TestPluginRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	source := &fakePlugins{commit: strings.Repeat("a", 40)}
	a.PluginSource = source
	admin := &auth.Context{UserID: adaID, Email: "ada@example.com", IsAdmin: true}
	profile := profileID
	ada := &auth.Context{UserID: adaID, ProfileID: &profile}

	if w := callAs(t, a, ada, "GET", "/api/admin/plugins", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/releases", `{"repository": "file:///etc"}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("a file address = %d", w.Code)
	}
	var releases pluginReleaseList
	callAs(t, a, admin, "POST", "/api/admin/plugins/releases", `{"repository": "github.com/acme/grants", "token": " t0ken "}`, &releases)
	if releases.Repository != "https://github.com/acme/grants" || len(releases.Releases) != 1 || source.token != "t0ken" {
		t.Errorf("releases = %+v, token %q", releases, source.token)
	}

	var preview pluginPreview
	body := `{"repository": "github.com/acme/grants", "tag": "v1.0.0"}`
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/preview", body, &preview); w.Code != http.StatusOK {
		t.Fatalf("preview = %d %s", w.Code, w.Body)
	}
	if preview.Commit != source.commit || len(preview.Objects) != 1 || preview.Objects[0].APIName != "grants__funder" {
		t.Errorf("preview = %+v", preview)
	}

	// The release moved after it was shown: nothing is installed.
	install := `{"repository": "github.com/acme/grants", "tag": "v1.0.0", "commit": "` + preview.Commit + `"}`
	source.commit = strings.Repeat("b", 40)
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/install", install, nil); w.Code != http.StatusConflict {
		t.Errorf("a moved release = %d", w.Code)
	}
	source.commit = preview.Commit
	var installed plugins.Installed
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/install", install, &installed); w.Code != http.StatusOK {
		t.Fatalf("install = %d %s", w.Code, w.Body)
	}
	if !installed.IsActive || installed.InstalledBy == nil {
		t.Errorf("installed = %+v", installed)
	}
	if preview.Sources["logic/index.js"] != "export {}" {
		t.Errorf("the preview's sources = %v", preview.Sources)
	}
	var sources map[string]string
	callAs(t, a, admin, "GET", "/api/admin/plugins/grants/sources", "", &sources)
	if sources["logic/index.js"] != "export {}" {
		t.Errorf("installed sources = %v", sources)
	}
	// The user the plugin acts as is not one an admin manages.
	var users []map[string]any
	callAs(t, a, admin, "GET", "/api/admin/users", "", &users)
	for _, u := range users {
		if strings.HasSuffix(u["email"].(string), "plugins.mission-flow.invalid") {
			t.Errorf("the plugin's user is listed: %v", u)
		}
	}
	var list []plugins.Installed
	callAs(t, a, admin, "GET", "/api/admin/plugins", "", &list)
	if len(list) != 1 || list[0].Commit != preview.Commit {
		t.Errorf("list = %+v", list)
	}

	// Organization objects may not take a plugin-style name.
	own := `{"apiName": "my__thing", "label": "T", "labelPlural": "T", "nameField": "name",
		"fields": [{"apiName": "name", "label": "Name", "type": "text"}]}`
	if w := callAs(t, a, admin, "POST", "/api/admin/objects", own, nil); w.Code != http.StatusBadRequest {
		t.Errorf("a double underscore = %d", w.Code)
	}

	if w := callAs(t, a, admin, "DELETE", "/api/admin/plugins/grants", "", nil); w.Code != http.StatusOK {
		t.Fatalf("remove = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/plugins/grants", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("removing twice = %d", w.Code)
	}
	var erased removedPlugin
	if w := callAs(t, a, admin, "DELETE", "/api/admin/plugins/grants?erase=true", "", &erased); w.Code != http.StatusOK || !erased.Erased {
		t.Fatalf("erase = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "GET", "/api/admin/objects/grants__funder", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("the funder after erasing = %d", w.Code)
	}
	var actions []string
	rows, _ := a.DB.Read.Query(`SELECT action FROM audit_log WHERE action LIKE 'plugin.%' ORDER BY action`)
	for rows.Next() {
		var action string
		rows.Scan(&action)
		actions = append(actions, action)
	}
	rows.Close()
	if strings.Join(actions, " ") != "plugin.erased plugin.installed plugin.removed" {
		t.Errorf("audit = %v", actions)
	}
}

// checkingPlugins serves a plugin whose code checks funders before saves.
type checkingPlugins struct{ fakePlugins }

func (c *checkingPlugins) Fetch(ctx context.Context, repoURL, tag, token string) (plugins.Release, error) {
	release, _ := c.fakePlugins.Fetch(ctx, repoURL, tag, token)
	code := `export function beforeSave(record: any) {
  if (record.data.name === "Nobody") return { errors: [{ field: "name", message: "Name the funder" }] }
  console.log("checked", record.data.name)
  return { changes: { name: record.data.name.toUpperCase() } }
}`
	bundle, err := plugins.Bundle(map[string][]byte{"logic/index.ts": []byte(code)}, "logic/index.ts")
	release.Manifest.Logic = &plugins.Logic{Entry: "logic/index.ts", BeforeSave: []string{"grants__funder"}}
	release.Code = plugins.Code{Logic: bundle, Sources: map[string]string{"logic/index.ts": code}}
	return release, err
}

func TestInstalledPluginsCheckSaves(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	a.PluginSource = &checkingPlugins{fakePlugins{commit: strings.Repeat("a", 40)}}
	admin := &auth.Context{UserID: adaID, Email: "ada@example.com", Name: "Ada", IsAdmin: true}
	install := `{"repository": "github.com/acme/grants", "tag": "v1.0.0", "commit": "` + strings.Repeat("a", 40) + `"}`
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/install", install, nil); w.Code != http.StatusOK {
		t.Fatalf("install = %d %s", w.Code, w.Body)
	}
	var saved struct {
		Data map[string]any `json:"data"`
	}
	if w := callAs(t, a, admin, "POST", "/api/records/grants__funder", `{"data": {"name": "Arts Council"}}`, &saved); w.Code != http.StatusOK {
		t.Fatalf("create = %d %s", w.Code, w.Body)
	}
	if saved.Data["name"] != "ARTS COUNCIL" {
		t.Errorf("saved = %v", saved.Data)
	}
	w := callAs(t, a, admin, "POST", "/api/records/grants__funder", `{"data": {"name": "Nobody"}}`, nil)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "Name the funder") {
		t.Errorf("refused = %d %s", w.Code, w.Body)
	}
	a.Plugins.FlushLogs()
	var logs []map[string]any
	callAs(t, a, admin, "GET", "/api/admin/plugins/grants/logs", "", &logs)
	if len(logs) != 1 || logs[0]["message"] != "checked Arts Council" {
		t.Errorf("logs = %v", logs)
	}

	// Hidden, it checks nothing.
	callAs(t, a, admin, "DELETE", "/api/admin/plugins/grants", "", nil)
	if len(mustActive(t, a)) != 0 {
		t.Error("a removed plugin is still active")
	}
}

func mustActive(t *testing.T, a *App) []*plugins.Loaded {
	t.Helper()
	active, err := a.Plugins.Active(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return active
}

// screenPlugins serves a plugin with one screen that counts clicks.
type screenPlugins struct{ fakePlugins }

func (c *screenPlugins) Fetch(ctx context.Context, repoURL, tag, token string) (plugins.Release, error) {
	release, _ := c.fakePlugins.Fetch(ctx, repoURL, tag, token)
	code := `export const screens = { counter: {
  render: (state: any) => [{ type: "heading", text: "Clicked " + (state?.n ?? 0) }, { type: "button", label: "More", onClick: "more" }],
  more: (state: any) => ({ n: (state?.n ?? 0) + 1 }),
} }`
	bundle, err := plugins.Bundle(map[string][]byte{"logic/index.ts": []byte(code)}, "logic/index.ts")
	release.Manifest.Logic = &plugins.Logic{Entry: "logic/index.ts"}
	release.Manifest.Screens = []plugins.Screen{{ID: "counter", Title: "Counter"}}
	release.Code = plugins.Code{Logic: bundle, Sources: map[string]string{"logic/index.ts": code}}
	return release, err
}

func TestPluginScreenRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	a.PluginSource = &screenPlugins{fakePlugins{commit: strings.Repeat("a", 40)}}
	admin := &auth.Context{UserID: adaID, Email: "ada@example.com", Name: "Ada", IsAdmin: true}
	install := `{"repository": "github.com/acme/grants", "tag": "v1.0.0", "commit": "` + strings.Repeat("a", 40) + `"}`
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/install", install, nil); w.Code != http.StatusOK {
		t.Fatalf("install = %d %s", w.Code, w.Body)
	}
	var links []pluginrun.ScreenLink
	callAs(t, a, admin, "GET", "/api/plugin-screens", "", &links)
	if len(links) != 1 || links[0].Screen != "counter" || links[0].PluginName != "Grants" {
		t.Fatalf("links = %+v", links)
	}
	var view pluginrun.ScreenView
	if w := callAs(t, a, admin, "POST", "/api/plugin-screens/grants/counter", "", &view); w.Code != http.StatusOK {
		t.Fatalf("draw = %d %s", w.Code, w.Body)
	}
	body, _ := json.Marshal(pluginrun.ScreenRequest{State: view.State, Token: view.Token,
		Event: &pluginrun.ScreenEvent{Handler: "more"}})
	callAs(t, a, admin, "POST", "/api/plugin-screens/grants/counter", string(body), &view)
	if view.View[0].Text != "Clicked 1" {
		t.Errorf("after a click = %+v", view.View)
	}
	if w := callAs(t, a, admin, "POST", "/api/plugin-screens/grants/nope", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("a missing screen = %d", w.Code)
	}

	// The screen is for administrators only: no one else sees or opens it,
	// and it cannot be opened to a profile.
	person := &auth.Context{UserID: adaID, Name: "Ada"}
	callAs(t, a, person, "GET", "/api/plugin-screens", "", &links)
	if len(links) != 0 {
		t.Errorf("a person sees %+v", links)
	}
	if w := callAs(t, a, person, "POST", "/api/plugin-screens/grants/counter", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("a person opened it: %d", w.Code)
	}
	var access []map[string]any
	if w := callAs(t, a, admin, "GET", "/api/admin/plugins/grants/screens", "", &access); w.Code != http.StatusOK ||
		len(access) != 1 || access[0]["id"] != "counter" {
		t.Errorf("access = %d %+v", w.Code, access)
	}
	if w := callAs(t, a, admin, "PUT", "/api/admin/plugins/grants/screens/counter", `{"profiles": []}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("opening an admin screen = %d", w.Code)
	}
	if w := callAs(t, a, person, "GET", "/api/admin/plugins/grants/screens", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("a person read screen access: %d", w.Code)
	}
}

const catalogYAML = `format: 1
plugins:
  - id: grants
    name: Grants
    summary: Track grants.
    author: Acme
    category: fundraising
    repo: github.com/acme/grants
    version: v1.0.0
    commit: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
    requires: v2026.12.21
  - id: later
    name: Later
    repo: github.com/acme/later
    version: v2.0.0
    commit: bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
    requires: v2099.1.1
`

func TestThePluginCatalog(t *testing.T) {
	a := testApp(t, config.Config{PluginCatalogURL: "https://example.com/plugins.yaml"})
	seedAda(t, a, "x")
	source := &fakePlugins{commit: strings.Repeat("a", 40)}
	a.PluginSource = source
	holdReplays = true
	defer func() { holdReplays = false }()
	fetched, text, failure := 0, catalogYAML, error(nil)
	a.FetchCatalog = func(context.Context, string) ([]byte, error) { fetched++; return []byte(text), failure }
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	const path = "/api/admin/plugin-catalog"
	list := func(query string) (out pluginCatalog) {
		t.Helper()
		if w := callAs(t, a, admin, "GET", path+query, "", &out); w.Code != http.StatusOK {
			t.Fatalf("catalog = %d %s", w.Code, w.Body)
		}
		return out
	}
	if w := callAs(t, a, &auth.Context{UserID: adaID}, "GET", path, "", nil); w.Code != http.StatusForbidden || fetched != 0 {
		t.Errorf("not an admin = %d, fetched %d", w.Code, fetched)
	}
	first := list("")
	if len(first.Plugins) != 2 || !first.Plugins[0].Supported || first.Plugins[1].Supported || first.Plugins[0].Installed != "" || first.CheckedAt == nil {
		t.Fatalf("catalog = %+v", first)
	}
	// Kept for a day, and still there when it can't be downloaded.
	list("")
	if fetched != 1 {
		t.Errorf("downloaded %d times", fetched)
	}
	failure = errors.New("no answer")
	if got := list("?refresh=true"); len(got.Plugins) != 2 || got.Problem != "no answer" || fetched != 2 {
		t.Errorf("after a failure = %+v", got)
	}
	failure = nil

	// The check refuses code that is not what the catalog lists.
	check := `{"repository": "https://github.com/acme/grants", "tag": "v1.0.0", "commit": "` + strings.Repeat("a", 40) + `"}`
	source.commit = strings.Repeat("c", 40)
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/preview", check, nil); w.Code != http.StatusConflict {
		t.Errorf("a moved release = %d", w.Code)
	}
	source.commit = strings.Repeat("a", 40)
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/preview", check, nil); w.Code != http.StatusOK {
		t.Errorf("the listed release = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/install", check, nil); w.Code != http.StatusOK {
		t.Fatalf("install = %d %s", w.Code, w.Body)
	}
	if got := list("").Plugins[0]; got.Installed != "v1.0.0" || got.Update {
		t.Errorf("installed = %+v", got)
	}
	text = strings.Replace(catalogYAML, "v1.0.0", "v2026.12.22", 1)
	if got := list("?refresh=true").Plugins[0]; !got.Update {
		t.Errorf("a newer release = %+v", got)
	}
	text = strings.Replace(catalogYAML, "acme/grants", "other/grants", 1)
	if got := list("?refresh=true").Plugins[0]; got.Taken == "" || got.Installed != "" {
		t.Errorf("another plugin with the same id = %+v", got)
	}

	holdReplays, fetched = false, 3
	list("?refresh=true")
	holdReplays, fetched = true, 4

	a.Config.PluginCatalogURL = ""
	if got := list("?refresh=true"); !got.Off || fetched != 4 {
		t.Errorf("turned off = %+v, fetched %d", got, fetched)
	}
}

// noObjects offers the fake plugin without its object, as a plugin that
// only answers calls from other systems is.
type noObjects struct{ *fakePlugins }

func (f noObjects) Fetch(ctx context.Context, repoURL, tag, token string) (plugins.Release, error) {
	release, err := f.fakePlugins.Fetch(ctx, repoURL, tag, token)
	release.Manifest.Setup.Objects, release.Files = nil, nil
	return release, err
}

// The page counts a plugin's objects, so none is an empty list, never null.
func TestAPluginWithNoObjectsHasAnEmptyList(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	commit := strings.Repeat("a", 40)
	a.PluginSource = noObjects{&fakePlugins{commit: commit}}
	admin := &auth.Context{UserID: adaID, Email: "ada@example.com", IsAdmin: true}
	body := `{"repository": "github.com/acme/grants", "tag": "v1.0.0", "commit": "` + commit + `"}`
	for _, step := range []struct{ method, path, body string }{
		{"POST", "/api/admin/plugins/preview", body},
		{"POST", "/api/admin/plugins/install", body},
		{"GET", "/api/admin/plugins", ""},
	} {
		w := callAs(t, a, admin, step.method, step.path, step.body, nil)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"objects":[]`) {
			t.Errorf("%s %s = %d %s", step.method, step.path, w.Code, w.Body)
		}
	}
}
