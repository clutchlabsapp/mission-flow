package app

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/migrate"
)

// testCipher has a key, so tests can save encrypted fields.
var testCipher = &cipher.Cipher{Current: cipher.Derive("a test key that is long enough to use")}

func testApp(t *testing.T, cfg config.Config) *App {
	t.Helper()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(context.Background(), d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	return New(cfg, d, testCipher, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestForwardedHeadersNeedATrustedProxy(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "192.0.2.7:51000"
	r.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.1")
	r.Header.Set("X-Forwarded-Proto", "https")

	direct := &App{Config: config.Config{}}
	if direct.ClientIP(r) != "192.0.2.7" || direct.BrowserIsOnHTTPS(r) {
		t.Error("an untrusted header was believed")
	}
	proxied := &App{Config: config.Config{TrustedProxy: true}}
	if proxied.ClientIP(r) != "203.0.113.9" || !proxied.BrowserIsOnHTTPS(r) {
		t.Error("a trusted proxy's headers were ignored")
	}
	no := false
	overridden := &App{Config: config.Config{TrustedProxy: true, SessionCookieSecure: &no}}
	if overridden.BrowserIsOnHTTPS(r) {
		t.Error("SESSION_COOKIE_SECURE did not win")
	}
	if !(&App{Config: config.Config{Production: true}}).BrowserIsOnHTTPS(httptest.NewRequest("GET", "/", nil)) {
		t.Error("production defaults to Secure")
	}
}

func TestAuditNamesTheCallerAndTheirToken(t *testing.T) {
	a := testApp(t, config.Config{})
	token := "0B3C1E2A-9F7A-4C55-8E1D-2A6B4C3D5E6F"
	r := auth.With(httptest.NewRequest("GET", "/", nil), &auth.Context{UserID: "53C3EFEC-7174-4420-A824-936401FD9826", Email: "ada@example.com", TokenID: &token})
	a.Audit(r, "view.exported", AuditOptions{Target: "view", TargetID: "V1", Detail: map[string]any{"rows": 3}})
	var actor, email, target, detail, ip string
	err := a.DB.Read.QueryRow(`SELECT actor_id, actor_email, target_id, detail, ip FROM audit_log`).Scan(&actor, &email, &target, &detail, &ip)
	if err != nil {
		t.Fatal(err)
	}
	if email != "ada@example.com" || target != "V1" || ip != "192.0.2.1" ||
		(detail != `{"rows":3,"viaApiToken":"`+token+`"}` && detail != `{"rows": 3, "viaApiToken": "`+token+`"}`) {
		t.Errorf("%s %s %s %s %s", actor, email, target, detail, ip)
	}
}
