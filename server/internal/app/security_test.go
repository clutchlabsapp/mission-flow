package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// A field hidden from someone cannot be learned by filtering, sorting or
// searching on it: how many rows match, and their order, would give its
// values away even with the column left out.
func TestHiddenFieldsCannotBeFilteredSortedOrSearched(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	// A name worked out by formula makes search cover every text field.
	if _, err := a.DB.Write.Exec(`INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, $2, $3, $4)`,
		"55555555-5555-5555-5555-555555555555", "contact",
		`{"apiName":"contact","label":"Contact","labelPlural":"Contacts","nameField":"title","fields":[
			{"apiName":"title","label":"Title","type":"formula","formula":"nickname"},
			{"apiName":"nickname","label":"Nickname","type":"text"},
			{"apiName":"secret","label":"Secret","type":"text"}]}`, true); err != nil {
		t.Fatal(err)
	}
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	for _, body := range []string{`{"data":{"name":"Ada","salary":10}}`, `{"data":{"name":"Bea","salary":20}}`} {
		callAs(t, a, admin, "POST", "/api/records/person", body, nil)
	}
	callAs(t, a, admin, "POST", "/api/records/contact", `{"data":{"nickname":"Al","secret":"zebra-crossing"}}`, nil)
	limited := &auth.Context{UserID: adaID, Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"person": {Read: true}, "contact": {Read: true}},
		Fields:  map[string]meta.FieldAccess{"person.salary": meta.FieldHidden, "contact.secret": meta.FieldHidden},
	}}

	filter := `[{"field":"salary","op":"lt","value":"15"}]`
	for _, path := range []string{
		"/api/records/person?filters=" + filter,
		"/api/records/person?sortField=salary",
	} {
		if w := callAs(t, a, limited, "GET", path, "", nil); w.Code != http.StatusForbidden {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
		if w := callAs(t, a, admin, "GET", path, "", nil); w.Code != http.StatusOK {
			t.Errorf("admin %s: %d %s", path, w.Code, w.Body)
		}
	}
	for _, definition := range []string{
		`{"objectApiName":"person","columns":["name"],"filters":` + filter + `}`,
		`{"objectApiName":"person","columns":["name"],"sorts":[{"field":"salary","direction":"asc"}]}`,
	} {
		if w := callAs(t, a, limited, "POST", "/api/views/preview", definition, nil); w.Code != http.StatusForbidden {
			t.Errorf("preview %s: %d %s", definition, w.Code, w.Body)
		}
		if w := callAs(t, a, limited, "POST", "/api/views", `{"name":"V","definition":`+definition+`}`, nil); w.Code != http.StatusForbidden {
			t.Errorf("save %s: %d %s", definition, w.Code, w.Body)
		}
	}
	// A clicked column header on a hidden field is ignored, as for any
	// column the list cannot order by.
	if w := callAs(t, a, limited, "POST", "/api/views/preview?sortField=salary", `{"objectApiName":"person","columns":["name"]}`, nil); w.Code != http.StatusOK {
		t.Errorf("clicked hidden sort: %d %s", w.Code, w.Body)
	}

	for _, term := range []string{"zebra", "ze"} { // the search index, and a scan
		var seen, all records.Page
		callAs(t, a, limited, "GET", "/api/records/contact?search="+term, "", &seen)
		callAs(t, a, admin, "GET", "/api/records/contact?search="+term, "", &all)
		if seen.Total != 0 || all.Total != 1 {
			t.Errorf("search %q: limited %d, admin %d", term, seen.Total, all.Total)
		}
	}
	var byNickname records.Page
	callAs(t, a, limited, "GET", "/api/records/contact?search=Al", "", &byNickname)
	if byNickname.Total != 1 {
		t.Errorf("search on a visible field: %d", byNickname.Total)
	}
}

