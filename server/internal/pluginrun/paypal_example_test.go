package pluginrun

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// sandboxPlugin installs the plugin in examples/plugins/<name>. It always
// checks that its manifest and code load. With the environment variable
// sandbox set, it also connects to the service's sandbox, through a
// client that follows the environment's proxy settings, with the given
// settings. The keys in them are placeholders: the sandbox's network adds
// real ones.
func sandboxPlugin(t *testing.T, name, sandbox string, settings map[string]string) (*fixture, *connections.Connection) {
	t.Helper()
	dir := "../../../examples/plugins/" + name + "/"
	raw, err := os.ReadFile(dir + "mission-flow-plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest plugins.Manifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	logic, err := os.ReadFile(dir + "logic/index.ts")
	if err != nil {
		t.Fatal(err)
	}
	f := setupWith(t, manifest, string(logic))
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

// paypalExample installs the PayPal plugin; see sandboxPlugin.
func paypalExample(t *testing.T) (*fixture, *connections.Connection) {
	return sandboxPlugin(t, "paypal", "PAYPAL_SANDBOX",
		map[string]string{"mode": "sandbox", "clientId": "proxy-injected", "secret": "proxy-injected"})
}

func TestPayPalExampleStartsAPayment(t *testing.T) {
	ctx := context.Background()
	f, _ := paypalExample(t)
	a, err := f.runner.StartPayment(ctx, PaymentStart{PluginID: "paypal", Amount: "12.34", Currency: "USD",
		Description: "MissionFlow sandbox test", Return: func(id string) (string, string) {
			return "https://mf.example.org/paid/" + id, "https://mf.example.org/cancel/" + id
		}})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(a.RedirectURL)
	if a.Status != actions.Pending || u.Host != "www.sandbox.paypal.com" || a.ExternalID == "" {
		t.Fatalf("started %+v", a)
	}
	if err := f.runner.CheckPayment(ctx, a, "check"); err != nil {
		t.Fatal(err)
	}
	if a.Status != actions.Pending {
		t.Fatalf("before approval: %s %s", a.Status, a.Error)
	}
	t.Logf("order %s: approve it at %s", a.ExternalID, a.RedirectURL)
}

// With PAYPAL_ORDER naming an order a sandbox buyer approved for 12.34
// USD, this captures and refunds it.
func TestPayPalExampleCapturesAndRefunds(t *testing.T) {
	ctx := context.Background()
	f, c := paypalExample(t)
	order := os.Getenv("PAYPAL_ORDER")
	if order == "" {
		t.Skip("set PAYPAL_ORDER to an approved order's id")
	}
	store := f.runner.Actions()
	a := &actions.Action{PluginID: "paypal", ConnectionID: "paypal", AccountID: c.AccountID, Kind: PaymentKind, Code: "test",
		Expected: map[string]any{"amount": "12.34", "currency": "USD", "description": "MissionFlow sandbox test"}}
	if err := store.Create(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := store.Move(ctx, a, actions.Change{To: actions.Pending, ExternalID: order}); err != nil {
		t.Fatal(err)
	}
	if err := f.runner.CheckPayment(ctx, a, "check"); err != nil {
		t.Fatal(err)
	}
	if a.Status != actions.Completed {
		t.Fatalf("after capture: %s %q %v", a.Status, a.Error, a.Actual)
	}
	if err := f.runner.RefundPayment(ctx, a, adminID); err != nil {
		t.Fatal(err)
	}
	if a.Status != actions.Refunded {
		t.Fatalf("after refund: %s %v", a.Status, a.Steps)
	}
}
