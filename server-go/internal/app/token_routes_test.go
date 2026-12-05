package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
)

func TestTokenRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	past := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	if w := callAs(t, a, admin, "POST", "/api/admin/tokens", `{"name":"x","userId":"`+adaID+`","expiresAt":"`+past+`"}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("expired already = %d", w.Code)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/tokens", `{"name":" ","userId":"`+adaID+`"}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("no name = %d", w.Code)
	}
	var created struct {
		Token     tokenView `json:"token"`
		Plaintext string    `json:"plaintext"`
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/tokens", `{"name":"Zapier","userId":"`+adaID+`"}`, &created); w.Code != http.StatusOK {
		t.Fatalf("create = %d %s", w.Code, w.Body)
	}
	if created.Token.Prefix != created.Plaintext[:11] || *created.Token.UserName != "Ada" {
		t.Errorf("created = %+v", created)
	}
	// The plaintext works as a bearer credential.
	r := httptest.NewRequest("GET", "/api/auth/me", nil)
	r.Header.Set("Authorization", "Bearer "+created.Plaintext)
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("bearer = %d %s", w.Code, w.Body)
	}

	var paused tokenView
	callAs(t, a, admin, "PATCH", "/api/admin/tokens/"+created.Token.ID, `{"isActive":false,"name":"Zap"}`, &paused)
	if paused.IsActive || paused.Name != "Zap" {
		t.Errorf("paused = %+v", paused)
	}
	var list []tokenView
	callAs(t, a, admin, "GET", "/api/admin/tokens", "", &list)
	if len(list) != 1 {
		t.Errorf("list = %+v", list)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/tokens/"+created.Token.ID, "", nil); w.Code != http.StatusNoContent {
		t.Errorf("revoke = %d", w.Code)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/tokens/"+created.Token.ID, "", nil); w.Code != http.StatusNotFound {
		t.Errorf("revoke again = %d", w.Code)
	}
}
