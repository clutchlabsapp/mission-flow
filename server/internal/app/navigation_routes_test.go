package app

import (
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// The search box's "go to" list holds only what the caller could open, and
// the admin pages only for admins.
func TestNavigationListsOnlyWhatTheCallerMayOpen(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	callAs(t, a, admin, "POST", "/api/views", `{"name":"Everyone","visibility":"shared","definition":{"objectApiName":"person","columns":["name"]}}`, nil)
	callAs(t, a, admin, "POST", "/api/views", `{"name":"Mine only","visibility":"private","definition":{"objectApiName":"person","columns":["name"]}}`, nil)
	callAs(t, a, admin, "POST", "/api/views", `{"name":"Groups","visibility":"shared","definition":{"objectApiName":"group","columns":["name"]}}`, nil)
	reader := &auth.Context{UserID: "99999999-9999-9999-9999-999999999999", Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"person": {Read: true}},
	}}

	var seen navigation
	if w := callAs(t, a, reader, "GET", "/api/navigation", "", &seen); w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if len(seen.Views) != 1 || seen.Views[0].Name != "Everyone" {
		t.Errorf("views = %+v", seen.Views)
	}
	if len(seen.Users)+len(seen.Profiles)+len(seen.Forms)+len(seen.Fields)+len(seen.HomePages)+len(seen.Sidebars) != 0 {
		t.Errorf("admin lists shown: %+v", seen)
	}

	callAs(t, a, admin, "POST", "/api/admin/home-pages", `{"name":"Front desk","layout":"100","regions":[[]]}`, nil)
	callAs(t, a, admin, "POST", "/api/admin/sidebars", `{"name":"Drivers","groups":[]}`, nil)
	var all navigation
	callAs(t, a, admin, "GET", "/api/navigation", "", &all)
	if len(all.Views) != 3 || len(all.Users) != 1 || all.Users[0].Name != "Ada" ||
		len(all.HomePages) != 1 || all.HomePages[0].Name != "Front desk" || len(all.Sidebars) != 1 || all.Sidebars[0].Name != "Drivers" {
		t.Errorf("admin = %+v", all)
	}
	found := false
	for _, f := range all.Fields {
		found = found || (f.ObjectAPIName == "person" && f.ID == "salary" && f.Name == "Salary")
	}
	if !found {
		t.Errorf("fields = %+v", all.Fields)
	}
	if w := send(a.Handler(), "GET", "/api/navigation", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d", w.Code)
	}
}
