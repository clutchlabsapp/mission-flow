package pluginrun

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/netguard"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

func TestWebRequestsReachOnlyTheirHosts(t *testing.T) {
	hosts := webHosts(plugins.Manifest{Permissions: []string{"http:API.example.com", "records.read:person"}})
	if len(hosts) != 1 || hosts[0] != "api.example.com" {
		t.Fatalf("hosts = %v", hosts)
	}
	for raw, want := range map[string]string{
		"https://api.example.com/v1":       "",
		"https://API.EXAMPLE.com:8443/v1":  "",
		"http://api.example.com/v1":        "only fetch https",
		"https://evil.example.com/":        "may not reach evil.example.com",
		"https://user:pw@api.example.com/": "only fetch https",
	} {
		_, err := allowedURL(raw, hosts)
		if (want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v", raw, err)
		}
	}
}

func TestWebRequestsReachWildcardSubdomains(t *testing.T) {
	hosts := webHosts(plugins.Manifest{Permissions: []string{"http:*.Example.com"}})
	for raw, want := range map[string]string{
		"https://api.example.com/":     "",
		"https://a.b.EXAMPLE.com/":     "",
		"https://example.com/":         "may not reach example.com",
		"https://badexample.com/":      "may not reach badexample.com",
		"https://example.com.evil.io/": "may not reach",
	} {
		_, err := allowedURL(raw, hosts)
		if (want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v", raw, err)
		}
	}
}

func TestWebRequestsNeverReachInside(t *testing.T) {
	r := &Runner{}
	// localhost resolves inside, so even a host the plugin may use is refused.
	_, err := r.fetch(context.Background(), []string{"localhost"}, "https://localhost/", fetchOptions{})
	if !errors.Is(err, netguard.ErrNotPublic) {
		t.Errorf("localhost = %v", err)
	}
}
