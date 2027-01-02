package oidc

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
)

var testKey, _ = rsa.GenerateKey(rand.Reader, 2048)

func part(v any) string {
	raw, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(raw)
}

func sign(header, claims map[string]any) string {
	text := part(header) + "." + part(claims)
	digest := sha256.Sum256([]byte(text))
	signature, _ := rsa.SignPKCS1v15(rand.Reader, testKey, crypto.SHA256, digest[:])
	return text + "." + base64.RawURLEncoding.EncodeToString(signature)
}

// fakeIdP answers as a provider would. The code is the nonce to sign, so it
// needs no memory; it checks the PKCE verifier against the challenge sent.
type fakeIdP struct {
	server     *httptest.Server
	discovery  bool
	claims     map[string]any
	header     map[string]any
	challenges map[string]string
}

func newIdP(t *testing.T) *fakeIdP {
	p := &fakeIdP{discovery: true, challenges: map[string]string{}}
	p.server = httptest.NewTLSServer(p)
	t.Cleanup(p.server.Close)
	return p
}

func (p *fakeIdP) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	base := p.server.URL
	switch r.URL.Path {
	case "/.well-known/openid-configuration":
		if !p.discovery {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"issuer": base, "authorization_endpoint": base + "/authorize",
			"token_endpoint": base + "/token", "jwks_uri": base + "/keys"})
	case "/keys", "/other-keys":
		json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{"kty": "RSA", "kid": "k1", "use": "sig",
			"n": base64.RawURLEncoding.EncodeToString(testKey.N.Bytes()), "e": "AQAB"}}})
	case "/token", "/other-token":
		r.ParseForm()
		code := r.PostForm.Get("code")
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if r.PostForm.Get("client_secret") != "s3cret" || p.challenges[code] != base64.RawURLEncoding.EncodeToString(sum[:]) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
			return
		}
		claims := map[string]any{"iss": base, "aud": "app", "sub": "s1", "exp": time.Now().Add(time.Hour).Unix(),
			"iat": time.Now().Unix(), "nonce": code}
		maps.Copy(claims, p.claims)
		header := map[string]any{"alg": "RS256", "kid": "k1"}
		maps.Copy(header, p.header)
		json.NewEncoder(w).Encode(map[string]string{"id_token": sign(header, claims)})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// trip goes to the provider and back: the code is the attempt's nonce.
func (p *fakeIdP) trip(t *testing.T, c *Client, config Config) (Claims, error) {
	t.Helper()
	ctx := context.Background()
	attempt := NewAttempt()
	address, err := c.AuthURL(ctx, config, attempt, "https://mf.example/back", url.Values{"prompt": {"login"}})
	if err != nil {
		return nil, err
	}
	u, _ := url.Parse(address)
	q := u.Query()
	if q.Get("state") != attempt.State || q.Get("code_challenge_method") != "S256" || q.Get("prompt") != "login" ||
		q.Get("scope") != config.Scope || q.Get("redirect_uri") != "https://mf.example/back" {
		t.Fatalf("sent to %s", address)
	}
	p.challenges[attempt.Nonce] = q.Get("code_challenge")
	return c.Exchange(ctx, config, attempt, attempt.Nonce, "https://mf.example/back")
}

func setUp(t *testing.T) (*fakeIdP, *Client, Config) {
	p := newIdP(t)
	c := &Client{HTTP: p.server.Client}
	return p, c, Config{Issuer: p.server.URL, ClientID: "app", ClientSecret: "s3cret", Scope: "openid email"}
}

func TestASignInIsChecked(t *testing.T) {
	p, c, config := setUp(t)
	p.claims = map[string]any{"groups": []any{"staff", 3, "admins"}, "email_verified": "true"}
	claims, err := p.trip(t, c, config)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Text("sub") != "s1" || strings.Join(claims.List("groups"), ",") != "staff,admins" || !claims.True("email_verified") {
		t.Errorf("claims = %v", claims)
	}
	if claims.Has("missing") || claims.List("missing") != nil {
		t.Error("a claim that wasn't sent")
	}
	if got := (Claims{"groups": "one"}).List("groups"); len(got) != 1 || got[0] != "one" {
		t.Errorf("one group alone = %v", got)
	}
}

