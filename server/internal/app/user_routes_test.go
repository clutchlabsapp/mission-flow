package app

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func TestUserAndProfileRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	if w := callAs(t, a, standardUser, "GET", "/api/admin/users", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}

	var sales store.Profile
	if w := callAs(t, a, admin, "POST", "/api/admin/profiles", `{"name":"Sales","permissions":{"objects":{"deal":{"read":true}},"fields":{}}}`, &sales); w.Code != http.StatusOK {
		t.Fatalf("profile = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/profiles", `{"name":"Sales","permissions":{"objects":{},"fields":{}}}`, nil); w.Code != http.StatusConflict {
		t.Errorf("same name = %d", w.Code)
	}

	for body, want := range map[string]int{
		`{"email":"bob","name":"Bob","password":"long enough pw"}`:                                   http.StatusBadRequest,
		`{"email":"bob@x.org","name":"Bob","password":"short"}`:                                      http.StatusBadRequest,
		`{"email":"bob@x.org","name":"Bob","password":"long enough pw","profileId":"` + adaID + `"}`: http.StatusBadRequest,
	} {
		if w := callAs(t, a, admin, "POST", "/api/admin/users", body, nil); w.Code != want {
			t.Errorf("%s = %d %s", body, w.Code, w.Body)
		}
	}
	var bob store.PublicUser
	callAs(t, a, admin, "POST", "/api/admin/users", `{"email":"Bob@X.org","name":"Bob","password":"long enough pw","profileId":"`+sales.ID+`"}`, &bob)
	if bob.Email != "bob@x.org" || *bob.ProfileName != "Sales" || !bob.IsActive {
		t.Fatalf("bob = %+v", bob)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/users", `{"email":"bob@x.org","name":"B","password":"long enough pw"}`, nil); w.Code != http.StatusConflict {
		t.Errorf("same email = %d", w.Code)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/profiles/"+sales.ID, "", nil); w.Code != http.StatusConflict {
		t.Errorf("profile in use = %d", w.Code)
	}

	if err := store.CreateSession(t.Context(), a.DB, "bob-session", bob.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var changed store.PublicUser
	callAs(t, a, admin, "PATCH", "/api/admin/users/"+bob.ID, `{"name":"Robert","profileId":null,"password":"another long one"}`, &changed)
	if changed.Name != "Robert" || changed.ProfileID != nil {
		t.Errorf("changed = %+v", changed)
	}
	if session, _ := store.SessionByToken(t.Context(), a.DB, "bob-session"); session != nil {
		t.Error("a password reset left the session signed in")
	}
	if w := callAs(t, a, admin, "PATCH", "/api/admin/users/"+adaID, `{"isAdmin":false}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("demote self = %d", w.Code)
	}
	if w := callAs(t, a, admin, "PATCH", "/api/admin/users/"+adaID, `{"isActive":false}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("deactivate self = %d", w.Code)
	}
	if w := callAs(t, a, admin, "PATCH", "/api/admin/users/nope", `{}`, nil); w.Code != http.StatusNotFound {
		t.Errorf("unknown user = %d", w.Code)
	}

	callAs(t, a, admin, "PUT", "/api/admin/profiles/"+sales.ID, `{"name":"Sales Team","permissions":{"objects":{},"fields":{"deal.amount":"read"}}}`, &sales)
	if sales.Name != "Sales Team" || sales.UserCount != 0 {
		t.Errorf("updated profile = %+v", sales)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/profiles/"+sales.ID, "", nil); w.Code != http.StatusNoContent {
		t.Errorf("delete profile = %d %s", w.Code, w.Body)
	}
	var profiles []store.Profile
	callAs(t, a, admin, "GET", "/api/admin/profiles", "", &profiles)
	var users []store.PublicUser
	callAs(t, a, admin, "GET", "/api/admin/users", "", &users)
	if len(profiles) != 1 || len(users) != 2 {
		t.Errorf("profiles = %+v, users = %+v", profiles, users)
	}
	var detail string
	a.DB.Read.QueryRow(`SELECT detail FROM audit_log WHERE action = 'profile.updated'`).Scan(&detail)
	var got, want any
	json.Unmarshal([]byte(detail), &got)
	json.Unmarshal([]byte(`{"name":"Sales Team","permissions":{"fields":{"deal.amount":"read"},"objects":{}},"requireMfa":false}`), &want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("audit detail = %s", detail)
	}
}
