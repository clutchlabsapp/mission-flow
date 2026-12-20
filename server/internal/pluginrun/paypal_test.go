package pluginrun

import (
	"context"
	"net/url"
	"os"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
)

// paypalPlugin installs the PayPal plugin; see sandboxPlugin.
func paypalPlugin(t *testing.T) (*fixture, *connections.Connection) {
	return sandboxPlugin(t, "paypal", "PAYPAL_SANDBOX",
		map[string]string{"mode": "sandbox", "clientId": "proxy-injected", "secret": "proxy-injected"})
}

func TestPayPalStartsAPayment(t *testing.T) {
	ctx := context.Background()
	f, _ := paypalPlugin(t)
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
func TestPayPalCapturesAndRefunds(t *testing.T) {
	ctx := context.Background()
	f, c := paypalPlugin(t)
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
