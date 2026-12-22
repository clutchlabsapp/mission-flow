package app

import (
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
)

// The screens that open one thing or list it, and the edits other tests
// leave out: each answers, and says so when the database fails (see serve).
func TestSetupScreensOpenAndSave(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	made := func(path, body string) string {
		t.Helper()
		var out struct {
			ID string `json:"id"`
		}
		if w := callAs(t, a, admin, "POST", path, body, &out); w.Code != http.StatusOK || out.ID == "" {
			t.Fatalf("POST %s = %d %s", path, w.Code, w.Body)
		}
		return out.ID
	}
	person := made("/api/records/person", `{"data":{"name":"Ada"}}`)
	view := made("/api/views", `{"name":"All","visibility":"shared","definition":{"objectApiName":"person","columns":["name"]}}`)
	board := made("/api/dashboards", `{"name":"Board","tiles":[{"viewId":"`+view+`"}]}`)
	form := made("/api/admin/forms", signUp)
	group := made("/api/admin/groups", `{"name":"Staff","users":["`+adaID+`"]}`)
	page := made("/api/admin/home-pages", `{"name":"Home","layout":"100","regions":[[{"type":"view","ref":"`+view+`"}]]}`)
	bar := made("/api/admin/sidebars", `{"name":"Bar","groups":[{"title":"Main","items":[{"type":"object","ref":"person"}]}]}`)

	for _, call := range [][3]string{
		{"GET", "/api/records/person/" + person},
		{"GET", "/api/dashboards/" + board},
		{"PATCH", "/api/dashboards/" + board, `{"name":"Board 2","tiles":[]}`},
		{"GET", "/api/admin/forms"},
		{"GET", "/api/admin/forms/" + form},
		{"GET", "/api/entry-forms/" + form},
		{"GET", "/api/admin/groups/" + group},
		{"PUT", "/api/admin/groups/" + group, `{"name":"Everyone","users":["` + adaID + `"]}`},
		{"GET", "/api/admin/home-pages"},
		{"GET", "/api/admin/home-pages/" + page},
		{"GET", "/api/admin/sidebars"},
		{"GET", "/api/admin/sidebars/" + bar},
		{"PATCH", "/api/admin/sidebars/" + bar, `{"name":"Side","groups":[{"title":"Main","items":[{"type":"object","ref":"person"}]}]}`},
		{"GET", "/api/admin/profiles/" + profileID},
		{"GET", "/api/admin/time-zone"},
		{"GET", "/api/admin/payment-plugins"},
		{"GET", "/api/auth/me"},
		{"GET", "/api/auth/pronouns"},
		{"PATCH", "/api/auth/me", `{"name":"Ada L"}`},
	} {
		if w := callAs(t, a, admin, call[0], call[1], call[2], nil); w.Code != http.StatusOK {
			t.Errorf("%s %s = %d %s", call[0], call[1], w.Code, w.Body)
		}
	}
}
