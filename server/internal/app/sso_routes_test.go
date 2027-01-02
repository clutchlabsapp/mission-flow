package app

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

var idpKey, _ = rsa.GenerateKey(rand.Reader, 2048)

func idpPart(v any) string {
	raw, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(raw)
}

// fakeIdP is a provider at https://example.com. The code people bring back
// is the nonce their sign-in started with, so it needs no memory; it checks
// the PKCE verifier against the challenge it was sent.
type fakeIdP struct {
	claims     map[string]any
	challenges map[string]string
}

func (p *fakeIdP) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/.well-known/openid-configuration":
		json.NewEncoder(w).Encode(map[string]string{"issuer": "https://example.com", "authorization_endpoint": "https://example.com/authorize",
			"token_endpoint": "https://example.com/token", "jwks_uri": "https://example.com/keys"})
	case "/keys":
		json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{"kty": "RSA", "kid": "k1", "use": "sig",
			"n": base64.RawURLEncoding.EncodeToString(idpKey.N.Bytes()), "e": "AQAB"}}})
	case "/token":
		r.ParseForm()
		code := r.PostForm.Get("code")
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if r.PostForm.Get("client_secret") != "s3cret" || p.challenges[code] != base64.RawURLEncoding.EncodeToString(sum[:]) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		claims := map[string]any{"iss": "https://example.com", "aud": "app", "exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
			"nonce": code, "sub": "grace-1", "email": "grace@acme.org", "email_verified": true, "name": "Grace Hopper",
			"groups": []any{"program-staff"}}
		maps.Copy(claims, p.claims)
		for k, v := range claims {
			if v == nil {
				delete(claims, k)
			}
		}
		text := idpPart(map[string]any{"alg": "RS256", "kid": "k1"}) + "." + idpPart(claims)
		digest := sha256.Sum256([]byte(text))
		signature, _ := rsa.SignPKCS1v15(rand.Reader, idpKey, crypto.SHA256, digest[:])
		json.NewEncoder(w).Encode(map[string]string{"id_token": text + "." + base64.RawURLEncoding.EncodeToString(signature)})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

type ssoFixture struct {
	a              *App
	idp            *fakeIdP
	admin          *auth.Context
	secret         string
	staff, manager string
}

func profileNamed(t *testing.T, a *App, name string, admin bool) string {
	t.Helper()
	p := &store.Profile{Name: name, Permissions: meta.PermissionSet{Objects: map[string]meta.ObjectPermission{}, Fields: map[string]meta.FieldAccess{}}}
	if admin {
		p.Permissions.AdminTypes = []meta.AdminType{meta.AdminUsers}
	}
	if err := store.SaveProfile(context.Background(), a.DB, p); err != nil {
		t.Fatal(err)
	}
	return p.ID
}

func (f *ssoFixture) values(extra map[string]string) map[string]string {
	values := map[string]string{"displayName": "Acme", "issuer": "https://example.com", "clientId": "app", "clientSecret": "s3cret",
		"rules":          `[{"groups":["program-admin","site-director"],"profileId":"` + f.manager + `"},{"groups":["program-staff"],"profileId":"` + f.staff + `"}]`,
		"defaultProfile": f.staff, "enabled": "on"}
	maps.Copy(values, extra)
	return values
}

func (f *ssoFixture) save(t *testing.T, slug string, values map[string]string, confirm string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"values": values, "password": adaPassword, "code": codeAt(t, f.secret, time.Now()),
		"confirmAccount": confirm})
	// Each save uses up a code, so the next waits for the next one.
	if _, err := f.a.DB.Write.Exec(`UPDATE users SET mfa_last_step = NULL`); err != nil {
		t.Fatal(err)
	}
	return callAs(t, f.a, f.admin, "PUT", "/api/admin/plugins/_sso/connections/"+slug, string(body), nil)
}

func ssoApp(t *testing.T) *ssoFixture {
	t.Helper()
	a := testApp(t, config.Config{SessionTTLDays: 1})
	f := &ssoFixture{a: a, idp: &fakeIdP{challenges: map[string]string{}}}
	reach(t, a, f.idp)
	f.admin, f.secret = adminWithTwoStep(t, a)
	sendingAccount(t, a)
	f.staff, f.manager = profileNamed(t, a, "Program Staff", false), profileNamed(t, a, "Program Admin", true)
	if w := f.save(t, "acme", f.values(nil), ""); w.Code != http.StatusOK {
		t.Fatalf("saving the provider = %d %s", w.Code, w.Body)
	}
	return f
}

