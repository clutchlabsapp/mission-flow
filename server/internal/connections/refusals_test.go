package connections

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// A sign-in address that sends the keys elsewhere is not followed.
func TestASignInIsNotRedirected(t *testing.T) {
	followed := false
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/token" {
			followed = true
		}
		http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	def := plugins.Connection{ID: "p", Label: "Pay", Hosts: []string{mustHost(t, server.URL)},
		Auth: plugins.ConnectionAuth{Kind: plugins.AuthOAuth2, Username: "id", Password: "secret", TokenURL: server.URL + "/token"}}
	req, _ := http.NewRequest("GET", server.URL, nil)
	if err := (&Tokens{Client: server.Client()}).Authorize(context.Background(), def, &Connection{}, req); err == nil || followed {
		t.Errorf("signed in by redirect: %v, followed %v", err, followed)
	}
}

func TestConnectionsMissionFlowCannotUseAreRefused(t *testing.T) {
	def := plugins.Connection{ID: "pay", Hosts: []string{"example.com"}, Fields: []plugins.ConnectionField{{Key: "key", Label: "Key", Secret: true}}, Auth: plugins.ConnectionAuth{Kind: "cookie"}}
	if _, err := Candidate(def, "shop", nil, map[string]string{"key": strings.Repeat("x", 4001)}); err == nil || !strings.Contains(err.Error(), "too long") {
		t.Errorf("a long key: %v", err)
	}
	c, err := Candidate(def, "shop", nil, map[string]string{"key": "k"})
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("GET", "https://example.com", nil)
	if err := (&Tokens{}).Authorize(context.Background(), def, c, req); err == nil || !strings.Contains(err.Error(), "unknown auth") {
		t.Errorf("an unknown kind: %v", err)
	}
}

// MissionFlow's own sign-on keys go on no plugin request and answer no
// webhook, even with the right token.
func TestSingleSignOnKeysAreKeptFromPlugins(t *testing.T) {
	ctx := context.Background()
	s := Store{DB: testDB(t), Cipher: testKey("k")}
	def := plugins.Connection{ID: "idp", Label: "IdP", Hosts: []string{"example.com"},
		Auth:   plugins.ConnectionAuth{Kind: plugins.AuthBearer, Token: "secret"},
		Fields: []plugins.ConnectionField{{Key: "secret", Label: "Secret", Secret: true}}}
	c, err := Candidate(def, SystemPlugin, nil, map[string]string{"secret": "s3cret"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(ctx, c, adminID); err != nil {
		t.Fatal(err)
	}
	saved, err := s.Find(ctx, SystemPlugin, "idp")
	if err != nil || saved == nil {
		t.Fatal(saved, err)
	}
	req, _ := http.NewRequest("GET", "https://example.com", nil)
	if err := (&Tokens{}).Authorize(ctx, def, saved, req); err == nil || req.Header.Get("Authorization") != "" {
		t.Errorf("added to a request: %v %q", err, req.Header.Get("Authorization"))
	}
	if hooked, err := s.ByWebhook(ctx, SystemPlugin, "idp", saved.WebhookToken()); err != nil || hooked != nil {
		t.Errorf("answered a webhook: %v %v", hooked, err)
	}
}
