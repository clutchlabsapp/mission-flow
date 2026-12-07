package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
)

func TestAdminsWorkThroughEntries(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var made formSummary
	callAs(t, a, admin, "POST", "/api/admin/forms", signUp, &made)
	for _, name := range []string{"Ann", "Bo", "Cy"} {
		callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"`+name+`"}}`, nil)
	}
	base := "/api/admin/forms/" + made.ID + "/entries"

	var page entryPage
	if w := callAs(t, a, admin, "GET", base+"?pageSize=2", "", &page); w.Code != 200 || page.Total != 3 || len(page.Entries) != 2 {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	first := page.Entries[0].ID

	var moved entryBody
	if w := callAs(t, a, admin, "PATCH", base+"/"+first, `{"status":"Called"}`, &moved); w.Code != 200 ||
		moved.Status != "Called" || moved.UpdatedAt == nil || *moved.UpdatedBy != adaID {
		t.Fatalf("move: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "PATCH", base+"/"+first, `{"status":"Lost"}`, nil); w.Code != 400 {
		t.Errorf("an unknown status: %d", w.Code)
	}
	if callAs(t, a, admin, "GET", base+"?status=Called", "", &page); page.Total != 1 || page.Entries[0].ID != first {
		t.Errorf("by status: %+v", page)
	}

	retyped := strings.Replace(signUp, `"type":"checkbox"`, `"type":"text"`, 1)
	if w := callAs(t, a, admin, "PUT", "/api/admin/forms/"+made.ID, retyped, nil); w.Code != 400 ||
		!strings.Contains(w.Body.String(), "already has answers") {
		t.Errorf("retyped a question with answers: %d %s", w.Code, w.Body)
	}

	user := &auth.Context{UserID: adaID, Name: "Ada"}
	for name, w := range map[string]int{
		"list":   callAs(t, a, user, "GET", base, "", nil).Code,
		"move":   callAs(t, a, user, "PATCH", base+"/"+first, `{"status":"Done"}`, nil).Code,
		"delete": callAs(t, a, user, "DELETE", base+"/"+first, "", nil).Code,
	} {
		if w != http.StatusForbidden {
			t.Errorf("a non-admin could %s: %d", name, w)
		}
	}

	if w := callAs(t, a, admin, "DELETE", base+"/"+first, "", nil); w.Code >= 300 {
		t.Fatalf("delete: %d", w.Code)
	}
	if w := callAs(t, a, admin, "GET", base+"/"+first, "", nil); w.Code != http.StatusNotFound {
		t.Errorf("deleted entry: %d", w.Code)
	}
	if got := auditActions(t, a); got != "form.created form.entryDeleted" {
		t.Errorf("audit: %s", got)
	}
}
