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

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// oneManifest signs people in with a pretend provider, and has no logic.
func oneManifest(claim string) plugins.Manifest {
	m := plugins.Manifest{Format: 1, ID: "one", Name: "One", Version: "1.0.0",
		Connections: []plugins.Connection{{ID: "idp", Label: "Provider", Hosts: []string{"example.com"},
			Auth: plugins.ConnectionAuth{Kind: plugins.AuthSignIn, Username: "clientId", Password: "clientSecret"},
			Fields: []plugins.ConnectionField{{Key: "org", Label: "Organization"}, {Key: "clientId", Label: "Client ID"},
				{Key: "clientSecret", Label: "Client secret", Secret: true}}}},
		SignIn: &plugins.SignIn{Connection: "idp", Label: "One", Issuer: "https://example.com",
			Organization: plugins.SignInOrganization{Claim: claim, Field: "org"}}}
	if claim == plugins.ClaimEntra {
		m.SignIn.Issuer = "https://example.com/{org}/v2.0"
	}
	return m
}

var providerKey, _ = rsa.GenerateKey(rand.Reader, 2048)

func part(v any) string {
	raw, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(raw)
}

func signed(header, claims map[string]any) string {
	text := part(header) + "." + part(claims)
	digest := sha256.Sum256([]byte(text))
	signature, _ := rsa.SignPKCS1v15(rand.Reader, providerKey, crypto.SHA256, digest[:])
	return text + "." + base64.RawURLEncoding.EncodeToString(signature)
}

// idp is the pretend provider. The code people bring back is the nonce
// their sign-in started with, so it needs no memory.
type idp struct {
	issuer, says string
	claims       map[string]any
	header       map[string]any
	form         url.Values
}

func (p *idp) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case strings.TrimPrefix(p.issuer, "https://example.com") + "/.well-known/openid-configuration":
		json.NewEncoder(w).Encode(map[string]string{"issuer": p.says, "authorization_endpoint": "https://example.com/authorize?x=1",
			"token_endpoint": "https://example.com/token", "jwks_uri": "https://example.com/keys"})
	case "/keys":
		json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{"kty": "EC", "kid": "ec"}, {"kty": "RSA", "kid": "k1", "use": "sig",
			"n": base64.RawURLEncoding.EncodeToString(providerKey.N.Bytes()), "e": "AQAB"}}})
	case "/token":
		r.ParseForm()
		p.form = r.PostForm
		if r.PostForm.Get("client_secret") != "s3cret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		claims := map[string]any{"iss": p.issuer, "aud": "app", "exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
			"nonce": r.PostForm.Get("code")}
		maps.Copy(claims, p.claims)
		header := map[string]any{"alg": "RS256", "kid": "k1"}
		maps.Copy(header, p.header)
		json.NewEncoder(w).Encode(map[string]string{"id_token": signed(header, claims)})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// signInApp is a server with the plugin installed and its keys saved.
func signInApp(t *testing.T, claim, org string) (*App, *idp, *auth.Context) {
	t.Helper()
	ctx := context.Background()
	a := testApp(t, config.Config{SessionTTLDays: 1})
	installShop(t, a, verifyLogic, nil)
	m := oneManifest(claim)
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
	installer := a.pluginInstaller()
	plan, err := installer.Plan(ctx, plugins.Release{URL: "https://example.com/one", Tag: "v1.0.0", Commit: strings.Repeat("c", 40), Manifest: m})
	if err != nil {
		t.Fatal(err)
	}
	plan.Enabled = true
	if _, err := installer.Install(ctx, plan, nil); err != nil {
		t.Fatal(err)
	}
	issuer, err := plugins.FillBlanks(m.SignIn.Issuer, map[string]string{"org": org})
	if err != nil {
		t.Fatal(err)
	}
	p := &idp{issuer: issuer, says: issuer}
	reach(t, a, p)
	admin, secret := adminWithTwoStep(t, a)
	sendingAccount(t, a)
	body := `{"values":{"org":"` + org + `","clientId":"app","clientSecret":"s3cret"},"password":"` + adaPassword + `","code":"` +
		codeAt(t, secret, time.Now()) + `"}`
	p.says = "https://elsewhere.example"
	if w := callAs(t, a, admin, "PUT", "/api/admin/plugins/one/connections/idp", body, nil); w.Code != http.StatusBadRequest {
		t.Fatalf("a provider that calls itself something else = %d %s", w.Code, w.Body)
	}
	p.says = issuer
	if w := callAs(t, a, admin, "PUT", "/api/admin/plugins/one/connections/idp", body, nil); w.Code != http.StatusOK {
		t.Fatalf("saving keys = %d %s", w.Code, w.Body)
	}
	return a, p, admin
}