// trip starts a sign-in, goes to the provider and comes back, and says
// where the browser was sent and the session cookie set, if any.
func (f *ssoFixture) trip(t *testing.T, caller *auth.Context, query string) (*url.URL, *http.Cookie) {
	t.Helper()
	start := httptest.NewRequest("GET", "/api/auth/sso/acme/start?"+query, nil)
	if caller != nil {
		start = auth.With(start, caller)
	}
	w := serve(t, f.a, start)
	if w.Code != http.StatusFound {
		t.Fatalf("start = %d %s", w.Code, w.Body)
	}
	to, _ := url.Parse(w.Header().Get("Location"))
	if to.Host != "example.com" {
		return to, nil
	}
	q := to.Query()
	f.idp.challenges[q.Get("nonce")] = q.Get("code_challenge")
	attempt := cookieNamed(w, ssoCookie)
	back := httptest.NewRequest("GET", "/api/auth/sso/acme/callback?"+url.Values{"state": {q.Get("state")}, "code": {q.Get("nonce")}}.Encode(), nil)
	if attempt != nil {
		back.AddCookie(attempt)
	}
	if caller != nil {
		back = auth.With(back, caller)
	}
	w = serve(t, f.a, back)
	if w.Code != http.StatusFound {
		t.Fatalf("callback = %d %s", w.Code, w.Body)
	}
	to, _ = url.Parse(w.Header().Get("Location"))
	return to, cookieNamed(w, auth.CookieName)
}

func cookieNamed(w *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == name && c.Value != "" {
			return c
		}
	}
	return nil
}

func userByEmail(t *testing.T, a *App, address string) *store.User {
	t.Helper()
	u, err := store.UserByEmail(context.Background(), a.DB, address)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestSSOMakesLinksAndMovesPeople(t *testing.T) {
	f := ssoApp(t)
	var choices []ssoChoice
	if w := callAs(t, f.a, nil, "GET", "/api/auth/sso/providers", "", &choices); w.Code != 200 || len(choices) != 1 || choices[0].Name != "Acme" {
		t.Fatalf("providers = %d %v", w.Code, choices)
	}

	// Someone new gets an account on the profile their group gives.
	to, session := f.trip(t, nil, "next=/records/person")
	if session == nil || to.Path != "/records/person" {
		t.Fatalf("sent to %s, session %v", to, session)
	}
	grace := userByEmail(t, f.a, "grace@acme.org")
	if grace == nil || grace.Name != "Grace Hopper" || *grace.ProfileID != f.staff || grace.SSOConnectionID != "acme" || grace.SSOSubject != "grace-1" {
		t.Fatalf("made %+v", grace)
	}

	// A change of groups moves her at the next sign-in, the higher rule
	// winning; so do a new name and email.
	f.idp.claims = map[string]any{"groups": []any{"program-staff", "program-admin"}, "email": "g.hopper@acme.org", "name": "Grace B. Hopper"}
	if _, session := f.trip(t, nil, ""); session == nil {
		t.Fatal("no session")
	}
	moved := userByEmail(t, f.a, "g.hopper@acme.org")
	if moved == nil || moved.ID != grace.ID || *moved.ProfileID != f.manager || moved.Name != "Grace B. Hopper" {
		t.Fatalf("moved %+v", moved)
	}

	// Someone with a password account already is linked by their email.
	if err := store.CreateUser(context.Background(), f.a.DB, &store.User{Email: "alan@acme.org", Name: "Alan", PasswordHash: "h",
		IsActive: true}); err != nil {
		t.Fatal(err)
	}
	f.idp.claims = map[string]any{"sub": "alan-9", "email": "ALAN@acme.org", "name": "Alan Turing", "groups": []any{"program-staff"}}
	if _, session := f.trip(t, nil, ""); session == nil {
		t.Fatal("no session")
	}
	if alan := userByEmail(t, f.a, "alan@acme.org"); alan.SSOSubject != "alan-9" || *alan.ProfileID != f.staff {
		t.Errorf("linked %+v", alan)
	}

	// No groups claim at all is the default profile.
	f.idp.claims = map[string]any{"sub": "ida-2", "email": "ida@acme.org", "name": nil, "groups": nil}
	if _, session := f.trip(t, nil, ""); session == nil {
		t.Fatal("no session")
	}
	if ida := userByEmail(t, f.a, "ida@acme.org"); ida == nil || *ida.ProfileID != f.staff || ida.Name != "ida" {
		t.Errorf("default %+v", ida)
	}
	actions := auditActions(t, f.a)
	for _, want := range []string{"user.created", "user.updated", "auth.signIn"} {
		if !strings.Contains(actions, want) {
			t.Errorf("audit %s has no %s", actions, want)
		}
	}
}

func TestSSOTurnsAwayWhatItShould(t *testing.T) {
	f := ssoApp(t)
	refused := func(name, reason string) {
		t.Helper()
		to, session := f.trip(t, nil, "")
		if session != nil || to.Path != "/login" || to.Query().Get("ssoError") != reason {
			t.Errorf("%s: sent to %s, session %v", name, to, session)
		}
	}
	f.idp.claims = map[string]any{"groups": []any{"volunteers"}}
	refused("no rule matches", "noRule")
	if !strings.Contains(auditActions(t, f.a), "auth.signInFailed") {
		t.Error("the refusal isn't in the audit log")
	}
	f.idp.claims = map[string]any{"email_verified": false}
	refused("unverified email", "email")
	if w := f.save(t, "acme", f.values(map[string]string{"allowedDomains": "staff.acme.org"}), ""); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	f.idp.claims = nil
	refused("another domain", "email")
	if w := f.save(t, "acme", f.values(map[string]string{"allowedDomains": ""}), ""); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}

	// Someone turned off stays out.
	if _, session := f.trip(t, nil, ""); session == nil {
		t.Fatal("no session")
	}
	if _, err := f.a.DB.Write.Exec(`UPDATE users SET is_active = $1 WHERE email = 'grace@acme.org'`, false); err != nil {
		t.Fatal(err)
	}
	refused("inactive", "inactive")

	// An email linked to another sign-in isn't taken over.
	f.idp.claims = map[string]any{"sub": "other", "email": "grace@acme.org"}
	refused("linked elsewhere", "taken")

	// A provider that is off, a lost cookie, and a wrong state.
	if w := f.save(t, "acme", f.values(map[string]string{"enabled": "off"}), ""); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if to, _ := f.trip(t, nil, ""); to.Query().Get("ssoError") != "off" {
		t.Errorf("off: %s", to)
	}
	w := serve(t, f.a, httptest.NewRequest("GET", "/api/auth/sso/acme/callback?state=x&code=y", nil))
	if to, _ := url.Parse(w.Header().Get("Location")); to.Query().Get("ssoError") != "expired" {
		t.Errorf("no cookie: %s", to)
	}
	var choices []ssoChoice
	if callAs(t, f.a, nil, "GET", "/api/auth/sso/providers", "", &choices); len(choices) != 0 {
		t.Errorf("an off provider is offered: %v", choices)
	}
}

