package pluginrun

import (
	"context"
	"strings"
	"testing"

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

func TestWebRequestsNeverReachInside(t *testing.T) {
	for _, address := range []string{"127.0.0.1:443", "10.0.0.5:443", "192.168.1.1:443", "169.254.169.254:80", "[::1]:443", "0.0.0.0:443"} {
		if err := publicOnly("tcp", address, nil); err == nil {
			t.Errorf("%s was allowed", address)
		}
	}
	if err := publicOnly("tcp", "93.184.216.34:443", nil); err != nil {
		t.Errorf("a public address was refused: %v", err)
	}
	r := &Runner{}
	// localhost resolves inside, so even a host the plugin may use is refused.
	_, err := r.fetch(context.Background(), []string{"localhost"}, "https://localhost/", fetchOptions{})
	if err == nil || !strings.Contains(err.Error(), "may not reach") {
		t.Errorf("localhost = %v", err)
	}
}
