package sso

import (
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/oidc"
)

func provider(t *testing.T, settings map[string]string) *Provider {
	t.Helper()
	values := map[string]string{DisplayName: "Acme", Issuer: "https://idp.example", ClientID: "app", ClientSecret: "s",
		Rules:          `[{"groups":["program-admin","site-director"],"profileId":"admin"},{"groups":["program-staff"],"profileId":"staff"}]`,
		DefaultProfile: "staff"}
	for k, v := range settings {
		values[k] = v
	}
	c, err := connections.Candidate(Definition, connections.SystemPlugin, nil, values)
	if err != nil {
		t.Fatal(err)
	}
	c.ConnectionID = "acme"
	p, err := Read(c)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// The first rule that lists one of someone's groups wins.
func TestTheFirstMatchingRuleSetsTheProfile(t *testing.T) {
	p := provider(t, nil)
	for name, c := range map[string]struct {
		claims oidc.Claims
		want   string
	}{
		"both":          {oidc.Claims{"groups": []any{"program-staff", "program-admin"}}, "admin"},
		"any of a rule": {oidc.Claims{"groups": []any{"site-director"}}, "admin"},
		"staff":         {oidc.Claims{"groups": []any{"program-staff", "other"}}, "staff"},
		"no match":      {oidc.Claims{"groups": []any{"other"}}, ""},
		"none in it":    {oidc.Claims{"groups": []any{}}, ""},
		"no claim":      {oidc.Claims{}, "staff"},
		"case counts":   {oidc.Claims{"groups": []any{"Program-Staff"}}, ""},
	} {
		if got := p.Profile(c.claims); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	other := provider(t, map[string]string{GroupClaim: "roles"})
	if got := other.Profile(oidc.Claims{"groups": []any{"other"}, "roles": "program-admin"}); got != "admin" {
		t.Errorf("another claim name: %q", got)
	}
}

func TestSettingsAreRead(t *testing.T) {
	p := provider(t, nil)
	if !p.TrustMFA || p.Enabled || p.Config.Scope != BaseScope || p.GroupClaim != "groups" || p.Config.ClientSecret != "s" {
		t.Errorf("defaults: %+v", p)
	}
	p = provider(t, map[string]string{TrustMFA: Off, Enabled: On, ExtraScopes: "groups email offline", AllowedDomains: " Acme.org, @staff.acme.org ",
		ExtraParams: "prompt=select_account\n\nhd = acme.org"})
	if p.TrustMFA || !p.Enabled || p.Config.Scope != "openid email profile groups offline" {
		t.Errorf("set: %+v", p)
	}
	if !p.Allows("ada@acme.org") || !p.Allows("b@STAFF.acme.org") || p.Allows("eve@evil.org") || p.Allows("acme.org") {
		t.Errorf("domains %v", p.Domains)
	}
	if p.Params.Get("prompt") != "select_account" || p.Params.Get("hd") != "acme.org" {
		t.Errorf("params %v", p.Params)
	}
	if !provider(t, nil).Allows("anyone@anywhere.example") {
		t.Error("no domains allows any")
	}
}

func TestExtraParametersCannotChangeTheFlow(t *testing.T) {
	for _, text := range []string{"state=x", "redirect_uri=https://evil.example", "no equals", "=value"} {
		if _, err := ReadParams(text); err == nil {
			t.Errorf("%q was taken", text)
		}
	}
	if _, err := ReadParams("scope=admin"); err == nil || !strings.Contains(err.Error(), "sets scope") {
		t.Errorf("scope: %v", err)
	}
}

func TestSlugs(t *testing.T) {
	for slug, want := range map[string]bool{"acme": true, "acme-idp-2": true, "": false, "-a": false, "Acme": false, "a/b": false,
		strings.Repeat("a", 41): false} {
		if ValidSlug(slug) != want {
			t.Errorf("%q", slug)
		}
	}
}