func cookieNamed(w *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == name && c.Value != "" {
			return c
		}
	}
	return nil
}

// comeBack finishes a trip as the provider would, and says where the
// person ends up.
func comeBack(t *testing.T, a *App, caller *auth.Context, address string, cookie *http.Cookie) (*url.URL, *httptest.ResponseRecorder) {
	t.Helper()
	sent, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	q := sent.Query()
	r := auth.With(httptest.NewRequest("GET", "/api/sign-in/one/return?"+url.Values{"state": {q.Get("state")}, "code": {q.Get("nonce")}}.Encode(), nil), caller)
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := serve(t, a, r)
	if w.Code != http.StatusFound {
		t.Fatalf("return = %d %s", w.Code, w.Body)
	}
	to, _ := url.Parse(w.Header().Get("Location"))
	return to, w
}

// trip is signing in from the sign-in page and back.
func trip(t *testing.T, a *App) (*url.URL, *httptest.ResponseRecorder) {
	t.Helper()
	w := callAs(t, a, nil, "GET", "/api/sign-in/one/start?next=/o/person", "", nil)
	if w.Code != http.StatusFound {
		t.Fatalf("start = %d %s", w.Code, w.Body)
	}
	return comeBack(t, a, nil, w.Header().Get("Location"), cookieNamed(w, signInCookie))
}

func TestSigningInWithAProvider(t *testing.T) {
	a, p, admin := signInApp(t, plugins.ClaimGoogle, "example.org")
	var choices []signInChoice
	callAs(t, a, nil, "GET", "/api/sign-in", "", &choices)
	if len(choices) != 1 || choices[0].Label != "One" {
		t.Fatalf("choices = %+v", choices)
	}
	p.claims = map[string]any{"sub": "42", "hd": "Example.org", "email": "ada@example.com", "email_verified": true, "name": "Ada L"}

	// The same email as an account's isn't enough: it was never connected.
	if to, w := trip(t, a); to.Path != "/login" || to.Query().Get("signInError") != "notConnected" || cookieNamed(w, auth.CookieName) != nil {
		t.Errorf("before connecting: %s", to)
	}

	// Connecting takes the password, and the same person coming back.
	if w := callAs(t, a, admin, "POST", "/api/sign-in/one/connect", `{"password":"wrong"}`, nil); w.Code != http.StatusForbidden {
		t.Errorf("a wrong password = %d", w.Code)
	}
	var begun struct{ URL string }
	w := callAs(t, a, admin, "POST", "/api/sign-in/one/connect", `{"password":"`+adaPassword+`"}`, &begun)
	sent, _ := url.Parse(begun.URL)
	if q := sent.Query(); sent.Host != "example.com" || q.Get("client_id") != "app" || q.Get("hd") != "example.org" || q.Get("x") != "1" ||
		q.Get("code_challenge") == "" || !strings.HasSuffix(q.Get("redirect_uri"), "/api/sign-in/one/return") {
		t.Fatalf("sent to %s", begun.URL)
	}
	cookie := cookieNamed(w, signInCookie)
	if to, _ := comeBack(t, a, nil, begun.URL, cookie); to.Query().Get("signInError") != "expired" {
		t.Errorf("someone else finishing: %s", to)
	}
	if to, _ := comeBack(t, a, admin, begun.URL, nil); to.Query().Get("signInError") != "expired" {
		t.Errorf("another browser finishing: %s", to)
	}
	if to, _ := comeBack(t, a, admin, begun.URL, cookie); to.String() != "/account?signInConnected=one" {
		t.Fatalf("connected: %s", to)
	}
	if p.form.Get("code_verifier") == "" || p.form.Get("grant_type") != "authorization_code" {
		t.Errorf("traded %v", p.form)
	}
	var mine []mySignIn
	callAs(t, a, admin, "GET", "/api/sign-in/mine", "", &mine)
	if len(mine) != 1 || !mine[0].Connected || mine[0].Account != "ada@example.com" {
		t.Errorf("mine = %+v", mine)
	}

	// Two-step sign-in still asks for its code.
	to, w := trip(t, a)
	after, _ := url.ParseQuery(to.Fragment)
	if to.Path != "/login" || to.Query().Get("redirect") != "/o/person" || after.Get("mfa") != "code" || after.Get("ticket") == "" ||
		cookieNamed(w, auth.CookieName) != nil {
		t.Errorf("with two-step: %s", to)
	}
	store.ResetMFA(context.Background(), a.DB, adaID)
	if _, err := a.DB.Write.Exec(`UPDATE users SET is_admin = $1`, false); err != nil {
		t.Fatal(err)
	}
	// The permanent id is what counts, whatever their email becomes.
	p.claims["email"] = "new@example.org"
	if to, w := trip(t, a); to.String() != "/o/person" || cookieNamed(w, auth.CookieName) == nil {
		t.Errorf("signed in: %s", to)
	}

	// Answers that must not let anyone in.
	good := p.claims
	for name, wrong := range map[string]map[string]any{
		"another organization": {"hd": "evil.example"}, "no organization": {"hd": nil}, "another app": {"aud": "other"},
		"two apps": {"aud": []string{"app", "other"}}, "another issuer": {"iss": "https://evil.example"},
		"an old answer": {"exp": time.Now().Add(-time.Hour).Unix()}, "another's nonce": {"nonce": "x"},
		"a future answer": {"iat": time.Now().Add(time.Hour).Unix()}, "someone unknown": {"sub": "43"},
	} {
		p.claims = maps.Clone(good)
		maps.Copy(p.claims, wrong)
		if to, w := trip(t, a); to.Path != "/login" || to.Query().Get("signInError") == "" || cookieNamed(w, auth.CookieName) != nil {
			t.Errorf("%s: %s", name, to)
		}
	}
	p.claims = good
	for name, header := range map[string]map[string]any{"unsigned": {"alg": "none"}, "a shared secret": {"alg": "HS256"}, "an unknown key": {"kid": "k9"}} {
		p.header = header
		if to, _ := trip(t, a); to.Query().Get("signInError") != "provider" {
			t.Errorf("%s: %s", name, to)
		}
	}
	p.header = nil

	// Someone turned off stays out.
	if _, err := a.DB.Write.Exec(`UPDATE users SET is_active = $1`, false); err != nil {
		t.Fatal(err)
	}
	if to, _ := trip(t, a); to.Query().Get("signInError") != "inactive" {
		t.Errorf("turned off: %s", to)
	}
	if _, err := a.DB.Write.Exec(`UPDATE users SET is_active = $1`, true); err != nil {
		t.Fatal(err)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/sign-in/one/connect", "", nil); w.Code != http.StatusNoContent && w.Code != http.StatusOK {
		t.Errorf("disconnect = %d", w.Code)
	}
	if to, _ := trip(t, a); to.Query().Get("signInError") != "notConnected" {
		t.Errorf("disconnected: %s", to)
	}
	// Off, the plugin's address answers nobody.
	if _, err := a.DB.Write.Exec(`UPDATE plugins SET is_enabled = $1 WHERE plugin_id = 'one'`, false); err != nil {
		t.Fatal(err)
	}
	if w := callAs(t, a, nil, "GET", "/api/sign-in/one/start", "", nil); !strings.Contains(w.Header().Get("Location"), "signInError=off") {
		t.Errorf("off: %s", w.Header())
	}
	callAs(t, a, nil, "GET", "/api/sign-in", "", &choices)
	if len(choices) != 0 {
		t.Errorf("off, but offered %+v", choices)
	}
}

