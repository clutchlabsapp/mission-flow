package app

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// askingPlugins serves releases that ask for the permissions listed.
type askingPlugins struct {
	releasedPlugins
	asks map[string][]string
}

func (f *askingPlugins) Fetch(ctx context.Context, repoURL, tag, token string) (plugins.Release, error) {
	release, err := f.releasedPlugins.Fetch(ctx, repoURL, tag, token)
	release.Manifest.Permissions = f.asks[tag]
	return release, err
}

func selectedIn(list []plugins.DeletableObject) string {
	var names []string
	for _, o := range list {
		if o.Selected {
			names = append(names, o.APIName)
		}
	}
	slices.Sort(names)
	return strings.Join(names, " ")
}

func TestSelectingWhatAPluginMayDelete(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	source := &askingPlugins{releasedPlugins: releasedPlugins{fields: map[string]string{"v1.0.0": "", "v2.0.0": "", "v3.0.0": "", "v4.0.0": ""}},
		asks: map[string][]string{"v2.0.0": {"records.delete"}, "v3.0.0": {"records.delete"}}}
	a.PluginSource = source
	admin := &auth.Context{UserID: adaID, Email: "ada@example.com", IsAdmin: true}
	as := func(who *auth.Context, status int, method, path, body string, out any) {
		t.Helper()
		if w := callAs(t, a, who, method, "/api/admin/"+path, body, out); w.Code != status {
			t.Fatalf("%s %s = %d %s", method, path, w.Code, w.Body)
		}
	}
	do := func(status int, method, path, body string, out any) {
		t.Helper()
		as(admin, status, method, path, body, out)
	}
	release := func(tag, more string) string {
		return `{"repository": "github.com/acme/grants", "tag": "` + tag + `", "commit": "` + commitOf(tag) + `"` + more + `}`
	}
	preview := func(tag string) pluginPreview {
		t.Helper()
		var p pluginPreview
		do(http.StatusOK, "POST", "plugins/preview", release(tag, ""), &p)
		return p
	}
	now := func() string {
		t.Helper()
		var list []plugins.DeletableObject
		do(http.StatusOK, "GET", "plugins/grants/deletable", "", &list)
		return selectedIn(list)
	}
	object := func(name string) string {
		return `{"apiName": "` + name + `", "label": "` + name + `", "labelPlural": "` + name + `", "nameField": "name",
			"fields": [{"apiName": "name", "label": "Name", "type": "text"}]}`
	}
	do(http.StatusOK, "POST", "objects", object("pet"), nil)

	// A release that doesn't ask offers no choice and takes none.
	if p := preview("v1.0.0"); p.Deletable != nil {
		t.Errorf("not asking: %v", p.Deletable)
	}
	do(http.StatusBadRequest, "POST", "plugins/install", release("v1.0.0", `, "deleteIn": ["pet"]`), nil)
	do(http.StatusOK, "POST", "plugins/install", release("v1.0.0", ""), nil)
	do(http.StatusBadRequest, "PUT", "plugins/grants/deletable", `{"objects": ["pet"]}`, nil)

	// An update that newly asks does, with nothing selected and without the
	// plugin's own objects.
	p := preview("v2.0.0")
	if len(p.Deletable) == 0 || selectedIn(p.Deletable) != "" ||
		slices.ContainsFunc(p.Deletable, func(o plugins.DeletableObject) bool { return o.APIName == "grants__funder" }) {
		t.Errorf("asking: %v", p.Deletable)
	}
	do(http.StatusBadRequest, "POST", "plugins/install", release("v2.0.0", `, "deleteIn": ["nothing"]`), nil)
	do(http.StatusOK, "POST", "plugins/install", release("v2.0.0", `, "deleteIn": ["pet"]`), nil)
	if got := now(); got != "pet" {
		t.Errorf("after the update: %q", got)
	}

	// An object made since can be selected; only by who manages plugins.
	do(http.StatusOK, "POST", "objects", object("toy"), nil)
	profile := profileID
	limited := func(types ...meta.AdminType) *auth.Context {
		return &auth.Context{UserID: adaID, ProfileID: &profile, Permissions: meta.PermissionSet{AdminTypes: types}}
	}
	as(limited(meta.AdminOversight), http.StatusForbidden, "PUT", "plugins/grants/deletable", `{"objects": []}`, nil)
	as(limited(meta.AdminOversight), http.StatusOK, "GET", "plugins/grants/deletable", "", nil)
	as(limited(meta.AdminData), http.StatusForbidden, "GET", "plugins/grants/deletable", "", nil)
	do(http.StatusBadRequest, "PUT", "plugins/grants/deletable", `{}`, nil)
	do(http.StatusNotFound, "PUT", "plugins/other/deletable", `{"objects": []}`, nil)
	do(http.StatusOK, "PUT", "plugins/grants/deletable", `{"objects": ["pet", "toy"]}`, nil)

	// The choices survive an update that asks no more than before.
	if p := preview("v3.0.0"); p.Deletable != nil {
		t.Errorf("asking again: %v", p.Deletable)
	}
	do(http.StatusOK, "POST", "plugins/install", release("v3.0.0", ""), nil)
	if got := now(); got != "pet toy" {
		t.Errorf("after the next update: %q", got)
	}
	// Removing it, or an update that stops asking, ends them.
	do(http.StatusOK, "DELETE", "plugins/grants", "", nil)
	do(http.StatusOK, "POST", "plugins/install", release("v3.0.0", ""), nil)
	if got := now(); got != "" {
		t.Errorf("after installing it again: %q", got)
	}
	do(http.StatusOK, "PUT", "plugins/grants/deletable", `{"objects": ["pet"]}`, nil)
	do(http.StatusOK, "POST", "plugins/install", release("v4.0.0", ""), nil)
	var kept int
	a.DB.Read.QueryRow(`SELECT COUNT(*) FROM plugin_state WHERE key = 'delete.objects'`).Scan(&kept)
	if kept != 0 {
		t.Error("an update that no longer asks kept the choices")
	}
	var audits int
	a.DB.Read.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = 'plugin.deletable'`).Scan(&audits)
	if audits != 2 {
		t.Errorf("audited %d times", audits)
	}
}
