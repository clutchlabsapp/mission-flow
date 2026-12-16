package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/mfa"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

const adaPassword = "correct-horse-9"

func decode[T any](t *testing.T, body string) T {
	t.Helper()
	var into T
	if err := json.Unmarshal([]byte(body), &into); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	return into
}

// codeAt is the app's code for a secret as setup shows it.
func codeAt(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	code, err := totp.GenerateCode(strings.ReplaceAll(secret, " ", ""), at)
	if err != nil {
		t.Fatal(err)
	}
	return code
}

func sessionCookie(t *testing.T, w interface{ Result() *http.Response }) *http.Cookie {
	t.Helper()
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == auth.CookieName && cookie.Value != "" {
			return cookie
		}
	}
	return nil
}

func sessionCount(t *testing.T, a *App) int {
	var n int
	if err := a.DB.Read.QueryRow(`SELECT COUNT(*) FROM user_sessions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func mfaApp(t *testing.T) (*App, http.Handler) {
	a := testApp(t, config.Config{SessionTTLDays: 14})
	hash, _ := bcrypt.GenerateFromPassword([]byte(adaPassword), bcrypt.MinCost)
	seedAda(t, a, string(hash))
	return a, a.Handler()
}

func signIn(t *testing.T, handler http.Handler) (*http.Cookie, map[string]string) {
	t.Helper()
	w := send(handler, "POST", "/api/auth/login", `{"email":"ada@example.com","password":"`+adaPassword+`"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("login = %d %s", w.Code, w.Body)
	}
	body := decode[mfaChallengeResponse](t, w.Body.String())
	return sessionCookie(t, w), map[string]string{"mfa": body.MFA, "ticket": body.Ticket}
}

func TestSettingUpAndSigningInWithTwoStepSignIn(t *testing.T) {
	a, handler := mfaApp(t)
	cookie, _ := signIn(t, handler)
	other, _ := signIn(t, handler)

	if w := send(handler, "POST", "/api/auth/mfa/setup", `{"password":"wrong"}`, cookie); w.Code != http.StatusForbidden {
		t.Errorf("setup without the password = %d %s", w.Code, w.Body)
	}
	if w := send(handler, "POST", "/api/auth/mfa/setup", `{"password":"`+adaPassword+`"}`); w.Code != http.StatusUnauthorized {
		t.Errorf("setup signed out = %d", w.Code)
	}
	w := send(handler, "POST", "/api/auth/mfa/setup", `{"password":"`+adaPassword+`"}`, cookie)
	if w.Code != http.StatusOK {
		t.Fatalf("setup = %d %s", w.Code, w.Body)
	}
	setup := decode[map[string]string](t, w.Body.String())
	// Both the QR code and the secret as text are shown, and nothing else.
	if !strings.HasPrefix(setup["qr"], "data:image/png;base64,") || len(strings.ReplaceAll(setup["secret"], " ", "")) != 32 ||
		setup["issuer"] != "Mission Flow" || setup["account"] != "ada@example.com" || setup["Sealed"] != "" {
		t.Fatalf("setup = %v", setup)
	}
	var stored string
	a.DB.Read.QueryRow(`SELECT mfa_pending FROM users`).Scan(&stored)
	if stored == "" || strings.Contains(stored, strings.ReplaceAll(setup["secret"], " ", "")) {
		t.Errorf("pending secret stored as %q", stored)
	}

	// Not on until a code confirms it.
	if _, body := signIn(t, handler); body["mfa"] != "" {
		t.Fatalf("on before it was confirmed: %v", body)
	}
	if w := send(handler, "POST", "/api/auth/mfa/confirm", `{"code":"000000"}`, cookie); w.Code != http.StatusBadRequest {
		t.Errorf("wrong code = %d %s", w.Code, w.Body)
	}
	now := time.Now()
	first := codeAt(t, setup["secret"], now)
	w = send(handler, "POST", "/api/auth/mfa/confirm", `{"code":"`+first+`"}`, cookie)
	if w.Code != http.StatusOK {
		t.Fatalf("confirm = %d %s", w.Code, w.Body)
	}
	codes := decode[confirmResponse](t, w.Body.String()).RecoveryCodes
	if len(codes) != mfa.RecoveryCodeCount {
		t.Fatalf("recovery codes = %v", codes)
	}
	// This session stays; the others are signed out.
	if w := send(handler, "GET", "/api/auth/me", "", cookie); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `"mfa":{"available":true,"enabled":true,"required":false,"recoveryCodesLeft":10}`) {
		t.Errorf("me = %d %s", w.Code, w.Body)
	}
	if w := send(handler, "GET", "/api/auth/me", "", other); w.Code != http.StatusUnauthorized {
		t.Errorf("other session = %d", w.Code)
	}

	// The password alone now gets a ticket, not a session.
	w = send(handler, "POST", "/api/auth/login", `{"email":"ada@example.com","password":"`+adaPassword+`"}`)
	body := decode[mfaChallengeResponse](t, w.Body.String())
	challenge := map[string]string{"mfa": body.MFA, "ticket": body.Ticket}
	if w.Code != http.StatusOK || challenge["mfa"] != "code" || challenge["ticket"] == "" || sessionCookie(t, w) != nil {
		t.Fatalf("login = %d %s", w.Code, w.Body)
	}
	before := sessionCount(t, a)
	verify := func(ticket, code string) *http.Response {
		return send(handler, "POST", "/api/auth/mfa/verify", `{"ticket":"`+ticket+`","code":"`+code+`"}`).Result()
	}
	// The code that confirmed setup is spent.
	if r := verify(challenge["ticket"], first); r.StatusCode != http.StatusUnauthorized {
		t.Errorf("a code used twice = %d", r.StatusCode)
	}
	if r := verify(challenge["ticket"]+"x", codeAt(t, setup["secret"], now.Add(30*time.Second))); r.StatusCode != http.StatusUnauthorized {
		t.Errorf("a changed ticket = %d", r.StatusCode)
	}
	if r := verify(challenge["ticket"], codeAt(t, setup["secret"], now.Add(30*time.Second))); r.StatusCode != http.StatusOK || len(r.Cookies()) != 1 {
		t.Fatalf("the next code = %d", r.StatusCode)
	}
	if sessionCount(t, a) != before+1 {
		t.Error("no session was started")
	}
	// Recovery codes work once each, typed any way.
	if r := verify(challenge["ticket"], strings.ToUpper(codes[0])); r.StatusCode != http.StatusOK {
		t.Errorf("recovery code = %d", r.StatusCode)
	}
	if r := verify(challenge["ticket"], codes[0]); r.StatusCode != http.StatusUnauthorized {
		t.Errorf("recovery code used twice = %d", r.StatusCode)
	}
	if !strings.Contains(auditActions(t, a), "auth.mfaEnabled") || !strings.Contains(auditActions(t, a), "auth.recoveryCodeUsed auth.signIn") {
		t.Errorf("audit = %s", auditActions(t, a))
	}

	// New recovery codes replace the old.
	w = send(handler, "POST", "/api/auth/mfa/recovery-codes", `{"password":"`+adaPassword+`"}`, cookie)
	renewed := decode[confirmResponse](t, w.Body.String()).RecoveryCodes
	if w.Code != http.StatusOK || len(renewed) != mfa.RecoveryCodeCount {
		t.Fatalf("renew = %d %s", w.Code, w.Body)
	}
	if r := verify(challenge["ticket"], codes[1]); r.StatusCode != http.StatusUnauthorized {
		t.Errorf("an old recovery code = %d", r.StatusCode)
	}

	// A new password spends every ticket given for the old one.
	admin := &auth.Context{UserID: "00000000-0000-0000-0000-000000000001", IsAdmin: true}
	callAs(t, a, admin, "PATCH", "/api/admin/users/"+adaID, `{"password":"a new long password"}`, nil)
	if r := verify(challenge["ticket"], renewed[0]); r.StatusCode != http.StatusUnauthorized {
		t.Errorf("a ticket from before the password changed = %d", r.StatusCode)
	}
}

