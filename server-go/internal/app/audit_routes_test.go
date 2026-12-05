package app

import (
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/store"
)

func TestAuditRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	callAs(t, a, admin, "POST", "/api/admin/profiles", `{"name":"Sales","permissions":{"objects":{},"fields":{}}}`, nil)
	if w := callAs(t, a, standardUser, "GET", "/api/admin/audit", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}
	var page store.AuditPage
	callAs(t, a, admin, "GET", "/api/admin/audit?action=profile&pageSize=10", "", &page)
	if page.Total != 1 || page.Entries[0].Action != store.AuditProfileCreated || page.PageSize != 10 {
		t.Errorf("page = %+v", page)
	}
	var actions []string
	callAs(t, a, admin, "GET", "/api/admin/audit/actions", "", &actions)
	if len(actions) != 1 {
		t.Errorf("actions = %v", actions)
	}
	if w := callAs(t, a, admin, "GET", "/api/admin/audit?actorId=x", "", nil); w.Code != http.StatusBadRequest {
		t.Errorf("bad actor = %d", w.Code)
	}
}
