// Package sso describes MissionFlow's single sign-on providers: OpenID
// Connect identity providers an administrator sets up, kept as connections
// under connections.SystemPlugin. It reads a provider's settings and works
// out which profile a person gets from the groups the provider sends.
package sso

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/oidc"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// The settings a provider keeps, by key.
const (
	Issuer           = "issuer"
	ClientID         = "clientId"
	ClientSecret     = "clientSecret"
	DisplayName      = "displayName"
	Rules            = "rules"
	DefaultProfile   = "defaultProfile"
	TrustMFA         = "trustMfa"
	GroupClaim       = "groupClaim"
	AllowedDomains   = "allowedDomains"
	ExtraScopes      = "extraScopes"
	AuthorizationURL = "authorizationUrl"
	TokenURL         = "tokenUrl"
	KeysURL          = "keysUrl"
	ExtraParams      = "extraParams"
	Enabled          = "enabled"
)

// On and Off are the values of the two switches.
const (
	On  = "on"
	Off = "off"
)

// BaseScope is always asked for.
const BaseScope = "openid email profile"

// DefaultGroupClaim is where groups are looked for when no other is named.
const DefaultGroupClaim = "groups"

// Definition is what every provider's connection holds. The rules are a
// JSON list, written by the admin screen, never typed.
var Definition = plugins.Connection{ID: "sso", Label: "Single sign-on", Fields: []plugins.ConnectionField{
	{Key: DisplayName, Label: "Display name"},
	{Key: Issuer, Label: "Issuer URL"},
	{Key: ClientID, Label: "Client ID"},
	{Key: ClientSecret, Label: "Client secret", Secret: true},
	{Key: Rules, Label: "Profile rules"},
	{Key: DefaultProfile, Label: "Default profile"},
	{Key: TrustMFA, Label: "Trust the identity provider for two-step sign-in", Optional: true, Options: []string{On, Off}},
	{Key: GroupClaim, Label: "Group claim name", Optional: true},
	{Key: AllowedDomains, Label: "Allowed email domains", Optional: true},
	{Key: ExtraScopes, Label: "Extra scopes", Optional: true},
	{Key: AuthorizationURL, Label: "Authorization URL", Optional: true},
	{Key: TokenURL, Label: "Token URL", Optional: true},
	{Key: KeysURL, Label: "Keys (JWKS) URL", Optional: true},
	{Key: ExtraParams, Label: "Extra authorization parameters", Optional: true},
	{Key: Enabled, Label: "Enabled", Optional: true, Options: []string{On, Off}},
}}

// Rule gives a profile to anyone in any of its groups.
type Rule struct {
	Groups    []string `json:"groups"`
	ProfileID string   `json:"profileId"`
}

// Provider is one provider's settings, read.
type Provider struct {
	Slug           string
	Name           string
	Config         oidc.Config
	Rules          []Rule
	DefaultProfile string
	TrustMFA       bool
	GroupClaim     string
	Domains        []string
	Params         url.Values
	Enabled        bool
}

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

// ValidSlug is a provider's name in addresses: lowercase letters, digits
// and dashes.
func ValidSlug(slug string) bool { return slugPattern.MatchString(slug) }

// Read is a saved provider's settings. An error is settings that can't be
// used, which only a broken save leaves.
func Read(c *connections.Connection) (*Provider, error) {
	s := c.Settings
	p := &Provider{Slug: c.ConnectionID, Name: s[DisplayName], DefaultProfile: s[DefaultProfile],
		TrustMFA: s[TrustMFA] != Off, GroupClaim: strings.TrimSpace(s[GroupClaim]), Enabled: s[Enabled] == On,
		Config: oidc.Config{Issuer: s[Issuer], ClientID: s[ClientID], ClientSecret: c.Value(ClientSecret),
			AuthorizationURL: s[AuthorizationURL], TokenURL: s[TokenURL], KeysURL: s[KeysURL]}}
	if p.GroupClaim == "" {
		p.GroupClaim = DefaultGroupClaim
	}
	scopes := strings.Fields(BaseScope)
	for _, scope := range strings.Fields(s[ExtraScopes]) {
		if !slices.Contains(scopes, scope) {
			scopes = append(scopes, scope)
		}
	}
	p.Config.Scope = strings.Join(scopes, " ")
	for _, domain := range strings.Split(s[AllowedDomains], ",") {
		if domain = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(domain), "@")); domain != "" {
			p.Domains = append(p.Domains, domain)
		}
	}
	var err error
	if p.Params, err = ReadParams(s[ExtraParams]); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(s[Rules]), &p.Rules); err != nil {
		return nil, fmt.Errorf("the profile rules can't be read: %w", err)
	}
	return p, nil
}

// reserved are what MissionFlow sets itself, which extra parameters can't
// change.
var reserved = []string{"response_type", "client_id", "redirect_uri", "scope", "state", "nonce", "code_challenge", "code_challenge_method"}

// ReadParams is key=value lines, such as prompt=select_account.
func ReadParams(text string) (url.Values, error) {
	params := url.Values{}
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		switch {
		case !ok || key == "":
			return nil, fmt.Errorf("each extra parameter goes on its own line as key=value, not %q", line)
		case slices.Contains(reserved, key):
			return nil, fmt.Errorf("MissionFlow sets %s itself", key)
		}
		params.Add(key, strings.TrimSpace(value))
	}
	return params, nil
}

// Profile is the profile someone gets from the groups the provider sent:
// the first rule listing one of them, or the default when the provider sent
// no groups claim at all. "" is groups sent and none matching.
func (p *Provider) Profile(claims oidc.Claims) string {
	if !claims.Has(p.GroupClaim) {
		return p.DefaultProfile
	}
	groups := claims.List(p.GroupClaim)
	if n := p.Rule(groups); n >= 0 {
		return p.Rules[n].ProfileID
	}
	return ""
}

// Rule is the position of the first rule listing one of the groups, or -1.
func (p *Provider) Rule(groups []string) int {
	return slices.IndexFunc(p.Rules, func(r Rule) bool {
		return slices.ContainsFunc(r.Groups, func(g string) bool { return slices.Contains(groups, g) })
	})
}

// Allows is whether an email's domain may sign in.
func (p *Provider) Allows(email string) bool {
	if len(p.Domains) == 0 {
		return true
	}
	_, domain, ok := strings.Cut(strings.ToLower(email), "@")
	return ok && slices.Contains(p.Domains, domain)
}
