package app

import (
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/store"
)

func TestLayoutRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	if w := callAs(t, a, standardUser, "GET", "/api/admin/layouts", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}
	var generated meta.LayoutDef
	callAs(t, a, admin, "GET", "/api/admin/layouts/group", "", &generated)
	if len(generated.Sections) != 1 || generated.Sections[0].Label != "Details" {
		t.Errorf("generated = %+v", generated)
	}
	body := `{"sections":[{"label":"Main","fields":[{"fieldApiName":"name"}]}],"listViewColumns":["name"]}`
	if w := callAs(t, a, admin, "PUT", "/api/admin/layouts/group", body, nil); w.Code != http.StatusOK {
		t.Fatalf("save = %d %s", w.Code, w.Body)
	}
	bad := `{"sections":[{"label":"Main","fields":[{"fieldApiName":"nope"}]}]}`
	if w := callAs(t, a, admin, "PUT", "/api/admin/layouts/group", bad, nil); w.Code != http.StatusBadRequest {
		t.Errorf("unknown field = %d", w.Code)
	}
	var saved meta.LayoutDef
	callAs(t, a, admin, "GET", "/api/admin/layouts/group", "", &saved)
	if saved.Sections[0].Label != "Main" {
		t.Errorf("saved = %+v", saved)
	}
	var list []store.LayoutSummary
	callAs(t, a, admin, "GET", "/api/admin/layouts", "", &list)
	found := false
	for _, l := range list {
		found = found || (l.ObjectAPIName == "group" && l.Name == "Group Layout")
	}
	if !found {
		t.Errorf("list = %+v", list)
	}
}