func TestTwoStepSignInCanBeTurnedOff(t *testing.T) {
	a, handler := mfaApp(t)
	cookie, _ := signIn(t, handler)
	setup := decode[map[string]string](t, send(handler, "POST", "/api/auth/mfa/setup", `{"password":"`+adaPassword+`"}`, cookie).Body.String())
	send(handler, "POST", "/api/auth/mfa/confirm", `{"code":"`+codeAt(t, setup["secret"], time.Now())+`"}`, cookie)

	if w := send(handler, "POST", "/api/auth/mfa/disable", `{"password":"wrong"}`, cookie); w.Code != http.StatusForbidden {
		t.Errorf("without the password = %d", w.Code)
	}
	if w := send(handler, "POST", "/api/auth/mfa/disable", `{"password":"`+adaPassword+`"}`, cookie); w.Code != http.StatusNoContent {
		t.Fatalf("disable = %d %s", w.Code, w.Body)
	}
	if _, body := signIn(t, handler); body["mfa"] != "" {
		t.Errorf("still asked for a code: %v", body)
	}
	var secret *string
	a.DB.Read.QueryRow(`SELECT mfa_secret FROM users`).Scan(&secret)
	if secret != nil {
		t.Error("the secret was kept")
	}
}

func TestAProfileCanRequireTwoStepSignIn(t *testing.T) {
	a, handler := mfaApp(t)
	admin := &auth.Context{UserID: "00000000-0000-0000-0000-000000000001", IsAdmin: true}
	cookie, _ := signIn(t, handler)
	profile := `{"name":"Standard User","permissions":{"objects":{},"fields":{}},"requireMfa":true}`

	// Not without the key: everyone on it would be locked out.
	a.Cipher = &cipher.Cipher{}
	if w := callAs(t, a, admin, "PUT", "/api/admin/profiles/"+profileID, profile, nil); w.Code != http.StatusBadRequest {
		t.Errorf("without the key = %d %s", w.Code, w.Body)
	}
	a.Cipher = testCipher
	if w := callAs(t, a, admin, "PUT", "/api/admin/profiles/"+profileID, profile, nil); w.Code != http.StatusOK {
		t.Fatalf("require = %d %s", w.Code, w.Body)
	}
	// Ada had no two-step sign-in, so she is signed out...
	if w := send(handler, "GET", "/api/auth/me", "", cookie); w.Code != http.StatusUnauthorized {
		t.Errorf("still signed in = %d", w.Code)
	}
	// ...and signing in sets it up.
	_, challenge := signIn(t, handler)
	if challenge["mfa"] != "enroll" {
		t.Fatalf("login = %v", challenge)
	}
	if w := send(handler, "POST", "/api/auth/mfa/confirm", `{"ticket":"`+challenge["ticket"]+`","code":"123456"}`); w.Code != http.StatusConflict {
		t.Errorf("confirm before setup = %d %s", w.Code, w.Body)
	}
	w := send(handler, "POST", "/api/auth/mfa/setup", `{"ticket":"`+challenge["ticket"]+`"}`)
	setup := decode[map[string]string](t, w.Body.String())
	if w.Code != http.StatusOK || setup["qr"] == "" || setup["secret"] == "" {
		t.Fatalf("setup = %d %s", w.Code, w.Body)
	}
	w = send(handler, "POST", "/api/auth/mfa/confirm", `{"ticket":"`+challenge["ticket"]+`","code":"`+codeAt(t, setup["secret"], time.Now())+`"}`)
	confirmed := decode[confirmResponse](t, w.Body.String())
	cookie = sessionCookie(t, w)
	if w.Code != http.StatusOK || cookie == nil || confirmed.User == nil || !confirmed.User.MFAEnabled || len(confirmed.RecoveryCodes) != 10 {
		t.Fatalf("confirm = %d %s", w.Code, w.Body)
	}
	// The ticket is spent: it cannot set up a second secret.
	if w := send(handler, "POST", "/api/auth/mfa/setup", `{"ticket":"`+challenge["ticket"]+`"}`); w.Code != http.StatusUnauthorized {
		t.Errorf("ticket used again = %d", w.Code)
	}
	if w := send(handler, "POST", "/api/auth/mfa/disable", `{"password":"`+adaPassword+`"}`, cookie); w.Code != http.StatusForbidden {
		t.Errorf("turned off while required = %d", w.Code)
	}

	// An administrator resets it for a lost phone: signed out, and set up
	// again at the next sign-in.
	var reset store.PublicUser
	if w := callAs(t, a, admin, "POST", "/api/admin/users/"+adaID+"/reset-mfa", "", &reset); w.Code != http.StatusOK || reset.MFAEnabled {
		t.Fatalf("reset = %d %s", w.Code, w.Body)
	}
	if w := send(handler, "GET", "/api/auth/me", "", cookie); w.Code != http.StatusUnauthorized {
		t.Errorf("signed in after a reset = %d", w.Code)
	}
	if _, challenge := signIn(t, handler); challenge["mfa"] != "enroll" {
		t.Errorf("after reset = %v", challenge)
	}
	if w := callAs(t, a, standardUser, "POST", "/api/admin/users/"+adaID+"/reset-mfa", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("reset by a non-admin = %d", w.Code)
	}
}

