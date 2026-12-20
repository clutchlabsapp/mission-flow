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

func TestAccessRulesShareEntriesWithGroups(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	desk, drivers := &store.Group{Name: "Front desk"}, &store.Group{Name: "Drivers"}
	for _, g := range []*store.Group{desk, drivers} {
		if err := store.SaveGroup(t.Context(), a.DB, g); err != nil {
			t.Fatal(err)
		}
	}
	var made formSummary
	callAs(t, a, admin, "POST", "/api/admin/forms", signUp, &made)
	if len(made.AccessRules) != 0 {
		t.Fatalf("a new form shares its entries: %v", made.AccessRules)
	}
	withRules := func(rules string) string {
		return strings.Replace(signUp, `"definition"`, `"accessRules":`+rules+`,"definition"`, 1)
	}
	rules := `[{"apiName":"desk","label":"Desk","groups":["` + strings.ToLower(desk.ID) + `"],"access":"edit"},
		{"apiName":"rich","label":"Rich drivers","groups":["` + drivers.ID + `"],"access":"read",
		 "filters":[{"field":"rich","op":"eq","value":true}]}]`
	if w := callAs(t, a, admin, "PUT", "/api/admin/forms/"+made.ID, withRules(rules), &made); w.Code != 200 ||
		len(made.AccessRules) != 2 || made.AccessRules[0].Groups[0] != desk.ID {
		t.Fatalf("share entries: %d %s", w.Code, w.Body)
	}
	for name, bad := range map[string]string{
		"unknown group": `[{"apiName":"x","label":"X","groups":["` + adaID + `"],"access":"read"}]`,
		"unknown field": `[{"apiName":"x","label":"X","groups":["` + desk.ID + `"],"access":"read","filters":[{"field":"nope","op":"eq","value":1}]}]`,
	} {
		if w := callAs(t, a, admin, "PUT", "/api/admin/forms/"+made.ID, withRules(bad), nil); w.Code != 400 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	if w := callAs(t, a, admin, "PUT", "/api/admin/forms/"+made.ID, signUp, &made); w.Code != 200 || len(made.AccessRules) != 2 {
		t.Errorf("a save without accessRules dropped them: %d %v", w.Code, made.AccessRules)
	}
	callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann"}}`, nil)
	callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Bo","rich":true,"salary":9}}`, nil)
	view := `{"name":"Sign-ups","visibility":"shared","definition":{"objectApiName":"","form":{"id":"` + made.ID + `"},"columns":["name"]}}`
	var saved viewSummary
	callAs(t, a, admin, "POST", "/api/views", view, &saved)

	clerk := &auth.Context{UserID: "00000000-0000-4000-8000-00000000c1e7", Groups: []string{desk.ID}}
	driver := &auth.Context{UserID: "00000000-0000-4000-8000-00000000d71e", Groups: []string{drivers.ID}}
	outsider := &auth.Context{UserID: "00000000-0000-4000-8000-0000000000e5"}
	base := "/api/entry-forms/" + made.ID

	var list []formSummary
	if callAs(t, a, clerk, "GET", "/api/entry-forms", "", &list); len(list) != 1 || list[0].Entries != 2 {
		t.Errorf("the clerk's forms: %+v", list)
	}
	var page entryPage
	if w := callAs(t, a, clerk, "GET", base+"/entries", "", &page); w.Code != 200 || page.Total != 2 || page.Entries[0].Access != "edit" {
		t.Fatalf("the clerk's entries: %d %s", w.Code, w.Body)
	}
	bo, ann := page.Entries[0].ID, page.Entries[1].ID
	if w := callAs(t, a, clerk, "PATCH", base+"/entries/"+ann, `{"status":"Called"}`, nil); w.Code != 200 {
		t.Errorf("the clerk moves an entry: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, clerk, "DELETE", base+"/entries/"+ann, "", nil); w.Code != http.StatusForbidden {
		t.Errorf("the clerk deletes an entry: %d", w.Code)
	}
	var run viewResult
	if w := callAs(t, a, clerk, "GET", "/api/views/"+saved.ID+"/run", "", &run); w.Code != 200 || run.Page.Total != 2 {
		t.Errorf("the clerk runs a view of entries: %d %s", w.Code, w.Body)
	}

	if callAs(t, a, driver, "GET", "/api/entry-forms", "", &list); len(list) != 1 || list[0].Entries != 1 {
		t.Errorf("the driver's forms: %+v", list)
	}
	if w := callAs(t, a, driver, "GET", base+"/entries", "", &page); w.Code != 200 || page.Total != 1 ||
		page.Entries[0].ID != bo || page.Entries[0].Access != "read" {
		t.Fatalf("the driver's entries: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, driver, "GET", base+"/entries?status=Called", "", &page); w.Code != 200 || page.Total != 0 {
		t.Errorf("the driver's called entries: %d %s", w.Code, w.Body)
	}
	for name, want := range map[string][2]int{
		"Bo":      {callAs(t, a, driver, "GET", base+"/entries/"+bo, "", nil).Code, 200},
		"Ann":     {callAs(t, a, driver, "GET", base+"/entries/"+ann, "", nil).Code, http.StatusNotFound},
		"move Bo": {callAs(t, a, driver, "PATCH", base+"/entries/"+bo, `{"status":"Done"}`, nil).Code, http.StatusForbidden},
	} {
		if want[0] != want[1] {
			t.Errorf("the driver's %s: %d", name, want[0])
		}
	}
	if w := callAs(t, a, driver, "GET", "/api/views/"+saved.ID+"/run", "", &run); w.Code != 200 || run.Page.Total != 1 {
		t.Errorf("the driver runs a view of entries: %d %s", w.Code, w.Body)
	}
	var nav myNavOut
	if callAs(t, a, driver, "GET", "/api/nav", "", &nav); !strings.Contains(fmt.Sprint(nav.Groups), "Form entries") {
		t.Errorf("the driver's sidebar: %+v", nav.Groups)
	}

	if callAs(t, a, outsider, "GET", "/api/entry-forms", "", &list); len(list) != 0 {
		t.Errorf("the outsider's forms: %+v", list)
	}
	for name, code := range map[string]int{
		"form":    callAs(t, a, outsider, "GET", base, "", nil).Code,
		"entries": callAs(t, a, outsider, "GET", base+"/entries", "", nil).Code,
		"entry":   callAs(t, a, outsider, "GET", base+"/entries/"+bo, "", nil).Code,
	} {
		if code != http.StatusForbidden {
			t.Errorf("the outsider's %s: %d", name, code)
		}
	}
	if w := callAs(t, a, outsider, "GET", "/api/views/"+saved.ID+"/run", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("the outsider runs a view of entries: %d", w.Code)
	}
	if callAs(t, a, outsider, "GET", "/api/nav", "", &nav); strings.Contains(fmt.Sprint(nav.Groups), "Form entries") {
		t.Errorf("the outsider's sidebar: %+v", nav.Groups)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/groups/"+drivers.ID, "", nil); w.Code != http.StatusConflict ||
		!strings.Contains(w.Body.String(), "Rich drivers") {
		t.Errorf("deleted a group a form's rule shares with: %d %s", w.Code, w.Body)
	}
}