func TestSigningInCanMakeAnAccount(t *testing.T) {
	const tenant = "11111111-2222-3333-4444-555555555555"
	a, p, admin := signInApp(t, plugins.ClaimEntra, tenant)
	path := "/api/admin/plugins/one/sign-in"
	p.claims = map[string]any{"sub": "pairwise", "tid": tenant, "oid": "AB-1", "preferred_username": "Bo@example.org", "name": "Bo Diaz"}
	if to, _ := trip(t, a); to.Query().Get("signInError") != "notConnected" {
		t.Errorf("before it is on: %s", to)
	}

	helpdesk := makeProfile(t, a, "Helpdesk", us)
	for body, want := range map[string]int{
		`{"createUsers":true}`: 400, `{"createUsers":true,"profileId":"` + helpdesk.ID + `"}`: 400, `{}`: 400} {
		if w := callAs(t, a, admin, "PUT", path, body, nil); w.Code != want {
			t.Errorf("%s = %d %s", body, w.Code, w.Body)
		}
	}
	on := `{"createUsers":true,"profileId":"` + profileID + `"}`
	if w := callAs(t, a, holding(pl), "PUT", path, on, nil); w.Code != http.StatusForbidden {
		t.Errorf("without Users and access = %d", w.Code)
	}
	var view signInSettingsView
	if w := callAs(t, a, holding(pl, us), "PUT", path, on, &view); w.Code != http.StatusOK || !view.CreateUsers || !view.Ready ||
		!strings.HasSuffix(view.ReturnURL, "/api/sign-in/one/return") {
		t.Fatalf("turning it on = %d %s", w.Code, w.Body)
	}
	if to, w := trip(t, a); to.String() != "/o/person" || cookieNamed(w, auth.CookieName) == nil {
		t.Fatalf("a new account: %s", to)
	}
	made, err := store.UserByEmail(t.Context(), a.DB, "bo@example.org")
	if err != nil || made == nil || made.Name != "Bo Diaz" || made.IsAdmin || *made.ProfileID != strings.ToUpper(profileID) && *made.ProfileID != profileID {
		t.Fatalf("made %+v, %v", made, err)
	}
	if bcrypt.CompareHashAndPassword([]byte(made.PasswordHash), []byte("")) == nil {
		t.Error("the new account has an empty password")
	}
	if !strings.Contains(auditActions(t, a), "user.created") {
		t.Errorf("audit = %s", auditActions(t, a))
	}
	// Signing in again is the same account, not another.
	if to, _ := trip(t, a); to.String() != "/o/person" {
		t.Errorf("again: %s", to)
	}

	// An email that is someone's already is never taken over.
	p.claims["oid"], p.claims["preferred_username"] = "AB-2", "ada@example.com"
	if to, _ := trip(t, a); to.Query().Get("signInError") != "emailTaken" {
		t.Errorf("a taken email: %s", to)
	}
	p.claims["preferred_username"] = "not an address"
	if to, _ := trip(t, a); to.Query().Get("signInError") != "noEmail" {
		t.Errorf("no email: %s", to)
	}
	// Nor does it make administrators, should the profile become one.
	p.claims["preferred_username"] = "cy@example.org"
	if _, err := a.DB.Write.Exec(`UPDATE profiles SET permissions = '{"objects":{},"fields":{},"adminTypes":["users"]}' WHERE id = $1`, a.DB.ID(profileID)); err != nil {
		t.Fatal(err)
	}
	if to, _ := trip(t, a); to.Query().Get("signInError") != "notConnected" {
		t.Errorf("a profile that opens Setup: %s", to)
	}
	// Removing the plugin forgets the choice.
	if _, _, err := a.pluginInstaller().Remove(t.Context(), "one", false); err != nil {
		t.Fatal(err)
	}
	if s, err := store.SignInSettingsFor(t.Context(), a.DB, "one"); err != nil || s.CreateUsers {
		t.Errorf("kept %+v, %v", s, err)
	}
}

