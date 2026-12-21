package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func TestLanguageRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}

	// The picker is for a person the app already knows, so reading it signed
	// out is refused rather than answered with a list nobody can use.
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/languages", nil))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("signed out = %d", w.Code)
	}
	// A new app has only the language it is written in, and no default: the
	// browser decides, which is what everyone did before this existed.
	var listed languagesOut
	callAs(t, a, standardUser, "GET", "/api/languages", "", &listed)
	if listed.Default != "" || len(listed.Offered) != 1 || listed.Offered[0].Code != "en" || !listed.Offered[0].Enabled {
		t.Errorf("new = %+v", listed)
	}
	if w := callAs(t, a, standardUser, "PUT", "/api/admin/languages", `{"offered":[{"code":"en","label":"English"}]}`, nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}
	// English can't be dropped, disabled, or duplicated, and a language needs
	// a name to show. A default has to be something people may pick.
	for _, body := range []string{
		`{"offered":[]}`,
		`{"offered":[{"code":"es","label":"Spanish","enabled":true}]}`,
		`{"offered":[{"code":"en","label":"English","enabled":false}]}`,
		`{"offered":[{"code":"en","label":"English"},{"code":"en","label":"English"}]}`,
		`{"offered":[{"code":"en","label":"English"},{"code":"es","label":" "}]}`,
		`{"offered":[{"code":"Spanish","label":"Spanish"},{"code":"en","label":"English"}]}`,
		`{"default":"es","offered":[{"code":"en","label":"English"}]}`,
		`{"default":"es","offered":[{"code":"en","label":"English"},{"code":"es","label":"Spanish","enabled":false}]}`,
	} {
		if w := callAs(t, a, admin, "PUT", "/api/admin/languages", body, nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d", body, w.Code)
		}
	}
	// A language the app is still working on is listed, so its progress shows,
	// and left unpickable, so nobody lands on a half-translated screen.
	callAs(t, a, admin, "PUT", "/api/admin/languages",
		`{"default":"","offered":[{"code":"en","label":"English","enabled":true},{"code":"es","label":" Spanish ","enabled":false}]}`, &listed)
	if listed.Offered[1].Code != "es" || listed.Offered[1].Label != "Spanish" || listed.Offered[1].Enabled {
		t.Errorf("saved = %+v", listed)
	}
	// The person's own choice rides in with the rest of what they say about
	// themselves, and is held to the same list: not enabled yet, or not offered
	// at all, is refused rather than half-translating their screen.
	for _, body := range []string{`{"language":"es"}`, `{"language":"de"}`, `{"language":"Spanish"}`} {
		if w := callAs(t, a, standardUser, "PATCH", "/api/auth/me", body, nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d", body, w.Code)
		}
	}
	var me store.PublicUser
	callAs(t, a, standardUser, "PATCH", "/api/auth/me", `{"language":" en "}`, &me)
	if me.Language != "en" {
		t.Errorf("chose = %+v", me)
	}
	// Blank is not choosing: the browser's own setting decides again. A fresh
	// reader each time, since a key the app leaves out of its answer is one
	// that would otherwise keep its previous value here.
	me = store.PublicUser{}
	callAs(t, a, standardUser, "PATCH", "/api/auth/me", `{"language":"  "}`, &me)
	if me.Language != "" {
		t.Errorf("cleared = %+v", me)
	}
	// Once the administrator enables it, the person may pick it.
	callAs(t, a, admin, "PUT", "/api/admin/languages",
		`{"default":"es","offered":[{"code":"en","label":"English","enabled":true},{"code":"es","label":"Spanish","enabled":true}]}`, &listed)
	if listed.Default != "es" {
		t.Errorf("default = %+v", listed)
	}
	me = store.PublicUser{}
	callAs(t, a, standardUser, "PATCH", "/api/auth/me", `{"language":"es"}`, &me)
	if me.Language != "es" {
		t.Errorf("enabled = %+v", me)
	}
	// A language someone picked is left alone when it is later withdrawn:
	// the app falls back to English for them, and the administrator's list
	// only decides what may be chosen from now on.
	callAs(t, a, admin, "PUT", "/api/admin/languages", `{"offered":[{"code":"en","label":"English","enabled":true}]}`, &listed)
	if w := callAs(t, a, standardUser, "GET", "/api/auth/me", "", nil); w.Code != http.StatusOK {
		t.Errorf("still signed in = %d", w.Code)
	}
	// An administrator can also choose it for someone else, from the same list:
	// a language nobody may pick is refused, blank hands the screen back to their
	// browser, and the name they read the app in is audited with the rest.
	var bob store.PublicUser
	callAs(t, a, admin, "POST", "/api/admin/users", `{"email":"bob@x.org","name":"Bob","password":"long enough pw"}`, &bob)
	if w := callAs(t, a, admin, "PATCH", "/api/admin/users/"+bob.ID, `{"language":"es"}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("withdrawn = %d", w.Code)
	}
	me = store.PublicUser{}
	callAs(t, a, admin, "PATCH", "/api/admin/users/"+bob.ID, `{"language":" en "}`, &me)
	if me.Language != "en" {
		t.Errorf("admin chose = %+v", me)
	}
	me = store.PublicUser{}
	callAs(t, a, admin, "PATCH", "/api/admin/users/"+bob.ID, `{"language":"  "}`, &me)
	if me.Language != "" {
		t.Errorf("admin cleared = %+v", me)
	}
}
