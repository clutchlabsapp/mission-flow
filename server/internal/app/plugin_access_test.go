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

// granted names the objects given each kind of access: "read: a b; write: b; delete: b".
func granted(list []plugins.ObjectAccess) string {
	var read, write, del []string
	for _, o := range list {
		if o.Read {
			read = append(read, o.APIName)
		}
		if o.Write {
			write = append(write, o.APIName)
		}
		if o.Delete {
			del = append(del, o.APIName)
		}
	}
	return "read: " + strings.Join(read, " ") + "; write: " + strings.Join(write, " ") + "; delete: " + strings.Join(del, " ")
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

func TestGivingAPluginAccessToObjects(t *testing.T) {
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
		var list []plugins.ObjectAccess
		do(http.StatusOK, "GET", "plugins/grants/access", "", &list)
		if slices.ContainsFunc(list, func(o plugins.ObjectAccess) bool { return o.APIName == "grants__funder" }) {
			t.Error("its own object is on the list")
		}
		return granted(list)
	}
	object := func(name string) string {
		return `{"apiName": "` + name + `", "label": "` + name + `", "labelPlural": "` + name + `", "nameField": "name",
			"fields": [{"apiName": "name", "label": "Name", "type": "text"}]}`
	}
	do(http.StatusOK, "POST", "objects", object("pet"), nil)

	// A release that doesn't ask to delete offers no choice when installing,
	// but an administrator can give it access afterwards all the same.
	if p := preview("v1.0.0"); p.Deletable != nil {
		t.Errorf("not asking: %v", p.Deletable)
	}
	do(http.StatusBadRequest, "POST", "plugins/install", release("v1.0.0", `, "deleteIn": ["pet"]`), nil)
	do(http.StatusOK, "POST", "plugins/install", release("v1.0.0", ""), nil)
	do(http.StatusOK, "PUT", "plugins/grants/access", `{"objects": [{"apiName": "pet", "read": true}]}`, nil)
	if got := now(); got != "read: pet; write: ; delete: " {
		t.Errorf("read only: %q", got)
	}

	// An update that newly asks to delete shows the red box, with nothing
	// selected, and what is chosen there is added.
	p := preview("v2.0.0")
	if len(p.Deletable) == 0 || selectedIn(p.Deletable) != "" {
		t.Errorf("asking: %v", p.Deletable)
	}
	do(http.StatusOK, "POST", "plugins/install", release("v2.0.0", `, "deleteIn": ["pet"]`), nil)
	if got := now(); got != "read: pet; write: pet; delete: pet" {
		t.Errorf("after the update: %q", got)
	}

	// Only who manages plugins can change it, and only for what exists.
	do(http.StatusOK, "POST", "objects", object("toy"), nil)
	profile := profileID
	limited := func(types ...meta.AdminType) *auth.Context {
		return &auth.Context{UserID: adaID, ProfileID: &profile, Permissions: meta.PermissionSet{AdminTypes: types}}
	}
	as(limited(meta.AdminOversight), http.StatusForbidden, "PUT", "plugins/grants/access", `{"objects": []}`, nil)
	as(limited(meta.AdminOversight), http.StatusOK, "GET", "plugins/grants/access", "", nil)
	as(limited(meta.AdminData), http.StatusForbidden, "GET", "plugins/grants/access", "", nil)
	do(http.StatusBadRequest, "PUT", "plugins/grants/access", `{}`, nil)
	do(http.StatusBadRequest, "PUT", "plugins/grants/access", `{"objects": [{"apiName": "nothing", "read": true}]}`, nil)
	do(http.StatusNotFound, "PUT", "plugins/other/access", `{"objects": []}`, nil)
	do(http.StatusNotFound, "GET", "plugins/other/access", "", nil)
	do(http.StatusOK, "PUT", "plugins/grants/access",
		`{"objects": [{"apiName": "pet", "delete": true}, {"apiName": "toy", "write": true}]}`, nil)

	// The choices survive updates, even one that stops asking to delete.
	if p := preview("v3.0.0"); p.Deletable != nil {
		t.Errorf("asking again: %v", p.Deletable)
	}
	do(http.StatusOK, "POST", "plugins/install", release("v3.0.0", ""), nil)
	do(http.StatusOK, "POST", "plugins/install", release("v4.0.0", ""), nil)
	if got := now(); got != "read: pet toy; write: pet toy; delete: pet" {
		t.Errorf("after the next updates: %q", got)
	}
	// Removing it ends them.
	do(http.StatusOK, "DELETE", "plugins/grants", "", nil)
	do(http.StatusOK, "POST", "plugins/install", release("v4.0.0", ""), nil)
	if got := now(); got != "read: ; write: ; delete: " {
		t.Errorf("after installing it again: %q", got)
	}
	var audits int
	a.DB.Read.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = 'plugin.access'`).Scan(&audits)
	if audits != 2 {
		t.Errorf("audited %d times", audits)
	}
}
