package app

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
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
	proxied := &App{Config: config.Config{TrustedProxies: 2}}
	if proxied.ClientIP(r) != "203.0.113.9" || !proxied.BrowserIsOnHTTPS(r) {
		t.Error("a trusted proxy's headers were ignored")
	}
	no := false
	overridden := &App{Config: config.Config{TrustedProxies: 1, SessionCookieSecure: &no}}
	if overridden.BrowserIsOnHTTPS(r) {
		t.Error("SESSION_COOKIE_SECURE did not win")
	}
	encrypted := httptest.NewRequest("GET", "https://crm.example.org/", nil)
	if !(&App{Config: config.Config{SessionCookieSecure: &no}}).BrowserIsOnHTTPS(encrypted) {
		t.Error("a connection that is HTTPS was not taken as one")
	}
	encrypted.RemoteAddr = r.RemoteAddr
	encrypted.Header = r.Header.Clone()
	encrypted.Header.Set("X-Forwarded-Host", "evil.example")
	if proxied.ClientIP(encrypted) != "192.0.2.7" || proxied.siteOrigin(encrypted) != "https://crm.example.org" {
		t.Error("a visitor's own headers were believed on the server's own HTTPS")
	}
	if !(&App{Config: config.Config{Production: true}}).BrowserIsOnHTTPS(httptest.NewRequest("GET", "/", nil)) {
		t.Error("production defaults to Secure")
	}
}

// A visitor can send X-Forwarded-For too, and the proxy adds to what they sent.
func TestAVisitorCannotMakeUpTheirAddress(t *testing.T) {
	for _, tc := range []struct {
		proxies int
		sent    []string
		want    string
	}{
		{1, []string{"203.0.113.9"}, "203.0.113.9"},
		{1, []string{"1.2.3.4, 203.0.113.9"}, "203.0.113.9"},
		{1, []string{"1.2.3.4", "203.0.113.9"}, "203.0.113.9"},
		{2, []string{"1.2.3.4, 203.0.113.9, 10.0.0.1"}, "203.0.113.9"},
		{2, []string{"203.0.113.9"}, "203.0.113.9"},
		{1, []string{"1.2.3.4, "}, "192.0.2.7"},
		{1, nil, "192.0.2.7"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "192.0.2.7:51000"
		for _, value := range tc.sent {
			r.Header.Add("X-Forwarded-For", value)
		}
		if got := (&App{Config: config.Config{TrustedProxies: tc.proxies}}).ClientIP(r); got != tc.want {
			t.Errorf("%d proxies, %q: %s, want %s", tc.proxies, tc.sent, got, tc.want)
		}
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
