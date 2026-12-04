package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/store"
)

const (
	adaID     = "53C3EFEC-7174-4420-A824-936401FD9826"
	profileID = "AB2EE8E3-D9C2-4D00-97BF-82920E71292B"
)

// seedAda adds an active user with a profile that may read people.
func seedAda(t *testing.T, a *App, passwordHash string) {
	t.Helper()
	for _, statement := range []struct {
		query string
		args  []any
	}{
		{`INSERT INTO profiles (id, name, permissions) VALUES ($1, 'Standard User', '{"objects":{"person":{"read":true}},"fields":{}}')`, []any{profileID}},
		{`INSERT INTO users (id, email, password_hash, name, is_admin, is_active, profile_id) VALUES ($1, 'ada@example.com', $2, 'Ada', $3, $4, $5)`,
			[]any{adaID, passwordHash, false, true, profileID}},
	} {
		if _, err := a.DB.Write.Exec(statement.query, statement.args...); err != nil {
			t.Fatal(err)
		}
	}
}

// whoAmI answers with the caller's name, or "nobody".
func whoAmI(a *App) http.Handler {
	return a.Authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if caller := auth.From(r); caller != nil {
			name := caller.Name
			if caller.IsToken() {
				name += " by token"
			}
			w.Write([]byte(name))
			return
		}
		w.Write([]byte("nobody"))
	}))
}

func ask(handler http.Handler, headers ...string) string {
	r := httptest.NewRequest("GET", "/", nil)
	for i := 0; i+1 < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w.Body.String()
}

func TestASessionCookieSignsIn(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "hash")
	ctx := t.Context()
	store.CreateSession(ctx, a.DB, "live", adaID, time.Now().Add(time.Hour))
	store.CreateSession(ctx, a.DB, "stale", adaID, time.Now().Add(-time.Hour))
	handler := whoAmI(a)

	if got := ask(handler, "Cookie", "mf_session=live"); got != "Ada" {
		t.Error(got)
	}
	if got := ask(handler, "Cookie", "mf_session=stale"); got != "nobody" {
		t.Error(got)
	}
	if session, _ := store.SessionByToken(ctx, a.DB, "stale"); session != nil {
		t.Error("an expired session is removed when it is used")
	}
	if got := ask(handler, "Cookie", "mf_session=forged"); got != "nobody" {
		t.Error(got)
	}
	a.DB.Write.Exec(`UPDATE users SET is_active = $1`, false)
	if got := ask(handler, "Cookie", "mf_session=live"); got != "nobody" {
		t.Error("a deactivated user is signed out")
	}
}

func TestAnAPITokenActsAsItsUser(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "hash")
	plaintext, hash, prefix := auth.NewAPIToken()
	insert := `INSERT INTO api_tokens (id, name, token_hash, prefix, user_id, is_active, expires_at) VALUES ($1, 'Zapier', $2, $3, $4, $5, $6)`
	a.DB.Write.Exec(insert, "0B3C1E2A-9F7A-4C55-8E1D-2A6B4C3D5E6F", hash, prefix, adaID, true, nil)
	handler := whoAmI(a)

	if got := ask(handler, "Authorization", "Bearer "+plaintext); got != "Ada by token" {
		t.Error(got)
	}
	if got := ask(handler, "Authorization", "bearer "+plaintext); got != "Ada by token" {
		t.Error("the scheme is matched in any case:", got)
	}
	if got := ask(handler, "Authorization", "Bearer mf_wrong"); got != "nobody" {
		t.Error(got)
	}
	// A token that is not ours falls through to the cookie.
	store.CreateSession(t.Context(), a.DB, "live", adaID, time.Now().Add(time.Hour))
	if got := ask(handler, "Authorization", "Bearer someone-elses", "Cookie", "mf_session=live"); got != "Ada" {
		t.Error(got)
	}
	a.DB.Write.Exec(`UPDATE api_tokens SET is_active = $1`, false)
	if got := ask(handler, "Authorization", "Bearer "+plaintext); got != "nobody" {
		t.Error("a revoked token still worked")
	}
}