func TestSignInOnlyGoesToTheAppsOwnPages(t *testing.T) {
	for path, want := range map[string]string{"/o/person?x=1": "/o/person?x=1", "//evil.example": "/", "https://evil.example": "/",
		"/\\evil.example": "/", "": "/", "o": "/", "/a\n": "/", "/" + strings.Repeat("a", 600): "/"} {
		if got := localPath(path); got != want {
			t.Errorf("%q = %q", path, got)
		}
	}
}

func TestNobodySignsInWithAProviderOnTheDesktop(t *testing.T) {
	a, _, _ := signInApp(t, plugins.ClaimGoogle, "example.org")
	a.Config.Desktop = true
	var choices []signInChoice
	callAs(t, a, nil, "GET", "/api/sign-in", "", &choices)
	if w := callAs(t, a, nil, "GET", "/api/sign-in/one/start", "", nil); len(choices) != 0 || !strings.Contains(w.Header().Get("Location"), "signInError=off") {
		t.Errorf("offered %v, %s", choices, w.Header())
	}
}

func TestReplacingAWebhooksAddress(t *testing.T) {
	a, _, admin := signInApp(t, plugins.ClaimGoogle, "example.org")
	path := "/api/admin/plugins/shop/connections/pay/replace-address"
	if w := callAs(t, a, admin, "POST", path, "", nil); w.Code != http.StatusConflict {
		t.Errorf("before keys are saved = %d", w.Code)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/plugins/one/connections/idp/replace-address", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("a connection without one = %d", w.Code)
	}
	keys := a.Plugins.Connections()
	saved := shopKeys(t, a)
	var got struct{ WebhookURL string }
	if w := callAs(t, a, admin, "POST", path, "", &got); w.Code != http.StatusOK || !strings.Contains(got.WebhookURL, "/api/hooks/shop/pay/") ||
		strings.Contains(got.WebhookURL, saved.WebhookToken()) {
		t.Fatalf("replaced = %d %s", w.Code, w.Body)
	}
	if found, err := keys.ByWebhook(t.Context(), "shop", "pay", saved.WebhookToken()); err != nil || found != nil {
		t.Errorf("the old address still works: %v", err)
	}
	if !strings.Contains(auditActions(t, a), "connection.addressReplaced") {
		t.Errorf("audit = %s", auditActions(t, a))
	}
}
