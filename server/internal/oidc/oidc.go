// Package oidc checks who someone is with an outside sign-in provider, an
// OpenID Connect identity provider, using its authorization code flow. It never trusts what the browser brings back: the one-time code is
// traded with the provider directly, and the answer's signature, issuer,
// audience, times and nonce are all checked.
package oidc

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	// maxAnswer is the most a provider's answer may be.
	maxAnswer = 1 << 20
	// cacheFor is how long a provider's addresses and keys are kept.
	cacheFor = time.Hour
	// refetchAfter is the soonest keys are read again for one not known.
	refetchAfter = time.Minute
	// skew allows for clocks that disagree a little.
	skew = 2 * time.Minute
)

// Config is one app registered with a provider.
type Config struct {
	// Issuer is the provider's address, which its answers name exactly.
	Issuer string
	// Hosts, when given, are the only ones any of its addresses may be on.
	// Without them any host will do, on https.
	Hosts                  []string
	ClientID, ClientSecret string
	Scope                  string
	// AuthorizationURL, TokenURL and KeysURL, when given, are used instead
	// of what the provider's discovery document says. With all three, it
	// isn't read at all, for providers that have none.
	AuthorizationURL, TokenURL, KeysURL string
}

// overridden is whether all three addresses are given.
func (c Config) overridden() bool {
	return c.AuthorizationURL != "" && c.TokenURL != "" && c.KeysURL != ""
}

// Client talks to providers, and remembers their addresses and keys.
type Client struct {
	// HTTP gives the client to use. Its redirects are not followed: a
	// provider's addresses are the ones it lists.
	HTTP func() *http.Client
	Now  func() time.Time

	mu    sync.Mutex
	known map[string]*provider
}

// provider is what an issuer says about itself.
type provider struct {
	Issuer        string `json:"issuer"`
	Authorization string `json:"authorization_endpoint"`
	Token         string `json:"token_endpoint"`
	Keys          string `json:"jwks_uri"`

	keys   map[string]*rsa.PublicKey
	readAt time.Time
}

func (c *Client) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Client) do(req *http.Request, into any) error {
	req.Header.Set("Accept", "application/json")
	direct := *c.HTTP()
	direct.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := direct.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		var said struct {
			Error string `json:"error"`
		}
		json.Unmarshal(data, &said) //nolint:errcheck // the status says enough
		return fmt.Errorf("%s answered %d %s", req.URL.Host, resp.StatusCode, said.Error)
	}
	if err := json.Unmarshal(data, into); err != nil {
		return fmt.Errorf("%s gave an answer that could not be read", req.URL.Host)
	}
	return nil
}

func (c *Client) get(ctx context.Context, address string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	return c.do(req, into)
}

// allowed is an address on https, at one of the hosts when there are any.
func allowed(address string, hosts []string) error {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" ||
		(len(hosts) > 0 && !slices.Contains(hosts, strings.ToLower(u.Hostname()))) {
		return fmt.Errorf("the provider uses an address that isn't allowed: %s (it must be on https)", address)
	}
	return nil
}

