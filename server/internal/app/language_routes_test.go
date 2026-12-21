package app

import (
	"encoding/json"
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

func TestTranslationRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}

	// Editing wording is admin work: a signed-out reader and a signed-in
	// non-admin are both turned away from the list and the save.
	for _, caller := range []any{nil, standardUser} {
		r := httptest.NewRequest("GET", "/api/admin/translations/es", nil)
		if caller != nil {
			r = auth.With(r, caller.(*auth.Context))
		}
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized && w.Code != http.StatusForbidden {
			t.Errorf("reading as %v = %d", caller, w.Code)
		}
	}
	// English is the language the app is written in, so there is nothing to
	// translate it into, and a code that is not a code is refused.
	for _, path := range []string{"/api/admin/translations/en", "/api/admin/translations/Spanish"} {
		if w := callAs(t, a, admin, "GET", path, "", nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d", path, w.Code)
		}
	}
	// The list carries the words the server owns: an object's label, its
	// plural, a field's label, a layout section's heading, a related list's
	// name. They come back in key order so the screen is stable.
	var listed translationsBody
	callAs(t, a, admin, "GET", "/api/admin/translations/es", "", &listed)
	have := map[string]string{}
	for _, one := range listed.Source {
		have[one.Key] = one.Text
	}
	for _, want := range []struct{ key, text string }{
		{"object.person.label", "Person"},
		{"object.person.labelPlural", "People"},
		{"object.person.field.salary.label", "Salary"},
		{"object.person.layout.section.1.label", "Main"},
		{"object.person.layout.related.group.x.label", "Groups"},
	} {
		if have[want.key] != want.text {
			t.Errorf("source %s = %q", want.key, have[want.key])
		}
	}
	for i := 1; i < len(listed.Source); i++ {
		if listed.Source[i-1].Key > listed.Source[i].Key {
			t.Errorf("source not sorted at %d", i)
			break
		}
	}
	// A word the server owns but does not have is a typo, refused; a word the
	// web app carries in itself is keyed by its own catalog and passes through.
	for _, body := range []string{
		`{"rows":[{"key":"object.person.field.nope.label","text":"X"}]}`,
		`{"rows":[{"key":"plugin.square.field.mode.label","text":"X"}]}`,
	} {
		if w := callAs(t, a, admin, "PATCH", "/api/admin/translations/es", body, nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d", body, w.Code)
		}
	}
	// Saving one word leaves the rest alone, and the screen reads back the
	// word it now has, with the English it was made from so it can be called
	// outdated later.
	var saved []store.TranslationRow
	callAs(t, a, admin, "PATCH", "/api/admin/translations/es",
		`{"rows":[{"key":"object.person.label","text":"Personne","source":"Person","reviewed":true}]}`, &saved)
	if len(saved) != 1 || saved[0].Key != "object.person.label" || saved[0].Text != "Personne" || !saved[0].Reviewed {
		t.Errorf("saved = %+v", saved)
	}
	// A second admin editing a different word cannot overwrite the first.
	callAs(t, a, admin, "PATCH", "/api/admin/translations/es",
		`{"rows":[{"key":"object.person.field.salary.label","text":"Wage","source":"Salary"}]}`, &saved)
	if len(saved) != 2 {
		t.Errorf("merged = %+v", saved)
	}
	// A blank text drops one word back to the app's own wording.
	callAs(t, a, admin, "PATCH", "/api/admin/translations/es",
		`{"rows":[{"key":"object.person.label","text":""}]}`, &saved)
	if len(saved) != 1 || saved[0].Key != "object.person.field.salary.label" {
		t.Errorf("dropped = %+v", saved)
	}
	// The words ride in with the language list, for the language the app
	// asked about by header, so one read gives the app both. English, and no
	// header at all, get none: there is nothing to lay over the app's own.
	var withWords languagesOut
	callAs(t, a, standardUser, "GET", "/api/languages", "", &withWords)
	if len(withWords.Words) != 0 {
		t.Errorf("no header = %+v", withWords.Words)
	}
	r := auth.With(httptest.NewRequest("GET", "/api/languages", nil), standardUser)
	r.Header.Set("X-Language", "es")
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, r)
	var asked languagesOut
	if err := json.Unmarshal(w.Body.Bytes(), &asked); err != nil {
		t.Fatal(err)
	}
	if len(asked.Words) != 1 || asked.Words["object.person.field.salary.label"] != "Wage" {
		t.Errorf("asked = %+v", asked.Words)
	}
}