// A public form's lookup search matches only what its choices show, so an
// anonymous visitor cannot probe the other fields of the records it offers.
func TestPublicLookupSearchMatchesOnlyShownFields(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	if _, err := a.DB.Write.Exec(`INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, $2, $3, $4)`,
		"55555555-5555-5555-5555-555555555555", "contact",
		`{"apiName":"contact","label":"Contact","labelPlural":"Contacts","nameField":"title","fields":[
			{"apiName":"title","label":"Title","type":"formula","formula":"nickname & \" \" & surname"},
			{"apiName":"nickname","label":"Nickname","type":"text"},
			{"apiName":"surname","label":"Surname","type":"text"},
			{"apiName":"secret","label":"Secret","type":"text"}]}`, true); err != nil {
		t.Fatal(err)
	}
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	callAs(t, a, admin, "POST", "/api/records/contact", `{"data":{"nickname":"Al","surname":"Mason","secret":"zebra-crossing"}}`, nil)
	form := `{"name":"Pick","slug":"pick","definition":{"title":"Pick","sections":[{"fields":[
		{"apiName":"who","label":"Who","type":"reference","referenceTo":"contact"}]}]}}`
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", form, nil); w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	for term, want := range map[string]int{"zebra": 0, "ze": 0, "Al": 1, "Mason": 1} {
		var reply lookupReply
		callAs(t, a, nil, "POST", "/api/forms/pick/lookup/who", `{"search":"`+term+`"}`, &reply)
		if len(reply.Choices) != want {
			t.Errorf("search %q: %+v", term, reply.Choices)
		}
	}
}

func TestSignInIsRateLimited(t *testing.T) {
	a := testApp(t, config.Config{SessionTTLDays: 14})
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse-9"), bcrypt.MinCost)
	seedAda(t, a, string(hash))
	handler := a.Handler()
	for i := range SignInEmailLimit {
		if w := send(handler, "POST", "/api/auth/login", `{"email":"ada@example.com","password":"nope"}`); w.Code != 401 {
			t.Fatalf("attempt %d: %d", i+1, w.Code)
		}
	}
	// Even the right password waits out the window, or guessing would
	// still be told when it had won.
	blocked := send(handler, "POST", "/api/auth/login", `{"email":" ADA@example.com","password":"correct-horse-9"}`)
	if blocked.Code != http.StatusTooManyRequests || blocked.Header().Get("Retry-After") != "600" {
		t.Errorf("past the limit: %d %v", blocked.Code, blocked.Header())
	}
	// Another account from the same address is still under its own limit.
	if w := send(handler, "POST", "/api/auth/login", `{"email":"bea@example.com","password":"nope"}`); w.Code != 401 {
		t.Errorf("another email: %d", w.Code)
	}
	for i := range SignInAddressLimit {
		send(handler, "POST", "/api/auth/login", fmt.Sprintf(`{"email":"user%d@example.com","password":"nope"}`, i))
	}
	if w := send(handler, "POST", "/api/auth/login", `{"email":"new@example.com","password":"nope"}`); w.Code != http.StatusTooManyRequests {
		t.Errorf("past the address limit: %d", w.Code)
	}
}

