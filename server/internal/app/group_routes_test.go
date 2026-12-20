package app

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func TestGroupRoutesAndAccessRules(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	if w := callAs(t, a, standardUser, "GET", "/api/admin/groups", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}
	var mentors, staff store.Group
	if w := callAs(t, a, admin, "POST", "/api/admin/groups", `{"name":"Mentors","users":["`+strings.ToLower(adaID)+`"]}`, &mentors); w.Code != http.StatusOK {
		t.Fatalf("group = %d %s", w.Code, w.Body)
	}
	callAs(t, a, admin, "POST", "/api/admin/groups", `{"name":"Staff","groups":["`+mentors.ID+`"]}`, &staff)
	for body, want := range map[string]int{
		`{"name":"mentors"}`: http.StatusConflict,
		`{"name":" "}`:       http.StatusBadRequest,
		`{"name":"Ghosts","users":["` + staff.ID + `"]}`: http.StatusBadRequest,
	} {
		if w := callAs(t, a, admin, "POST", "/api/admin/groups", body, nil); w.Code != want {
			t.Errorf("%s = %d %s", body, w.Code, w.Body)
		}
	}
	if w := callAs(t, a, admin, "PUT", "/api/admin/groups/"+mentors.ID, `{"name":"Mentors","groups":["`+staff.ID+`"]}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("loop = %d", w.Code)
	}

	user, _ := store.UserByID(t.Context(), a.DB, adaID)
	caller, err := a.callerFor(t.Context(), user)
	want := []string{mentors.ID, staff.ID}
	if want[0] > want[1] {
		want[0], want[1] = want[1], want[0]
	}
	if err != nil || !reflect.DeepEqual(caller.Groups, want) {
		t.Errorf("caller groups = %v, %v", caller.Groups, err)
	}

	match := func(group string) string {
		return `{"apiName":"match","label":"Match","labelPlural":"Matches","nameField":"name","sharingModel":"private",
			"fields":[{"apiName":"name","label":"Name","type":"text"}],
			"accessRules":[{"apiName":"mentors","label":"Mentors see matches","groups":["` + group + `"],"access":"read"}]}`
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/objects", match("6F1C2E9A-0B7D-4C55-9E21-3A4B5C6D7E8F"), nil); w.Code != http.StatusBadRequest {
		t.Errorf("unknown group = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/objects", match(strings.ToLower(staff.ID)), nil); w.Code != http.StatusOK {
		t.Fatalf("object = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/groups/"+staff.ID, "", nil); w.Code != http.StatusConflict ||
		!strings.Contains(w.Body.String(), "Matches › Mentors see matches") {
		t.Errorf("group in use = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/groups/"+mentors.ID, "", nil); w.Code != http.StatusNoContent {
		t.Errorf("delete = %d %s", w.Code, w.Body)
	}
	var left []store.Group
	callAs(t, a, admin, "GET", "/api/admin/groups", "", &left)
	if len(left) != 1 || len(left[0].Groups) != 0 {
		t.Errorf("left = %+v", left)
	}
}
