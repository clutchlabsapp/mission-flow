package connections

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

func TestKeysGoOnRequestsOnlyToTheConnectionsHosts(t *testing.T) {
	ctx := context.Background()
	var issued atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ := r.BasicAuth()
		if r.URL.Path != "/token" || user != "id" || pass != "shh" || r.FormValue("grant_type") != "client_credentials" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		issued.Add(1)
		w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
	}))
	defer server.Close()
	host := mustHost(t, server.URL)
	def := plugins.Connection{ID: "p", Label: "Pay", Hosts: []string{host},
		Auth:   plugins.ConnectionAuth{Kind: plugins.AuthOAuth2, Username: "clientId", Password: "secret", TokenURL: server.URL + "/token"},
		Fields: []plugins.ConnectionField{{Key: "clientId"}, {Key: "secret", Secret: true}, {Key: "key", Secret: true}}}
	c := &Connection{PluginID: "pay", ConnectionID: "p", Settings: map[string]string{"clientId": "id"},
		secrets: map[string]string{"secret": "shh", "key": "k1"}}
	tokens := &Tokens{Client: server.Client()}

	for range 2 {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/orders", nil)
		req.Header.Set("Authorization", "Bearer forged")
		if err := tokens.Authorize(ctx, def, c, req); err != nil {
			t.Fatal(err)
		}
		if got := req.Header.Get("Authorization"); got != "Bearer tok" {
			t.Fatalf("authorization = %q", got)
		}
	}
	if issued.Load() != 1 {
		t.Errorf("tokens issued = %d, want 1 kept", issued.Load())
	}
	tokens.Forget(def, c)
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/orders", nil)
	tokens.Authorize(ctx, def, c, req)
	if issued.Load() != 2 {
		t.Errorf("after forgetting, tokens issued = %d", issued.Load())
	}

	elsewhere, _ := http.NewRequest(http.MethodGet, "https://evil.example.com/steal", nil)
	if err := tokens.Authorize(ctx, def, c, elsewhere); err == nil || elsewhere.Header.Get("Authorization") != "" {
		t.Errorf("keys went elsewhere: %v %q", err, elsewhere.Header.Get("Authorization"))
	}

	empty := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("{}")) }))
	defer empty.Close()
	silent := def
	silent.Auth.TokenURL = empty.URL
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/orders", nil)
	if err := (&Tokens{Client: empty.Client()}).Authorize(ctx, silent, c, req); err == nil {
		t.Error("an answer with no token in it passed for one")
	}

	c.secrets["secret"] = "wrong"
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/orders", nil)
	if err := tokens.Authorize(ctx, def, c, req); err == nil {
		t.Error("refused keys gave a token")
	}

	def.Auth = plugins.ConnectionAuth{Kind: plugins.AuthHeader, Header: "X-Api-Key", Token: "key"}
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/x", nil)
	req.Header.Set("x-api-key", "forged")
	tokens.Authorize(ctx, def, c, req)
	if req.Header.Get("X-Api-Key") != "k1" || req.Header.Get("Authorization") != "" {
		t.Errorf("header auth = %v", req.Header)
	}
}

func mustHost(t *testing.T, raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u.Hostname()
}

func TestOAuthAsksForItsScopeAtItsTenant(t *testing.T) {
	asked := []string{}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		asked = append(asked, r.URL.Path+" "+r.Form.Get("scope"))
		w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
	}))
	defer server.Close()
	def := plugins.Connection{ID: "graph", Label: "Graph", Hosts: []string{mustHost(t, server.URL)},
		Auth: plugins.ConnectionAuth{Kind: plugins.AuthOAuth2, Username: "clientId", Password: "secret",
			TokenURL: server.URL + "/{tenantId}/token", Scope: "https://graph.example.com/.default"},
		Fields: []plugins.ConnectionField{{Key: "tenantId"}, {Key: "clientId"}, {Key: "secret", Secret: true}}}
	tokens := &Tokens{Client: server.Client()}
	for _, tenant := range []string{"one", "two", "one"} {
		c, err := Candidate(def, "mail", nil, map[string]string{"tenantId": tenant, "clientId": "id", "secret": "shh"})
		if err != nil {
			t.Fatal(err)
		}
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/messages", nil)
		if err := tokens.Authorize(t.Context(), def, c, req); err != nil {
			t.Fatal(err)
		}
	}
	// Each tenant has a token of its own, which is kept.
	if got := strings.Join(asked, ", "); got != "/one/token https://graph.example.com/.default, /two/token https://graph.example.com/.default" {
		t.Errorf("asked %s", got)
	}
	if _, err := Candidate(def, "mail", nil, map[string]string{"tenantId": "../x", "clientId": "id", "secret": "shh"}); err == nil {
		t.Error("saved a tenant that changes the address")
	}
}
