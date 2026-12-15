package app

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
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
	base := "/api/entry-forms/" + made.ID + "/entries"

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

func TestProfilesSeeTheEntriesTheirFormNames(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	desk, drivers := &store.Profile{Name: "Front desk"}, &store.Profile{Name: "Drivers"}
	for _, p := range []*store.Profile{desk, drivers} {
		if err := store.SaveProfile(t.Context(), a.DB, p); err != nil {
			t.Fatal(err)
		}
	}
	var made formSummary
	callAs(t, a, admin, "POST", "/api/admin/forms", signUp, &made)
	if len(made.EntryProfiles) != 0 {
		t.Fatalf("a new form names profiles: %v", made.EntryProfiles)
	}
	named := strings.Replace(signUp, `"definition"`, `"entryProfiles":["`+strings.ToUpper(desk.ID)+`","`+desk.ID+`"],"definition"`, 1)
	if w := callAs(t, a, admin, "PUT", "/api/admin/forms/"+made.ID, named, &made); w.Code != 200 ||
		len(made.EntryProfiles) != 1 || made.EntryProfiles[0] != desk.ID {
		t.Fatalf("name a profile: %d %s", w.Code, w.Body)
	}
	unknown := strings.Replace(signUp, `"definition"`, `"entryProfiles":["`+adaID+`"],"definition"`, 1)
	if w := callAs(t, a, admin, "PUT", "/api/admin/forms/"+made.ID, unknown, nil); w.Code != 400 {
		t.Errorf("an unknown profile: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "PUT", "/api/admin/forms/"+made.ID, signUp, &made); w.Code != 200 || len(made.EntryProfiles) != 1 {
		t.Errorf("a save without entryProfiles dropped them: %d %v", w.Code, made.EntryProfiles)
	}
	callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann"}}`, nil)
	view := `{"name":"Sign-ups","visibility":"shared","definition":{"objectApiName":"","form":{"id":"` + made.ID + `"},"columns":["name"]}}`
	var saved viewSummary
	callAs(t, a, admin, "POST", "/api/views", view, &saved)

	clerk := &auth.Context{UserID: "00000000-0000-4000-8000-00000000c1e7", ProfileID: &desk.ID}
	driver := &auth.Context{UserID: "00000000-0000-4000-8000-00000000d71e", ProfileID: &drivers.ID}
	base := "/api/entry-forms/" + made.ID

	var list []formSummary
	if callAs(t, a, clerk, "GET", "/api/entry-forms", "", &list); len(list) != 1 || list[0].Entries != 1 {
		t.Errorf("the clerk's forms: %+v", list)
	}
	var page entryPage
	if w := callAs(t, a, clerk, "GET", base+"/entries", "", &page); w.Code != 200 || page.Total != 1 {
		t.Fatalf("the clerk's entries: %d %s", w.Code, w.Body)
	}
	first := page.Entries[0].ID
	if w := callAs(t, a, clerk, "PATCH", base+"/entries/"+first, `{"status":"Called"}`, nil); w.Code != 200 {
		t.Errorf("the clerk moves an entry: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, clerk, "DELETE", base+"/entries/"+first, "", nil); w.Code != http.StatusForbidden {
		t.Errorf("the clerk deletes an entry: %d", w.Code)
	}
	if w := callAs(t, a, clerk, "GET", "/api/views/"+saved.ID+"/run", "", nil); w.Code != 200 {
		t.Errorf("the clerk runs a view of entries: %d %s", w.Code, w.Body)
	}
	var nav myNavOut
	if callAs(t, a, clerk, "GET", "/api/nav", "", &nav); !strings.Contains(fmt.Sprint(nav.Groups), "Form entries") {
		t.Errorf("the clerk's sidebar: %+v", nav.Groups)
	}

	if callAs(t, a, driver, "GET", "/api/entry-forms", "", &list); len(list) != 0 {
		t.Errorf("the driver's forms: %+v", list)
	}
	for name, code := range map[string]int{
		"form":    callAs(t, a, driver, "GET", base, "", nil).Code,
		"entries": callAs(t, a, driver, "GET", base+"/entries", "", nil).Code,
		"entry":   callAs(t, a, driver, "GET", base+"/entries/"+first, "", nil).Code,
		"move":    callAs(t, a, driver, "PATCH", base+"/entries/"+first, `{"status":"Done"}`, nil).Code,
	} {
		if code != http.StatusForbidden {
			t.Errorf("the driver's %s: %d", name, code)
		}
	}
	if w := callAs(t, a, driver, "GET", "/api/views/"+saved.ID+"/run", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("the driver runs a view of entries: %d", w.Code)
	}
	if callAs(t, a, driver, "GET", "/api/nav", "", &nav); strings.Contains(fmt.Sprint(nav.Groups), "Form entries") {
		t.Errorf("the driver's sidebar: %+v", nav.Groups)
	}
}
