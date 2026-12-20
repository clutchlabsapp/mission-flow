package pluginrun

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/builtin"
)

// sandboxPlugin installs a built-in plugin, by its folder's name. It
// always checks that its manifest and code load. With the environment
// variable sandbox set, it also connects to the service's sandbox, through
// a client that follows the environment's proxy settings, with the given
// settings. The keys in them are placeholders: the sandbox's network adds
// real ones.
func sandboxPlugin(t *testing.T, name, sandbox string, settings map[string]string) (*fixture, *connections.Connection) {
	t.Helper()
	release, err := builtin.Release(name)
	if err != nil {
		t.Fatal(err)
	}
	manifest := release.Manifest
	logic := release.Code.Sources[manifest.Logic.Entry]
	f := setupWith(t, manifest, logic)
	if os.Getenv(sandbox) == "" {
		t.Skipf("set %s=1 to talk to %s's sandbox", sandbox, manifest.Name)
	}
	f.runner.HTTP = &http.Client{Transport: http.DefaultTransport}
	conn := manifest.Connections[0]
	c, err := connections.Candidate(conn, conn.ID, nil, settings)
	if err != nil {
		t.Fatal(err)
	}
	account, err := f.runner.VerifyConnection(context.Background(), manifest.ID, c)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("keys belong to %s (%s)", account.ID, account.Name)
	c.AccountID, c.AccountName = account.ID, account.Name
	if err := f.runner.Connections().Save(context.Background(), c, adminID); err != nil {
		t.Fatal(err)
	}
	return f, c
}