// discover is the provider's addresses and keys, read again when they are
// old, or when wanted is a key they don't hold.
func (c *Client) discover(ctx context.Context, config Config, wanted string) (*provider, error) {
	key := strings.Join([]string{config.Issuer, strings.Join(config.Hosts, ","), config.AuthorizationURL, config.TokenURL, config.KeysURL}, "\x00")
	c.mu.Lock()
	known := c.known[key]
	c.mu.Unlock()
	if known != nil {
		age := c.now().Sub(known.readAt)
		if age < cacheFor && (wanted == "" || known.keys[wanted] != nil || age < refetchAfter) {
			return known, nil
		}
	}
	if err := allowed(config.Issuer, config.Hosts); err != nil {
		return nil, err
	}
	p := &provider{readAt: c.now(), keys: map[string]*rsa.PublicKey{}}
	if !config.overridden() {
		if err := c.get(ctx, strings.TrimSuffix(config.Issuer, "/")+"/.well-known/openid-configuration", p); err != nil {
			return nil, err
		}
		if p.Issuer != config.Issuer {
			return nil, fmt.Errorf("the provider calls itself %q, not %q", p.Issuer, config.Issuer)
		}
	}
	for to, from := range map[*string]string{&p.Authorization: config.AuthorizationURL, &p.Token: config.TokenURL, &p.Keys: config.KeysURL} {
		if from != "" {
			*to = from
		}
	}
	for _, address := range []string{p.Authorization, p.Token, p.Keys} {
		if err := allowed(address, config.Hosts); err != nil {
			return nil, err
		}
	}
	var set struct {
		Keys []struct {
			Kind string `json:"kty"`
			Use  string `json:"use"`
			ID   string `json:"kid"`
			N    string `json:"n"`
			E    string `json:"e"`
		} `json:"keys"`
	}
	if err := c.get(ctx, p.Keys, &set); err != nil {
		return nil, err
	}
	for _, k := range set.Keys {
		n, nErr := base64.RawURLEncoding.DecodeString(k.N)
		e, eErr := base64.RawURLEncoding.DecodeString(k.E)
		if k.Kind != "RSA" || (k.Use != "" && k.Use != "sig") || k.ID == "" || nErr != nil || eErr != nil || len(n) < 256 || len(e) == 0 || len(e) > 4 {
			continue
		}
		p.keys[k.ID] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	if len(p.keys) == 0 {
		return nil, errors.New("the provider lists no keys to check its answers with")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.known == nil {
		c.known = map[string]*provider{}
	}
	c.known[key] = p
	return p, nil
}

// Check is whether the provider answers as the config says.
func (c *Client) Check(ctx context.Context, config Config) error {
	_, err := c.discover(ctx, config, "")
	return err
}

// Attempt is one person's trip to the provider: secrets only their browser
// brings back.
type Attempt struct {
	State    string `json:"state"`
	Nonce    string `json:"nonce"`
	Verifier string `json:"verifier"`
}

// NewAttempt is fresh secrets.
func NewAttempt() Attempt {
	return Attempt{State: secret(), Nonce: secret(), Verifier: secret()}
}

func secret() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// AuthURL is where to send the person. extra adds the provider's own
// settings.
func (c *Client) AuthURL(ctx context.Context, config Config, a Attempt, returnTo string, extra url.Values) (string, error) {
	p, err := c.discover(ctx, config, "")
	if err != nil {
		return "", err
	}
	u, err := url.Parse(p.Authorization)
	if err != nil {
		return "", err
	}
	challenge := sha256.Sum256([]byte(a.Verifier))
	q := u.Query()
	for name, values := range extra {
		q[name] = values
	}
	q.Set("response_type", "code")
	q.Set("client_id", config.ClientID)
	q.Set("redirect_uri", returnTo)
	q.Set("scope", config.Scope)
	q.Set("state", a.State)
	q.Set("nonce", a.Nonce)
	q.Set("code_challenge", base64.RawURLEncoding.EncodeToString(challenge[:]))
	q.Set("code_challenge_method", "S256")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// Claims are what the provider says about the person.
type Claims map[string]any

// Text is a claim that is text, or "".
func (c Claims) Text(name string) string {
	text, _ := c[name].(string)
	return text
}

// List is a claim that is a list of text, or one text alone, as some
// providers send a single group. Anything else in it is left out.
func (c Claims) List(name string) []string {
	switch value := c[name].(type) {
	case string:
		return []string{value}
	case []any:
		list := []string{}
		for _, one := range value {
			if text, ok := one.(string); ok {
				list = append(list, text)
			}
		}
		return list
	}
	return nil
}

// Has is whether the provider sent the claim at all.
func (c Claims) Has(name string) bool {
	_, ok := c[name]
	return ok
}

// True is a claim that is true, which some providers write as text.
func (c Claims) True(name string) bool { return c[name] == true || c[name] == "true" }

// Exchange trades the one-time code for who the person is.
func (c *Client) Exchange(ctx context.Context, config Config, a Attempt, code, returnTo string) (Claims, error) {
	p, err := c.discover(ctx, config, "")
	if err != nil {
		return nil, err
	}
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {returnTo},
		"client_id": {config.ClientID}, "client_secret": {config.ClientSecret}, "code_verifier": {a.Verifier}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.Token, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var answer struct {
		IDToken string `json:"id_token"`
	}
	if err := c.do(req, &answer); err != nil {
		return nil, err
	}
	return c.verify(ctx, config, answer.IDToken, a.Nonce)
}

var errBadToken = errors.New("the provider's answer is not one MissionFlow can check")

// verify checks a signed answer. Only RS256, which every provider must
// offer, so an answer can't choose a weaker way to be checked.
func (c *Client) verify(ctx context.Context, config Config, token, nonce string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errBadToken
	}
	var header struct {
		Algorithm string   `json:"alg"`
		KeyID     string   `json:"kid"`
		Critical  []string `json:"crit"`
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !decodePart(parts[0], &header) || header.Algorithm != "RS256" || header.KeyID == "" || len(header.Critical) > 0 {
		return nil, errBadToken
	}
	p, err := c.discover(ctx, config, header.KeyID)
	if err != nil {
		return nil, err
	}
	key := p.keys[header.KeyID]
	if key == nil {
		return nil, errors.New("the provider's answer is signed with a key it doesn't list")
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature); err != nil {
		return nil, errors.New("the provider's answer has a wrong signature")
	}
	claims := Claims{}
	if !decodePart(parts[1], &claims) {
		return nil, errBadToken
	}
	now := c.now()
	switch {
	case claims.Text("iss") != config.Issuer:
		return nil, errors.New("the provider's answer is from another issuer")
	case !claims.isFor(config.ClientID):
		return nil, errors.New("the provider's answer is for another app")
	case claims.time("exp").Add(skew).Before(now):
		return nil, errors.New("the provider's answer has expired")
	case claims.time("iat").After(now.Add(skew)) || claims.time("nbf").After(now.Add(skew)):
		return nil, errors.New("the provider's answer is from the future: check the server's clock")
	case nonce == "" || claims.Text("nonce") != nonce:
		return nil, errors.New("the provider's answer is for another sign-in")
	}
	return claims, nil
}

func decodePart(part string, into any) bool {
	data, err := base64.RawURLEncoding.DecodeString(part)
	return err == nil && json.Unmarshal(data, into) == nil
}

func (c Claims) time(name string) time.Time {
	seconds, _ := c[name].(float64)
	return time.Unix(int64(seconds), 0)
}

// isFor is whether the answer was meant for this app alone.
func (c Claims) isFor(clientID string) bool {
	if azp := c.Text("azp"); azp != "" && azp != clientID {
		return false
	}
	switch aud := c["aud"].(type) {
	case string:
		return aud == clientID
	case []any:
		return len(aud) == 1 && aud[0] == clientID
	}
	return false
}
