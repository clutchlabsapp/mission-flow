package connections

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// Tokens adds connections' keys to requests, and keeps the tokens OAuth
// connections trade their client id and secret for until they expire.
type Tokens struct {
	// Client makes the token requests.
	Client *http.Client
	Now    func() time.Time

	mu    sync.Mutex
	cache map[string]token
}

type token struct {
	value   string
	expires time.Time
}

func (t *Tokens) now() time.Time {
	if t.Now != nil {
		return t.Now()
	}
	return time.Now()
}

// Value is a field's value, secret or not.
func (c *Connection) Value(key string) string {
	if v, ok := c.secrets[key]; ok {
		return v
	}
	return c.Settings[key]
}

// Strip takes off headers a plugin's code set that would carry keys, so
// only the connection's own reach the service.
func Strip(def plugins.Connection, header http.Header) {
	header.Del("Authorization")
	header.Del("Proxy-Authorization")
	if def.Auth.Header != "" {
		header.Del(def.Auth.Header)
	}
	if def.Auth.Kind == plugins.AuthSigV4 {
		for _, name := range []string{"X-Amz-Date", "X-Amz-Content-Sha256", "X-Amz-Security-Token"} {
			header.Del(name)
		}
	}
}

// Authorize adds the connection's keys to a request to one of its hosts.
func (t *Tokens) Authorize(ctx context.Context, def plugins.Connection, c *Connection, req *http.Request) error {
	if c.PluginID == SystemPlugin {
		return errors.New("MissionFlow's single sign-on keys are never added to a request")
	}
	if !def.HasHost(req.URL.Hostname()) || req.URL.Scheme != "https" {
		return fmt.Errorf("the %s keys only go to %s over https", def.Label, strings.Join(def.Hosts, ", "))
	}
	Strip(def, req.Header)
	a := def.Auth
	switch a.Kind {
	case plugins.AuthBearer:
		req.Header.Set("Authorization", "Bearer "+c.Value(a.Token))
	case plugins.AuthHeader:
		req.Header.Set(a.Header, c.Value(a.Token))
	case plugins.AuthBasic:
		req.SetBasicAuth(c.Value(a.Username), c.Value(a.Password))
	case plugins.AuthOAuth2, plugins.AuthJWT:
		value, err := t.oauth(ctx, def, c)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+value)
	case plugins.AuthSigV4:
		return signV4(req, c.Value(a.Username), c.Value(a.Password), c.Value(a.Region), a.Service, t.now())
	default:
		return fmt.Errorf("unknown auth %q", a.Kind)
	}
	return nil
}

// Forget drops a cached token, after the service refused it.
func (t *Tokens) Forget(def plugins.Connection, c *Connection) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.cache, cacheKey(def, c))
}

// cacheKey changes with the keys and with what the token is for, so new keys
// never use an old token.
func cacheKey(def plugins.Connection, c *Connection) string {
	address, _ := plugins.FillBlanks(def.Auth.TokenURL, c.Settings) // oauth refuses one that can't be filled
	a := def.Auth
	parts := []string{c.PluginID, c.ConnectionID, a.Kind, c.Value(a.Username), c.Value(a.Password), a.Scope, address,
		c.Value(a.Key), c.Value(a.Issuer), c.Value(a.Subject), c.Value(a.Audience)}
	for _, name := range sortedKeys(a.Extra) {
		parts = append(parts, name, c.Value(a.Extra[name]))
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

// oauth trades the client id and secret for a token at the token address,
// with the client credentials grant, or a jwt connection's signed claim,
// with the JWT bearer grant, and keeps it until a minute before it expires.
func (t *Tokens) oauth(ctx context.Context, def plugins.Connection, c *Connection) (string, error) {
	key := cacheKey(def, c)
	t.mu.Lock()
	cached, ok := t.cache[key]
	t.mu.Unlock()
	if ok && t.now().Before(cached.expires) {
		return cached.value, nil
	}
	address, err := plugins.FillBlanks(def.Auth.TokenURL, c.Settings)
	if err != nil {
		return "", err
	}
	form := url.Values{"grant_type": {"client_credentials"}}
	if def.Auth.Kind == plugins.AuthJWT {
		assertion, err := signClaim(def.Auth, c, address, t.now())
		if err != nil {
			return "", err
		}
		form = url.Values{"grant_type": {jwtGrant}, "assertion": {assertion}}
	}
	if def.Auth.Scope != "" && def.Auth.Kind == plugins.AuthOAuth2 {
		form.Set("scope", def.Auth.Scope)
	}
	for name, key := range def.Auth.Extra {
		if value := c.Value(key); value != "" {
			form.Set(name, value)
		}
	}
	// The manifest's check has seen that the address is one.
	req := must.Get(http.NewRequestWithContext(ctx, http.MethodPost, address, strings.NewReader(form.Encode())))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if def.Auth.Kind == plugins.AuthOAuth2 {
		req.SetBasicAuth(c.Value(def.Auth.Username), c.Value(def.Auth.Password))
	}
	client := t.Client
	if client == nil {
		client = http.DefaultClient
	}
	noRedirects := *client
	noRedirects.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := noRedirects.Do(req)
	if err != nil {
		return "", fmt.Errorf("signing in to %s: %w", def.Label, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s refused the keys (status %d)", def.Label, resp.StatusCode)
	}
	var answer struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &answer); err != nil || answer.AccessToken == "" {
		return "", errors.New(def.Label + " sent back no token")
	}
	life := time.Duration(answer.ExpiresIn)*time.Second - time.Minute
	if life <= 0 {
		life = time.Minute
	}
	t.mu.Lock()
	if t.cache == nil {
		t.cache = map[string]token{}
	}
	t.cache[key] = token{value: answer.AccessToken, expires: t.now().Add(life)}
	t.mu.Unlock()
	return answer.AccessToken, nil
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