func TestSSOCanAskForTwoStepSignIn(t *testing.T) {
	f := ssoApp(t)
	if _, err := f.a.DB.Write.Exec(`UPDATE profiles SET require_mfa = $1 WHERE id = $2`, true, f.a.DB.ID(f.staff)); err != nil {
		t.Fatal(err)
	}
	// Trusted, the provider's sign-in is enough.
	if _, session := f.trip(t, nil, ""); session == nil {
		t.Fatal("trusted: no session")
	}
	if w := f.save(t, "acme", f.values(map[string]string{"trustMfa": "off"}), ""); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	to, session := f.trip(t, nil, "")
	back, _ := url.ParseQuery(to.Fragment)
	if session != nil || to.Path != "/login" || back.Get("mfa") != "enroll" || back.Get("ticket") == "" {
		t.Errorf("not trusted: sent to %s, session %v", to, session)
	}
}

func TestSSOTestSignInShowsWhatCameBack(t *testing.T) {
	f := ssoApp(t)
	f.idp.claims = map[string]any{"groups": []any{"volunteers", "site-director"}}
	to, session := f.trip(t, f.admin, "test=1")
	if session != nil || to.Path != "/admin/single-sign-on" {
		t.Fatalf("sent to %s, session %v", to, session)
	}
	fragment, _ := url.ParseQuery(to.Fragment)
	raw, _ := base64.RawURLEncoding.DecodeString(fragment.Get("result"))
	var test ssoTest
	if err := json.Unmarshal(raw, &test); err != nil || test.Rule != 0 || test.ProfileID != f.manager || len(test.Groups) != 2 || test.Refusal != "" {
		t.Errorf("test = %+v %v", test, err)
	}
	if userByEmail(t, f.a, "grace@acme.org") != nil {
		t.Error("a test made an account")
	}
	// Only someone who looks after users can test.
	staff := &auth.Context{UserID: adaID, Name: "Ada"}
	if w := serve(t, f.a, auth.With(httptest.NewRequest("GET", "/api/auth/sso/acme/start?test=1", nil), staff)); w.Code != http.StatusForbidden {
		t.Errorf("a test by someone else = %d", w.Code)
	}
}

