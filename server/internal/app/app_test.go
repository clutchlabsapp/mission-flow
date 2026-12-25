package app

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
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
	if !(&App{Config: config.Config{Production: true}}).BrowserIsOnHTTPS(httptest.NewRequest("GET", "/", nil)) {
		t.Error("production defaults to Secure")
	}
}

// Nobody signs in over plain HTTP once a proxy says that's how they came:
// pages are sent on to HTTPS, and anything carrying something is refused.
func TestPlainHTTPIsTurnedAway(t *testing.T) {
	yes, no := true, false
	served := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	proxied := config.Config{Production: true, TrustedProxies: 1}
	for name, tc := range map[string]struct {
		cfg              config.Config
		method, url      string
		headers          map[string]string
		status           int
		location, reason string
	}{
		"a page":                {proxied, "GET", "http://crm.example.org/login?next=%2Fo%2Fperson", map[string]string{"X-Forwarded-Proto": "http"}, 307, "https://crm.example.org/login?next=%2Fo%2Fperson", ""},
		"a page's headers":      {proxied, "HEAD", "http://crm.example.org/", map[string]string{"X-Forwarded-Proto": "HTTP"}, 307, "https://crm.example.org/", ""},
		"plain HTTP's port":     {proxied, "GET", "http://crm.example.org:8080/", map[string]string{"X-Forwarded-Proto": "http"}, 307, "https://crm.example.org/", ""},
		"an IPv6 address":       {proxied, "GET", "http://[2001:db8::1]:8080/", map[string]string{"X-Forwarded-Proto": "http"}, 307, "https://[2001:db8::1]/", ""},
		"the host it forwarded": {proxied, "GET", "http://mission-flow:8080/", map[string]string{"X-Forwarded-Proto": "http", "X-Forwarded-Host": "crm.example.org"}, 307, "https://crm.example.org/", ""},
		"a path like a host":    {proxied, "GET", "http://crm.example.org//evil.example/", map[string]string{"X-Forwarded-Proto": "http"}, 307, "https://crm.example.org//evil.example/", ""},
		"a password":            {proxied, "POST", "http://crm.example.org/api/auth/login", map[string]string{"X-Forwarded-Proto": "http"}, 403, "", "Use HTTPS"},
		"on HTTPS":              {proxied, "POST", "http://crm.example.org/api/auth/login", map[string]string{"X-Forwarded-Proto": "https"}, 204, "", ""},
		"HTTPS, then HTTP":      {proxied, "GET", "http://crm.example.org/", map[string]string{"X-Forwarded-Proto": "https, http"}, 204, "", ""},
		"a health check":        {proxied, "GET", "http://127.0.0.1:8080/health", nil, 204, "", ""},
		"no proxy to believe":   {config.Config{Production: true}, "GET", "http://crm.example.org/", map[string]string{"X-Forwarded-Proto": "http"}, 204, "", ""},
		"told it's HTTPS":       {config.Config{TrustedProxies: 1, SessionCookieSecure: &yes}, "GET", "http://crm.example.org/", map[string]string{"X-Forwarded-Proto": "http"}, 204, "", ""},
		"told HTTP is fine":     {config.Config{TrustedProxies: 1, SessionCookieSecure: &no}, "GET", "http://crm.example.org/", map[string]string{"X-Forwarded-Proto": "http"}, 204, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.url, nil)
			for header, value := range tc.headers {
				r.Header.Set(header, value)
			}
			w := httptest.NewRecorder()
			(&App{Config: tc.cfg, API: &api.Server{}}).RequireHTTPS(served).ServeHTTP(w, r)
			if w.Code != tc.status || w.Header().Get("Location") != tc.location || !strings.Contains(w.Body.String(), tc.reason) {
				t.Errorf("%d to %q: %s", w.Code, w.Header().Get("Location"), w.Body)
			}
		})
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
