package app

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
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