func TestTwoStepSignInFailsClosedWithoutTheKey(t *testing.T) {
	a, handler := mfaApp(t)
	cookie, _ := signIn(t, handler)
	setup := decode[map[string]string](t, send(handler, "POST", "/api/auth/mfa/setup", `{"password":"`+adaPassword+`"}`, cookie).Body.String())
	send(handler, "POST", "/api/auth/mfa/confirm", `{"code":"`+codeAt(t, setup["secret"], time.Now())+`"}`, cookie)

	a.Cipher = &cipher.Cipher{}
	w := send(handler, "POST", "/api/auth/login", `{"email":"ada@example.com","password":"`+adaPassword+`"}`)
	if w.Code != http.StatusServiceUnavailable || sessionCookie(t, w) != nil {
		t.Errorf("login without the key = %d %s", w.Code, w.Body)
	}
	if w := send(handler, "POST", "/api/auth/mfa/setup", `{"password":"`+adaPassword+`"}`, cookie); w.Code != http.StatusConflict {
		t.Errorf("setup without the key = %d", w.Code)
	}
}

func TestCodesAreRateLimited(t *testing.T) {
	_, handler := mfaApp(t)
	cookie, _ := signIn(t, handler)
	setup := decode[map[string]string](t, send(handler, "POST", "/api/auth/mfa/setup", `{"password":"`+adaPassword+`"}`, cookie).Body.String())
	send(handler, "POST", "/api/auth/mfa/confirm", `{"code":"`+codeAt(t, setup["secret"], time.Now())+`"}`, cookie)
	_, challenge := signIn(t, handler)
	var last int
	for range MFALimit + 1 {
		last = send(handler, "POST", "/api/auth/mfa/verify", `{"ticket":"`+challenge["ticket"]+`","code":"000000"}`).Code
	}
	if last != http.StatusTooManyRequests {
		t.Errorf("after %d wrong codes = %d", MFALimit+1, last)
	}
}