func TestSessionsAreStoredHashed(t *testing.T) {
	a := testApp(t, config.Config{SessionTTLDays: 14})
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse-9"), bcrypt.MinCost)
	seedAda(t, a, string(hash))
	handler := a.Handler()
	login := send(handler, "POST", "/api/auth/login", `{"email":"ada@example.com","password":"correct-horse-9"}`)
	cookie := login.Result().Cookies()[0]
	var stored string
	if err := a.DB.Read.QueryRow(`SELECT token FROM user_sessions`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == cookie.Value || stored != auth.HashAPIToken(cookie.Value) {
		t.Errorf("stored %q for cookie %q", stored, cookie.Value)
	}
	if w := send(handler, "GET", "/api/auth/me", "", cookie); w.Code != 200 {
		t.Errorf("the cookie does not sign in: %d", w.Code)
	}
	// The stored value is no use as a cookie.
	if w := send(handler, "GET", "/api/auth/me", "", &http.Cookie{Name: cookie.Name, Value: stored}); w.Code != 401 {
		t.Errorf("the stored hash signs in: %d", w.Code)
	}
}

func TestEveryResponseCarriesSecurityHeaders(t *testing.T) {
	a := testApp(t, config.Config{SessionCookieSecure: &[]bool{true}[0]})
	for _, path := range []string{"/health", "/api/auth/me", "/"} {
		w := send(a.Handler(), "GET", path, "")
		h := w.Header()
		if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("X-Frame-Options") != "SAMEORIGIN" ||
			h.Get("Content-Security-Policy") != "frame-ancestors 'self'" || h.Get("Referrer-Policy") != "same-origin" ||
			!strings.HasPrefix(h.Get("Strict-Transport-Security"), "max-age=") {
			t.Errorf("%s: %v", path, h)
		}
	}
	plain := send(testApp(t, config.Config{}).Handler(), "GET", "/health", "")
	if plain.Header().Get("Strict-Transport-Security") != "" {
		t.Error("HSTS sent over plain HTTP")
	}
}

// Someone who may read an object sees its fields, not the formulas and
// rules behind them, which name other objects and what blocks a save.
func TestObjectMetadataLeavesOutFormulasAndRulesForNonAdmins(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	a.DB.Write.Exec(`UPDATE object_definitions SET schema = $1 WHERE api_name = 'person'`,
		`{"apiName":"person","label":"Person","labelPlural":"People","nameField":"name","fields":[
			{"apiName":"name","label":"Name","type":"text"},
			{"apiName":"greeting","label":"Greeting","type":"formula","formula":"\"Hi \" & name","formulaReturnType":"text"}],
		  "validationRules":[{"apiName":"r","label":"R","condition":"name = 'x'","errorMessage":"No x","active":true}]}`)
	for caller, wantSource := range map[*auth.Context]bool{
		standardUser:                   false,
		{UserID: adaID, IsAdmin: true}: true,
	} {
		w := callAs(t, a, caller, "GET", "/api/metadata/objects/person", "", nil)
		body := w.Body.String()
		if w.Code != 200 || strings.Contains(body, `\"Hi \"`) != wantSource ||
			strings.Contains(body, "No x") != wantSource || !strings.Contains(body, `"formulaReturnType":"text"`) {
			t.Errorf("admin %v: %d %s", caller.IsAdmin, w.Code, body)
		}
	}
}

// % and _ typed into a search or filter match themselves.
func TestSearchAndFilterTextIsNotAPattern(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	for _, name := range []string{"Ada", "50% off", "a_b", `back\slash`} {
		callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":`+fmt.Sprintf("%q", name)+`}}`, nil)
	}
	for query, want := range map[string]int{
		"search=%25":   1, // %
		"search=_":     1,
		"search=%5C":   1, // \
		"search=50%25": 1,
		"search=a":     3,
		`filters=[{"field":"name","op":"contains","value":"%25"}]`:    1,
		`filters=[{"field":"name","op":"startsWith","value":"a_"}]`:   1,
		`filters=[{"field":"name","op":"startsWith","value":"%25a"}]`: 0,
	} {
		var page records.Page
		if w := callAs(t, a, admin, "GET", "/api/records/person?"+query, "", &page); w.Code != 200 || page.Total != want {
			t.Errorf("%s: %d, %d records", query, w.Code, page.Total)
		}
	}
}

// Whether a user is a plugin's comes from their kind, never their address:
// a person whose address looks like a plugin's is listed and editable, and a
// plugin's user cannot sign in even with a password and an active flag.
func TestPluginUsersAreKnownByKindNotAddress(t *testing.T) {
	a := testApp(t, config.Config{SessionTTLDays: 14})
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse-9"), bcrypt.MinCost)
	seedAda(t, a, string(hash))
	const plugin = "66666666-6666-6666-6666-666666666666"
	if _, err := a.DB.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active, kind)
		VALUES ($1, 'grants@plugins.mission-flow.invalid', $2, 'Grants (plugin)', $3, $4, 'plugin')`,
		plugin, string(hash), false, true); err != nil {
		t.Fatal(err)
	}
	a.DB.Write.Exec(`UPDATE users SET email = 'ada@plugins.mission-flow.invalid' WHERE id = $1`, adaID)
	handler := a.Handler()
	if w := send(handler, "POST", "/api/auth/login", `{"email":"grants@plugins.mission-flow.invalid","password":"correct-horse-9"}`); w.Code != 401 {
		t.Errorf("a plugin's user signed in: %d", w.Code)
	}
	if w := send(handler, "POST", "/api/auth/login", `{"email":"ada@plugins.mission-flow.invalid","password":"correct-horse-9"}`); w.Code != 200 {
		t.Errorf("a person with a plugin-looking address could not sign in: %d", w.Code)
	}

	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	listed := callAs(t, a, admin, "GET", "/api/admin/users", "", nil).Body.String()
	if !strings.Contains(listed, "ada@plugins.mission-flow.invalid") || strings.Contains(listed, "grants@") {
		t.Errorf("users list: %s", listed)
	}
	if w := callAs(t, a, admin, "PATCH", "/api/admin/users/"+plugin, `{"isActive":true}`, nil); w.Code != http.StatusNotFound {
		t.Errorf("a plugin's user was edited: %d", w.Code)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/tokens", `{"name":"t","userId":"`+plugin+`"}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("a token was issued to a plugin's user: %d %s", w.Code, w.Body)
	}
	w := callAs(t, a, admin, "POST", "/api/admin/users",
		`{"email":"Sneaky@PLUGINS.mission-flow.invalid","name":"S","password":"changeme12345"}`, nil)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "kept for plugins") {
		t.Errorf("a person took a plugin address: %d %s", w.Code, w.Body)
	}
}

