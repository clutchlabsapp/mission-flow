package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

func TestSupportDetailsNameNobody(t *testing.T) {
	const catalog = "https://plugins.example.org/private.yaml"
	a := testApp(t, config.Config{Desktop: true, PluginCatalogURL: catalog})
	seedAda(t, a, "x")
	a.PluginSource = &fakePlugins{commit: strings.Repeat("a", 40)}
	sendingAccount(t, a)
	queued(t, a)
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	const path = "/api/admin/support-details"
	if w := callAs(t, a, &auth.Context{UserID: adaID}, "GET", path, "", nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/install",
		`{"repository": "github.com/acme/grants", "tag": "v1.0.0", "commit": "`+strings.Repeat("a", 40)+`"}`, nil); w.Code != http.StatusOK {
		t.Fatalf("install = %d %s", w.Code, w.Body)
	}
	var out struct{ Text string }
	if w := callAs(t, a, admin, "GET", path, "", &out); w.Code != http.StatusOK {
		t.Fatalf("details = %d %s", w.Code, w.Body)
	}
	for _, want := range []string{"Version: " + version.String(), "Runs as: desktop app", "Engine: ", "Last migration: 00",
		"grants: v1.0.0 (aaaaaaa), on", "Plugin catalog: another one", "Accounts: 1 ", "Largest file: 10 MB"} {
		if !strings.Contains(out.Text, want) {
			t.Errorf("no %q in\n%s", want, out.Text)
		}
	}
	for _, private := range []string{"@", "Ada", "example", "acme", "http"} {
		if strings.Contains(out.Text, private) {
			t.Errorf("%q is in\n%s", private, out.Text)
		}
	}
}