func TestAnAPITokenCannotSetUpTwoStepSignIn(t *testing.T) {
	a, _ := mfaApp(t)
	tokenID := "t1"
	caller := &auth.Context{UserID: adaID, TokenID: &tokenID}
	if w := callAs(t, a, caller, "POST", "/api/auth/mfa/setup", `{"password":"`+adaPassword+`"}`, nil); w.Code != http.StatusForbidden {
		t.Errorf("by token = %d %s", w.Code, w.Body)
	}
}

// Administrators are the built-in Admin profile's people, and it requires
// two-step sign-in from the start. A server without the key cannot set it
// up, so there they sign in with the password alone rather than not at all.
func TestAdministratorsSetUpTwoStepSignIn(t *testing.T) {
	a, handler := mfaApp(t)
	admin := &auth.Context{UserID: "00000000-0000-0000-0000-000000000001", IsAdmin: true}
	if w := callAs(t, a, admin, "PATCH", "/api/admin/users/"+adaID, `{"isAdmin":true}`, nil); w.Code != http.StatusOK {
		t.Fatalf("promote = %d %s", w.Code, w.Body)
	}
	if _, challenge := signIn(t, handler); challenge["mfa"] != "enroll" {
		t.Errorf("an administrator's sign-in = %v", challenge)
	}
	a.Cipher = &cipher.Cipher{}
	cookie, challenge := signIn(t, handler)
	if challenge["mfa"] != "" || cookie == nil {
		t.Errorf("without the key = %v", challenge)
	}
	w := send(handler, "GET", "/api/auth/me", "", cookie)
	if !strings.Contains(w.Body.String(), `"mfa":{"available":false,"enabled":false,"required":true`) {
		t.Errorf("me = %s", w.Body)
	}
}