func TestTheOldDefaultPasswordIsRefused(t *testing.T) {
	a := testApp(t, config.Config{SessionTTLDays: 14})
	old, _ := bcrypt.GenerateFromPassword([]byte("changeme123"), bcrypt.MinCost)
	seedAda(t, a, string(old))
	if w := send(a.Handler(), "POST", "/api/auth/login", `{"email":"ada@example.com","password":"changeme123"}`); w.Code != http.StatusForbidden {
		t.Errorf("signing in with it = %d %s", w.Code, w.Body)
	}
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	if w := callAs(t, a, admin, "POST", "/api/admin/users",
		`{"email":"new@example.com","name":"New","password":"CHANGEME123"}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("setting it = %d %s", w.Code, w.Body)
	}
}

func TestHealthShowsTheVersionOnlyToPeopleSignedIn(t *testing.T) {
	a := testApp(t, config.Config{SessionTTLDays: 14})
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse-9"), bcrypt.MinCost)
	seedAda(t, a, string(hash))
	handler := a.Handler()
	if w := send(handler, "GET", "/health", ""); w.Code != 200 || w.Body.String() != `{"status":"ok"}` {
		t.Errorf("anonymous = %d %s", w.Code, w.Body)
	}
	login := send(handler, "POST", "/api/auth/login", `{"email":"ada@example.com","password":"correct-horse-9"}`)
	req := httptest.NewRequest("GET", "/health", nil)
	for _, c := range login.Result().Cookies() {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if !strings.Contains(w.Body.String(), `"version"`) {
		t.Errorf("signed in = %s", w.Body)
	}
}

// Another subdomain is the same site to a browser, which sends the cookie
// along with whatever a page there asks for.
func TestAPageOnAnotherSiteChangesNothing(t *testing.T) {
	a := testApp(t, config.Config{SessionTTLDays: 14, TrustedProxies: 1})
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse-9"), bcrypt.MinCost)
	seedAda(t, a, string(hash))
	handler := a.Handler()
	const login = `{"email":"ada@example.com","password":"correct-horse-9"}`
	cookie := send(handler, "POST", "/api/auth/login", login).Result().Cookies()[0]
	rename := func(headers map[string]string, cookies ...*http.Cookie) int {
		r := httptest.NewRequest("PATCH", "http://crm.example.org/api/auth/me", strings.NewReader(`{"name":"Ada Lovelace"}`))
		for name, value := range headers {
			r.Header.Set(name, value)
		}
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w.Code
	}
	for name, tc := range map[string]struct {
		headers map[string]string
		want    int
	}{
		"the app":               {map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "https://crm.example.org"}, 200},
		"another subdomain":     {map[string]string{"Sec-Fetch-Site": "same-site", "Origin": "https://blog.example.org"}, 403},
		"another site":          {map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, 403},
		"an older browser":      {map[string]string{"Origin": "https://crm.example.org"}, 200},
		"one, from elsewhere":   {map[string]string{"Origin": "https://blog.example.org"}, 403},
		"one, by another proxy": {map[string]string{"Origin": "https://www.example.org", "X-Forwarded-Host": "www.example.org"}, 200},
		"not a browser":         {nil, 200},
	} {
		if got := rename(tc.headers, cookie); got != tc.want {
			t.Errorf("%s: %d, want %d", name, got, tc.want)
		}
	}
	elsewhere := map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}
	for path, want := range map[string]int{
		// Signing someone in to an account they didn't choose is refused
		// without a cookie too; what needs none, such as a form, is not.
		"/api/auth/login":           403,
		"/api/forms/nothing/submit": 404,
	} {
		r := httptest.NewRequest("POST", "http://crm.example.org"+path, strings.NewReader(login))
		for name, value := range elsewhere {
			r.Header.Set(name, value)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s from another site: %d, want %d", path, w.Code, want)
		}
	}
}

// A password someone else gave a person stops working after two days, and
// can't be kept as their own.
func TestAPasswordFromSomeoneElseIsTemporary(t *testing.T) {
	ctx := t.Context()
	a := testApp(t, config.Config{SessionTTLDays: 14})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	const temporary, own = "given-by-ada-1", "chosen-by-bea-2"
	bea := func() *store.User {
		t.Helper()
		user, err := store.UserByEmail(ctx, a.DB, "bea@example.com")
		if err != nil || user == nil {
			t.Fatal(user, err)
		}
		return user
	}
	isTemporary := func(user *store.User) bool {
		return user.PasswordExpiresAt != nil && time.Until(*user.PasswordExpiresAt).Round(time.Hour) == 48*time.Hour
	}
	login := func(password string) *httptest.ResponseRecorder {
		return send(a.Handler(), "POST", "/api/auth/login", `{"email":"bea@example.com","password":"`+password+`"}`)
	}

	answers(t, a, admin, 200, `POST /api/admin/users {"email":"bea@example.com","name":"Bea","password":"`+temporary+`"}`)
	if !isTemporary(bea()) {
		t.Fatalf("a new person's password expires at %v", bea().PasswordExpiresAt)
	}
	w := login(temporary)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "passwordExpiresAt") {
		t.Fatalf("sign-in = %d %s", w.Code, w.Body)
	}
	cookie := w.Result().Cookies()[0]
	if ends := time.Until(cookie.Expires); ends > 48*time.Hour {
		t.Errorf("the session outlasts the password: %v", ends)
	}
	change := func(from, to string) int {
		return send(a.Handler(), "POST", "/api/auth/password", `{"currentPassword":"`+from+`","newPassword":"`+to+`"}`, cookie).Code
	}
	if code := change(temporary, temporary); code != 400 {
		t.Errorf("the temporary password was kept: %d", code)
	}
	if code := change(temporary, own); code != 204 || bea().PasswordExpiresAt != nil {
		t.Errorf("their own password: %d, expires %v", code, bea().PasswordExpiresAt)
	}

	answers(t, a, admin, 200, "PATCH /api/admin/users/"+bea().ID+` {"password":"`+temporary+`"}`)
	if !isTemporary(bea()) {
		t.Errorf("a password an administrator reset expires at %v", bea().PasswordExpiresAt)
	}
	a.DB.Write.Exec(`UPDATE users SET password_expires_at = $1 WHERE email = 'bea@example.com'`, a.DB.Time(time.Now().Add(-time.Minute)))
	if w := login(temporary); w.Code != 403 || !strings.Contains(w.Body.String(), "expired") || len(w.Result().Cookies()) != 0 {
		t.Errorf("an expired password = %d %s", w.Code, w.Body)
	}
	if w := login("a wrong password"); w.Code != 401 {
		t.Errorf("a wrong password says more than usual: %d %s", w.Code, w.Body)
	}

	// What an administrator sets for themselves is their own choice.
	answers(t, a, admin, 200, "PATCH /api/admin/users/"+adaID+` {"password":"chosen-by-ada-3"}`)
	if ada, _ := store.UserByID(ctx, a.DB, adaID); ada.PasswordExpiresAt != nil {
		t.Errorf("an administrator's own password expires at %v", ada.PasswordExpiresAt)
	}
}