func TestSSOSettingsAreChecked(t *testing.T) {
	f := ssoApp(t)
	var adminProfile string
	if err := f.a.DB.Read.QueryRow(`SELECT id FROM profiles WHERE builtin = $1`, store.BuiltinAdmin).Scan(&adminProfile); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		values map[string]string
		want   string
	}{
		"no rules":        {map[string]string{"rules": `[]`}, "at least one profile rule"},
		"an empty rule":   {map[string]string{"rules": `[{"groups":[],"profileId":"` + f.staff + `"}]`}, "needs at least one group"},
		"unknown profile": {map[string]string{"rules": `[{"groups":["a"],"profileId":"` + adaID + `"}]`}, "Unknown profile"},
		"admin default":   {map[string]string{"defaultProfile": f.manager}, "can't be one that opens"},
		"no issuer":       {map[string]string{"issuer": ""}, "Issuer URL is required"},
		"bad issuer":      {map[string]string{"issuer": "https://example.com/other"}, "didn't answer as expected"},
		"reserved param":  {map[string]string{"extraParams": "state=x"}, "sets state"},
	} {
		if w := f.save(t, "acme", f.values(c.values), ""); w.Code == http.StatusOK || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%s = %d %s", name, w.Code, w.Body)
		}
	}
	if w := f.save(t, "bad_slug", f.values(nil), ""); w.Code != http.StatusBadRequest {
		t.Errorf("a bad slug = %d", w.Code)
	}
	// Rules may give the Admin profile.
	rules := `[{"groups":["it"],"profileId":"` + adminProfile + `"}]`
	if w := f.save(t, "acme", f.values(map[string]string{"rules": rules}), ""); w.Code != http.StatusOK {
		t.Errorf("an admin rule = %d %s", w.Code, w.Body)
	}

	// The list shows no secret.
	var list struct {
		Providers []ssoView `json:"providers"`
	}
	w := callAs(t, f.a, f.admin, "GET", "/api/admin/plugins/_sso/connections", "", &list)
	if w.Code != 200 || len(list.Providers) != 1 || strings.Contains(w.Body.String(), "s3cret") ||
		list.Providers[0].RedirectURI != "http://example.com/api/auth/sso/acme/callback" {
		t.Errorf("list = %d %s", w.Code, w.Body)
	}
}

func TestANewIssuerForgetsWhoSignedIn(t *testing.T) {
	f := ssoApp(t)
	if _, session := f.trip(t, nil, ""); session == nil {
		t.Fatal("no session")
	}
	// The fake answers only as https://example.com, so an override stands
	// in for a provider that moved.
	moved := f.values(map[string]string{"issuer": "https://example.com/", "authorizationUrl": "https://example.com/authorize",
		"tokenUrl": "https://example.com/token", "keysUrl": "https://example.com/keys"})
	var asked struct {
		ConfirmAccount accountChange `json:"confirmAccount"`
	}
	w := f.save(t, "acme", moved, "")
	json.Unmarshal(w.Body.Bytes(), &asked)
	if w.Code != 200 || asked.ConfirmAccount.AccountTo != "https://example.com/" {
		t.Fatalf("not asked: %d %s", w.Code, w.Body)
	}
	if grace := userByEmail(t, f.a, "grace@acme.org"); grace.SSOConnectionID != "acme" {
		t.Fatal("unlinked before confirming")
	}
	if w := f.save(t, "acme", moved, "https://example.com/"); w.Code != 200 {
		t.Fatalf("confirmed = %d %s", w.Code, w.Body)
	}
	if grace := userByEmail(t, f.a, "grace@acme.org"); grace.SSOConnectionID != "" {
		t.Errorf("still linked: %+v", grace)
	}
	if w := callAs(t, f.a, f.admin, "DELETE", "/api/admin/plugins/_sso/connections/acme", "", nil); w.Code != http.StatusNoContent && w.Code != http.StatusOK {
		t.Errorf("delete = %d %s", w.Code, w.Body)
	}
	if !strings.Contains(auditActions(t, f.a), "sso.deleted") {
		t.Error("no audit of the removal")
	}
}
