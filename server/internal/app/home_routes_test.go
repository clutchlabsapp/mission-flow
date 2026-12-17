package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func TestHomePagesShowEachPersonWhatTheyMaySee(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}

	staff := &store.Profile{Name: "Staff"}
	if err := store.SaveProfile(t.Context(), a.DB, staff); err != nil {
		t.Fatal(err)
	}
	var shared, private viewSummary
	callAs(t, a, admin, "POST", "/api/views", `{"name":"People","visibility":"shared","definition":{"objectApiName":"person","columns":["name"]}}`, &shared)
	callAs(t, a, admin, "POST", "/api/views", `{"name":"Groups","visibility":"shared","definition":{"objectApiName":"group","columns":["name"]}}`, &private)
	var board dashboardSummary
	callAs(t, a, admin, "POST", "/api/dashboards", `{"name":"Board","tiles":[]}`, &board)
	var form formSummary
	callAs(t, a, admin, "POST", "/api/admin/forms", signUp, &form)

	// No page yet: nothing to show.
	if w := callAs(t, a, admin, "GET", "/api/home", "", nil); w.Code != http.StatusNoContent {
		t.Fatalf("no page = %d %s", w.Code, w.Body)
	}

	for body, want := range map[string]string{
		`{"name":"Home","layout":"10-90","regions":[]}`:                                                   "Unknown layout '10-90'",
		`{"name":" ","layout":"100","regions":[]}`:                                                        "A home page needs a name",
		`{"name":"Home","layout":"100","regions":[[{"type":"view","ref":"` + adaID + `"}]]}`:              "names a view that does not exist",
		`{"name":"Home","layout":"100","regions":[[{"type":"newRecord","ref":"spaceship"}]]}`:             "names a object that does not exist",
		`{"name":"Home","layout":"100","regions":[],"profiles":["` + adaID + `"]}`:                        "names a profile that does not exist",
		`{"name":"Home","layout":"100","regions":[[{"type":"could not be read","ref":"` + adaID + `"}]]}`: "could not be read",
	} {
		if w := callAs(t, a, admin, "POST", "/api/admin/home-pages", body, nil); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %s", body, w.Code, w.Body)
		}
	}

	page := `{"name":"Staff home","layout":"20-60-20","profiles":["` + staff.ID + `"],"regions":[
		[{"type":"newRecord","ref":"person"},{"type":"newRecord","ref":"note"}],
		[{"type":"view","ref":"` + shared.ID + `","rows":5,"title":"Our people"},{"type":"view","ref":"` + private.ID + `"}],
		[{"type":"dashboard","ref":"` + board.ID + `"},{"type":"form","ref":"` + form.ID + `"}]]}`
	var made homePageSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/home-pages", page, &made); w.Code != http.StatusOK {
		t.Fatalf("create = %d %s", w.Code, w.Body)
	}
	if len(made.Regions) != 3 || made.Regions[1][0].Rows != 5 || len(made.Profiles) != 1 {
		t.Fatalf("made = %+v", made)
	}

	// Someone on the staff profile who can read and add people, and read
	// nothing else, sees their profile's page cut down to that.
	worker := &auth.Context{UserID: "worker", ProfileID: &staff.ID, Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"person": {Read: true, Create: true}}}}
	var home homeOut
	if w := callAs(t, a, worker, "GET", "/api/home", "", &home); w.Code != http.StatusOK {
		t.Fatalf("home = %d %s", w.Code, w.Body)
	}
	left, middle, right := home.Regions[0], home.Regions[1], home.Regions[2]
	if home.Layout != "20-60-20" || len(left) != 1 || left[0].Name != "New Person" || left[0].Object != "person" {
		t.Errorf("left = %+v", left)
	}
	if len(middle) != 1 || middle[0].Name != "Our people" || middle[0].Object != "person" || middle[0].Rows != 5 {
		t.Errorf("middle = %+v", middle)
	}
	// The dashboard is the admin's own; the form is public.
	if len(right) != 1 || right[0].Type != store.HomeForm || right[0].Slug != "sign-up" || right[0].Name != "Sign up" {
		t.Errorf("right = %+v", right)
	}

	// Someone with no profile sees nothing until there is a default.
	other := &auth.Context{UserID: "other"}
	if w := callAs(t, a, other, "GET", "/api/home", "", nil); w.Code != http.StatusNoContent {
		t.Errorf("no default = %d", w.Code)
	}
	callAs(t, a, admin, "POST", "/api/admin/home-pages", `{"name":"Everyone","layout":"100","isDefault":true,"regions":[[{"type":"view","ref":"`+shared.ID+`"}]]}`, nil)
	if w := callAs(t, a, other, "GET", "/api/home", "", &home); w.Code != http.StatusOK || home.Name != "Everyone" || len(home.Regions[0]) != 0 {
		t.Errorf("default = %d %+v", w.Code, home)
	}

	// Only administrators manage pages or look at someone else's.
	if w := callAs(t, a, worker, "GET", "/api/admin/home-pages", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("list as staff = %d", w.Code)
	}
	if w := callAs(t, a, worker, "GET", "/api/home?page="+made.ID, "", nil); w.Code != http.StatusForbidden {
		t.Errorf("preview as staff = %d", w.Code)
	}
	if w := callAs(t, a, admin, "GET", "/api/home?page="+made.ID, "", &home); w.Code != http.StatusOK || home.Name != "Staff home" {
		t.Errorf("preview = %d %+v", w.Code, home)
	}

	// Changing the layout keeps every item, folding extra columns into the last.
	made.Layout = "50-50"
	body := `{"name":"Staff home","layout":"50-50","profiles":["` + staff.ID + `"],"regions":` + mustJSON(t, made.Regions) + `}`
	if w := callAs(t, a, admin, "PATCH", "/api/admin/home-pages/"+made.ID, body, &made); w.Code != http.StatusOK || len(made.Regions) != 2 || len(made.Regions[1]) != 4 {
		t.Fatalf("update = %d %+v", w.Code, made)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/home-pages/"+made.ID, "", nil); w.Code != http.StatusNoContent {
		t.Fatalf("delete = %d", w.Code)
	}
	if w := callAs(t, a, worker, "GET", "/api/home", "", &home); w.Code != http.StatusOK || home.Name != "Everyone" {
		t.Errorf("after delete = %d %+v", w.Code, home)
	}
	log, err := store.ReadAudit(t.Context(), a.DB, store.AuditQuery{PageSize: 100})
	if err != nil {
		t.Fatal(err)
	}
	actions := map[string]int{}
	for _, e := range log.Entries {
		actions[e.Action]++
	}
	if actions[store.AuditHomePageCreated] != 2 || actions[store.AuditHomePageUpdated] != 1 || actions[store.AuditHomePageDeleted] != 1 {
		t.Errorf("audit = %v", actions)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
