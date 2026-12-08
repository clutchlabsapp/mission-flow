package email

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

// Office 365 and Gmail accounts send with a sign-in rather than a password.
// An administrator registers an app with Microsoft or Google, enters its
// client ID and secret, and signs in once as the mailbox. Mission Flow keeps
// the refresh token that sign-in gives, and trades it for a short-lived
// access token whenever it sends.

// OAuthConfig is the sign-in setup for an Office 365 or Gmail account.
// redirectURL is where Microsoft or Google send the administrator back to.
func OAuthConfig(a Account, redirectURL string) *oauth2.Config {
	config := &oauth2.Config{ClientID: a.Settings.ClientID, ClientSecret: a.Secret, RedirectURL: redirectURL}
	switch a.Provider {
	case Office365:
		tenant := a.Settings.TenantID
		if tenant == "" {
			tenant = "organizations"
		}
		base := "https://login.microsoftonline.com/" + url.PathEscape(tenant) + "/oauth2/v2.0/"
		config.Endpoint = oauth2.Endpoint{AuthURL: base + "authorize", TokenURL: base + "token", AuthStyle: oauth2.AuthStyleInParams}
		config.Scopes = []string{"https://outlook.office.com/SMTP.Send", "offline_access", "openid", "email"}
	case Gmail:
		config.Endpoint = oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/auth",
			TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams}
		config.Scopes = []string{"https://mail.google.com/", "openid", "email"}
	}
	return config
}

// AuthCodeURL is where to send the administrator to sign in. Google gives a
// refresh token only when asked for offline access, and only on a consent
// screen.
func AuthCodeURL(config *oauth2.Config, state string) string {
	return config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"))
}

// SignedInAs is the mailbox a token response's ID token names. The token
// came straight from Microsoft or Google over TLS, so its claims are read
// without checking the signature.
func SignedInAs(token *oauth2.Token) string {
	raw, _ := token.Extra("id_token").(string)
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		Email             string `json:"email"`
		PreferredUsername string `json:"preferred_username"`
	}
	if json.Unmarshal(payload, &claims) != nil {
		return ""
	}
	for _, candidate := range []string{claims.Email, claims.PreferredUsername} {
		if IsAddress(candidate) {
			return candidate
		}
	}
	return ""
}

// ErrSignInExpired is a sign-in Microsoft or Google no longer accept: the
// password changed, access was withdrawn, or it went unused too long.
var ErrSignInExpired = errors.New("the Microsoft or Google sign-in has expired or was withdrawn; sign in again in Setup › Email")

// SignIns trades refresh tokens for access tokens, keeping each access
// token until shortly before it expires.
type SignIns struct {
	Store Store
	// Endpoint, when set, replaces Microsoft's and Google's, for tests.
	Endpoint *oauth2.Endpoint

	mu     sync.Mutex
	cached map[string]*oauth2.Token
	// pending are sign-ins sent to Microsoft or Google and not yet back,
	// by the state they carry.
	pending map[string]pendingSignIn
}

type pendingSignIn struct {
	accountID, userID string
	expires           time.Time
}

// signInWindow is how long an administrator has to finish signing in.
const signInWindow = 15 * time.Minute

// Begin notes a sign-in an administrator is starting, and returns the
// state that must come back with it. The state is random and kept only in
// memory: a sign-in that comes back to another server, or after a restart,
// is refused.
func (s *SignIns) Begin(accountID, userID string) string {
	state := rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending == nil {
		s.pending = map[string]pendingSignIn{}
	}
	now := time.Now()
	for key, p := range s.pending {
		if now.After(p.expires) {
			delete(s.pending, key)
		}
	}
	s.pending[state] = pendingSignIn{accountID: accountID, userID: userID, expires: now.Add(signInWindow)}
	return state
}

// Finish is the account a returning sign-in is for, once: false when the
// state is unknown, expired, or was started by someone else.
func (s *SignIns) Finish(state, userID string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pending[state]
	delete(s.pending, state)
	if !ok || p.userID != userID || time.Now().After(p.expires) {
		return "", false
	}
	delete(s.cached, p.accountID)
	return p.accountID, true
}

// Config is the account's sign-in setup, with the test endpoint if set.
func (s *SignIns) Config(a Account, redirectURL string) *oauth2.Config {
	config := OAuthConfig(a, redirectURL)
	if s.Endpoint != nil {
		config.Endpoint.TokenURL = s.Endpoint.TokenURL
		config.Endpoint.AuthStyle = s.Endpoint.AuthStyle
	}
	return config
}

// AccessToken is a current access token for the account.
func (s *SignIns) AccessToken(ctx context.Context, a Account) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if token := s.cached[a.ID]; token != nil && token.Expiry.After(time.Now().Add(time.Minute)) {
		return token.AccessToken, nil
	}
	if a.RefreshToken == "" {
		return "", ErrSignInExpired
	}
	token, err := s.Config(a, "").TokenSource(ctx, &oauth2.Token{RefreshToken: a.RefreshToken}).Token()
	var refused *oauth2.RetrieveError
	if errors.As(err, &refused) && refused.ErrorCode == "invalid_grant" {
		return "", ErrSignInExpired
	}
	if err != nil {
		return "", err
	}
	// Microsoft hands out a new refresh token each time, and the old one
	// lapses in time, so the new one is kept.
	if token.RefreshToken != "" && token.RefreshToken != a.RefreshToken {
		if err := s.Store.SaveSignIn(ctx, a.ID, token.RefreshToken, a.ConnectedAs); err != nil {
			return "", err
		}
	}
	if s.cached == nil {
		s.cached = map[string]*oauth2.Token{}
	}
	s.cached[a.ID] = token
	return token.AccessToken, nil
}

// Forget drops an account's cached access token, after it signs in again or
// its token was refused.
func (s *SignIns) Forget(accountID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.cached, accountID)
}
