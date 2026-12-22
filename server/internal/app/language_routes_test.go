package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// look is the languages in what the app reads before it draws anything.
func look(t *testing.T, a *App) languagesOut {
	t.Helper()
	var out struct {
		Languages languagesOut `json:"languages"`
	}
	callAs(t, a, nil, "GET", "/api/branding", "", &out)
	return out.Languages
}

func TestLanguageRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}

	// A new app has English and no default, and says so to anyone, since the
	// sign-in page is read before anyone has signed in.
	if got := look(t, a); got.Default != "" || len(got.Offered) != 1 || got.Offered[0].Code != "en" || !got.Offered[0].Enabled {
		t.Errorf("new = %+v", got)
	}
	const en = `{"code":"en","label":"English","enabled":true}`
	for _, body := range []string{
		`{"offered":[]}`,
		`{"offered":[{"code":"es","label":"Spanish","enabled":true}]}`,
		`{"offered":[{"code":"en","label":"English","enabled":false}]}`,
		`{"offered":[` + en + `,` + en + `]}`,
		`{"offered":[` + en + `,{"code":"es","label":" "}]}`,
		`{"offered":[` + en + `,{"code":"es","label":"` + strings.Repeat("x", 61) + `"}]}`,
		`{"offered":[` + en + `,{"code":"Spanish","label":"Spanish"}]}`,
		`{"offered":[` + en + `,{"code":"ar","label":"Arabic"}]}`,
		`{"offered":[` + en + `,{"code":"az-arab","label":"Azerbaijani"}]}`,
		`{"offered":[` + strings.Repeat(en+",", 50) + en + `]}`,
		`{"default":"es","offered":[` + en + `]}`,
		`{"default":"es","offered":[` + en + `,{"code":"es","label":"Spanish","enabled":false}]}`,
	} {
		if w := callAs(t, a, admin, "PUT", "/api/admin/languages", body, nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d", body, w.Code)
		}
	}
	// A language still being written is the administrator's alone to see. Any
	// language may be added, one the app has no words for included.
	callAs(t, a, admin, "PUT", "/api/admin/languages",
		`{"offered":[`+en+`,{"code":"es","label":" Spanish ","enabled":false},{"code":"uz-latn","label":"Uzbek","enabled":true}]}`, nil)
	if got := look(t, a); len(got.Offered) != 2 || got.Offered[1].Code != "uz-latn" {
		t.Errorf("saved = %+v", got)
	}
	var all adminLanguagesOut
	callAs(t, a, admin, "GET", "/api/admin/languages", "", &all)
	if len(all.Offered) != 3 || all.Offered[1].Label != "Spanish" || all.Offered[1].Enabled {
		t.Errorf("listed = %+v", all)
	}
	for _, body := range []string{`{"language":"es"}`, `{"language":"de"}`, `{"language":"Spanish"}`} {
		if w := callAs(t, a, standardUser, "PATCH", "/api/auth/me", body, nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d", body, w.Code)
		}
	}
	for _, c := range []struct{ body, want string }{{`{"language":" uz-latn "}`, "uz-latn"}, {`{"language":"  "}`, ""}} {
		var me store.PublicUser
		callAs(t, a, standardUser, "PATCH", "/api/auth/me", c.body, &me)
		if me.Language != c.want {
			t.Errorf("%s = %+v", c.body, me)
		}
	}
	// An administrator may choose for someone else, from the same list.
	var bob store.PublicUser
	callAs(t, a, admin, "POST", "/api/admin/users", `{"email":"bob@x.org","name":"Bob","password":"long enough pw"}`, &bob)
	if w := callAs(t, a, admin, "PATCH", "/api/admin/users/"+bob.ID, `{"language":"es"}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("not on offer = %d", w.Code)
	}
	for _, c := range []struct{ body, want string }{{`{"language":" en "}`, "en"}, {`{"language":"  "}`, ""}} {
		var got store.PublicUser
		callAs(t, a, admin, "PATCH", "/api/admin/users/"+bob.ID, c.body, &got)
		if got.Language != c.want {
			t.Errorf("%s = %+v", c.body, got)
		}
	}
}

func TestTranslationRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	callAs(t, a, admin, "PUT", "/api/admin/languages",
		`{"offered":[{"code":"en","label":"English","enabled":true},{"code":"es","label":"Spanish","enabled":true}]}`, nil)

	for _, path := range []string{"/api/admin/translations/en", "/api/admin/translations/Spanish", "/api/languages/en/words"} {
		if w := callAs(t, a, admin, "GET", path, "", nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d", path, w.Code)
		}
	}
	var listed translationsBody
	callAs(t, a, admin, "GET", "/api/admin/translations/es", "", &listed)
	for key, text := range map[string]string{
		"org.object.person.label":              "Person",
		"org.object.person.labelPlural":        "People",
		"org.object.person.field.salary.label": "Salary",
	} {
		if listed.Source[key] != text {
			t.Errorf("source %s = %q", key, listed.Source[key])
		}
	}
	for _, body := range []string{
		`{}`,
		`{"rows":[{"key":"org.object.person.field.nope.label","text":"X"}]}`,
		`{"rows":[{"key":"nav.home","text":"` + strings.Repeat("x", maxTranslationText+1) + `"}]}`,
	} {
		if w := callAs(t, a, admin, "PATCH", "/api/admin/translations/es", body, nil); w.Code != http.StatusBadRequest {
			t.Errorf("%.60s = %d", body, w.Code)
		}
	}
	var saved []store.TranslationRow
	save := func(rows string) {
		saved = nil
		callAs(t, a, admin, "PATCH", "/api/admin/translations/es", `{"rows":[`+rows+`]}`, &saved)
	}
	save(`{"key":"org.object.person.label","text":"Persona","source":"Person","reviewed":true},{"key":"org.object.person.labelPlural","text":"Personas"}`)
	if len(saved) != 2 || saved[0].Text != "Persona" || saved[0].Source != "Person" || !saved[0].Reviewed {
		t.Errorf("saved = %+v", saved)
	}
	// The organization's words never leave with the app's, nor move the
	// stamp that has every browser ask for the app's again.
	if got := look(t, a); got.Offered[1].Stamp != 0 {
		t.Errorf("stamp = %+v", got)
	}
	save(`{"key":"nav.page.home","text":"Portada"}`)
	first := look(t, a).Offered[1].Stamp
	var words map[string]string
	w := callAs(t, a, nil, "GET", "/api/languages/es/words?v=1", "", &words)
	if len(words) != 1 || words["nav.page.home"] != "Portada" || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("words = %+v %v", words, w.Header())
	}
	save(`{"key":"nav.page.home","text":""}`)
	if second := look(t, a).Offered[1].Stamp; first == 0 || second <= first || len(saved) != 2 {
		t.Errorf("put back: stamps %d then %d, saved %+v", first, second, saved)
	}
	var overview adminLanguagesOut
	callAs(t, a, admin, "GET", "/api/admin/languages", "", &overview)
	if overview.OrgWords != len(listed.Source) || len(overview.Saved["es"]) != 2 {
		t.Errorf("overview = %+v", overview)
	}

	// People's own screens answer in their language; the screens that edit
	// the wording show it as it was written.
	for path, want := range map[string]bool{
		"/api/metadata/objects": true, "/api/metadata/objects/person": true, "/api/nav": true,
		"/api/admin/objects": false, "/api/metadata/objects/person/layout": false,
	} {
		body, err := speak(t, a, admin, "es", path)
		if err != nil || strings.Contains(body, "Persona") != want {
			t.Errorf("%s: %v %s", path, err, body)
		}
	}
	for _, language := range []string{"", "en", "Spanish"} {
		if body, err := speak(t, a, standardUser, language, "/api/metadata/objects"); err != nil || strings.Contains(body, "Persona") {
			t.Errorf("read in %q: %v %s", language, err, body)
		}
	}
}

// speak is a request that says which language it reads in, and the body
// that came back.
func speak(t *testing.T, a *App, caller *auth.Context, language, path string) (string, error) {
	t.Helper()
	r := auth.With(httptest.NewRequest("GET", path, nil), caller)
	if language != "" {
		r.Header.Set("X-Language", language)
	}
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		return "", fmt.Errorf("%d", w.Code)
	}
	return w.Body.String(), nil
}