func TestAddressesCanBeGivenWithoutDiscovery(t *testing.T) {
	p, c, config := setUp(t)
	p.discovery = false
	if err := c.Check(context.Background(), config); err == nil {
		t.Fatal("no discovery document and no addresses")
	}
	base := p.server.URL
	config.AuthorizationURL, config.TokenURL, config.KeysURL = base+"/authorize", base+"/other-token", base+"/other-keys"
	if _, err := p.trip(t, c, config); err != nil {
		t.Fatal(err)
	}
	// One address given replaces only that one.
	p.discovery = true
	config.AuthorizationURL, config.KeysURL = "", ""
	if _, err := p.trip(t, c, config); err != nil {
		t.Fatal(err)
	}
	config.TokenURL = "http://" + strings.TrimPrefix(base, "https://") + "/token"
	if err := c.Check(context.Background(), config); err == nil || !strings.Contains(err.Error(), "https") {
		t.Errorf("a token address in the open: %v", err)
	}
}

func TestHostsLimitTheAddresses(t *testing.T) {
	_, c, config := setUp(t)
	config.Hosts = []string{"idp.example"}
	if err := c.Check(context.Background(), config); err == nil || !strings.Contains(err.Error(), "isn't allowed") {
		t.Errorf("another host: %v", err)
	}
}

func TestAnswersThatAreWrongAreRefused(t *testing.T) {
	for name, c := range map[string]struct {
		claims, header map[string]any
		want           string
	}{
		"another issuer": {claims: map[string]any{"iss": "https://evil.example"}, want: "another issuer"},
		"another app":    {claims: map[string]any{"aud": "other"}, want: "another app"},
		"shared":         {claims: map[string]any{"aud": []any{"app", "other"}}, want: "another app"},
		"expired":        {claims: map[string]any{"exp": time.Now().Add(-time.Hour).Unix()}, want: "expired"},
		"future":         {claims: map[string]any{"iat": time.Now().Add(time.Hour).Unix()}, want: "future"},
		"nonce":          {claims: map[string]any{"nonce": "other"}, want: "another sign-in"},
		"weak":           {header: map[string]any{"alg": "HS256"}, want: "not one MissionFlow can check"},
		"unknown key":    {header: map[string]any{"kid": "k2"}, want: "doesn't list"},
	} {
		p, client, config := setUp(t)
		p.claims, p.header = c.claims, c.header
		if _, err := p.trip(t, client, config); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestAWrongVerifierOrSecretIsRefused(t *testing.T) {
	p, c, config := setUp(t)
	ctx := context.Background()
	attempt := NewAttempt()
	address, err := c.AuthURL(ctx, config, attempt, "https://mf.example/back", nil)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(address)
	p.challenges[attempt.Nonce] = u.Query().Get("code_challenge")
	other := attempt
	other.Verifier = "guessed"
	if _, err := c.Exchange(ctx, config, other, attempt.Nonce, "https://mf.example/back"); err == nil || !strings.Contains(err.Error(), "invalid_grant") {
		t.Errorf("a wrong verifier: %v", err)
	}
	config.ClientSecret = "wrong"
	if _, err := c.Exchange(ctx, config, attempt, attempt.Nonce, "https://mf.example/back"); err == nil {
		t.Error("a wrong secret")
	}
}

func TestASignatureMustBeTheProviders(t *testing.T) {
	p, c, config := setUp(t)
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	saved := *testKey
	*testKey = *other
	defer func() { *testKey = saved }()
	// The keys the provider lists were read before the key changed.
	*testKey = saved
	if err := c.Check(context.Background(), config); err != nil {
		t.Fatal(err)
	}
	*testKey = *other
	p.claims = nil
	// Now the provider signs with a key it lists under k1, but the
	// cached key is the old one.
	if _, err := p.trip(t, c, config); err == nil || !strings.Contains(err.Error(), "wrong signature") {
		t.Errorf("signed with another key: %v", err)
	}
}
