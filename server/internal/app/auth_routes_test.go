package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/config"
)

func send(handler http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func auditActions(t *testing.T, a *App) string {
	rows, err := a.DB.Read.Query(`SELECT action FROM audit_log ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var actions []string
	for rows.Next() {
		var action string
		rows.Scan(&action)
		actions = append(actions, action)
	}
	return strings.Join(actions, " ")
}

func TestSigningInAndOut(t *testing.T) {
	a := testApp(t, config.Config{SessionTTLDays: 14, Production: true})
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse-9"), bcrypt.MinCost)
	seedAda(t, a, string(hash))
	handler := outer(t, a)

	wrong := send(handler, "POST", "/api/auth/login", `{"email":"ada@example.com","password":"nope"}`)
	if wrong.Code != 401 || wrong.Body.String() != `{"error":true,"reason":"Invalid email or password","errors":[]}` {
		t.Fatal(wrong.Code, wrong.Body.String())
	}

	login := send(handler, "POST", "/api/auth/login", `{"email":"ADA@example.com","password":"correct-horse-9"}`)
	want := `{"id":"` + adaID + `","email":"ada@example.com","name":"Ada","isAdmin":false,"isActive":true,"profileID":"` + profileID + `","profileName":"Standard User","mfaEnabled":false,"mfaRequired":false,"pronouns":"","namePronunciation":""}`
	if login.Code != 200 || login.Body.String() != want {
		t.Fatal(login.Code, login.Body.String())
	}
	cookie := login.Result().Cookies()[0]
	if cookie.Name != "mf_session" || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Errorf("cookie %+v", cookie)
	}

	me := send(handler, "GET", "/api/auth/me", "", cookie)
	if me.Code != 200 || !strings.HasPrefix(me.Body.String(), `{"user":{"id":"`+adaID) ||
		!strings.Contains(me.Body.String(), `"permissions":{"objects":{"person":{"create":false,"read":true`) {
		t.Error(me.Code, me.Body.String())
	}

	logout := send(handler, "POST", "/api/auth/logout", "", cookie)
	if logout.Code != 204 || !strings.Contains(logout.Header().Get("Set-Cookie"), "Expires=Thu, 01 Jan 1970 00:00:00 GMT") {
		t.Error(logout.Code, logout.Header())
	}
	if after := send(handler, "GET", "/api/auth/me", "", cookie); after.Code != 401 {
		t.Error("the session outlived sign-out")
	}
	if got := auditActions(t, a); got != "auth.signInFailed auth.signIn auth.signOut" {
		t.Error(got)
	}
}

func TestADeactivatedUserCannotSignIn(t *testing.T) {
	a := testApp(t, config.Config{SessionTTLDays: 14})
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse-9"), bcrypt.MinCost)
	seedAda(t, a, string(hash))
	a.DB.Write.Exec(`UPDATE users SET is_active = $1`, false)
	if got := send(outer(t, a), "POST", "/api/auth/login", `{"email":"ada@example.com","password":"correct-horse-9"}`); got.Code != 401 {
		t.Error(got.Code)
	}
}