// People change their own name on My account, and nothing else about
// themselves: not their email, which is how they sign in, nor their profile.
func TestPeopleCanChangeTheirOwnName(t *testing.T) {
	a, handler := mfaApp(t)
	cookie, _ := signIn(t, handler)
	for body, want := range map[string]int{
		`{"name":"A"}`:         http.StatusBadRequest,
		`{"name":"A 1 2 3 !"}`: http.StatusBadRequest,
		`{"name":"  "}`:        http.StatusBadRequest,
		`{"name":"` + strings.Repeat("a", 101) + `"}`:              http.StatusBadRequest,
		`{"pronouns":"xe/xem"}`:                                    http.StatusBadRequest,
		`{"namePronunciation":"` + strings.Repeat("a", 201) + `"}`: http.StatusBadRequest,
	} {
		if w := send(handler, "PATCH", "/api/auth/me", body, cookie); w.Code != want {
			t.Errorf("%.40s = %d %s", body, w.Code, w.Body)
		}
	}
	w := send(handler, "PATCH", "/api/auth/me", `{"name":"  Jo   Ng ","email":"mallory@example.com","profileId":null,"isAdmin":true}`, cookie)
	changed := decode[store.PublicUser](t, w.Body.String())
	if w.Code != http.StatusOK || changed.Name != "Jo Ng" {
		t.Fatalf("rename = %d %s", w.Code, w.Body)
	}
	user, _ := store.UserByID(t.Context(), a.DB, adaID)
	if user.Name != "Jo Ng" || user.Email != "ada@example.com" || user.IsAdmin || user.ProfileID == nil || *user.ProfileID != profileID {
		t.Errorf("stored = %+v", user)
	}
	if w := send(handler, "PATCH", "/api/auth/me", `{"name":"Él"}`, cookie); w.Code != http.StatusOK {
		t.Errorf("two letters, any alphabet = %d", w.Code)
	}
	// Pronouns are one of the Person pronouns choices, or blank.
	w = send(handler, "PATCH", "/api/auth/me", `{"pronouns":"she/they","namePronunciation":"  JOH  ung "}`, cookie)
	if changed := decode[store.PublicUser](t, w.Body.String()); w.Code != http.StatusOK ||
		changed.Pronouns != "she/they" || changed.NamePronunciation != "JOH ung" || changed.Name != "Él" {
		t.Fatalf("pronouns = %d %s", w.Code, w.Body)
	}
	if w := send(handler, "PATCH", "/api/auth/me", `{"pronouns":""}`, cookie); w.Code != http.StatusOK ||
		decode[store.PublicUser](t, w.Body.String()).Pronouns != "" {
		t.Errorf("clear pronouns = %d %s", w.Code, w.Body)
	}
	if w := send(handler, "GET", "/api/auth/pronouns", "", cookie); w.Code != http.StatusOK ||
		w.Body.String() != `{"choices":["they/them","she/her","he/him","she/they","he/they"]}` {
		t.Errorf("choices = %d %s", w.Code, w.Body)
	}
	if w := send(handler, "PATCH", "/api/auth/me", `{"name":"Jo"}`); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out = %d", w.Code)
	}
}
