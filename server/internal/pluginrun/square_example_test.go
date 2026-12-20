package pluginrun

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
)

// squareExample installs the Square plugin; see sandboxPlugin.
func squareExample(t *testing.T) (*fixture, string) {
	f, c := sandboxPlugin(t, "square", "SQUARE_SANDBOX",
		map[string]string{"mode": "sandbox", "accessToken": "proxy-injected"})
	return f, c.AccountID
}

// squareSandbox calls Square's sandbox directly, as a payer's browser or
// Square's own testing page would.
func squareSandbox(t *testing.T, method, path string, out any) {
	t.Helper()
	req, _ := http.NewRequest(method, "https://connect.squareupsandbox.com"+path, nil)
	req.Header.Set("Square-Version", "2024-10-17")
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Transport: http.DefaultTransport}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("%s %s: %s", method, path, res.Status)
	}
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
}

// payInSandbox pays the payment link for an order the way Square's
// sandbox testing page does when someone clicks Test Payment.
func payInSandbox(t *testing.T, merchant, order string) {
	t.Helper()
	var list struct {
		Links []struct {
			ID      string `json:"id"`
			OrderID string `json:"order_id"`
		} `json:"payment_links"`
		Cursor string `json:"cursor"`
	}
	for page := 0; page < 20; page++ {
		path := "/v2/online-checkout/payment-links"
		if list.Cursor != "" {
			path += "?cursor=" + url.QueryEscape(list.Cursor)
		}
		list.Cursor = ""
		squareSandbox(t, "GET", path, &list)
		for _, l := range list.Links {
			if l.OrderID == order {
				panel := fmt.Sprintf("/v2/online-checkout/sandbox-testing-panel/api/%s/%s/", merchant, l.ID)
				for _, step := range []string{"mark-as-viewed", "add-contact-info", "checkout"} {
					squareSandbox(t, "POST", panel+step, nil)
				}
				return
			}
		}
		if list.Cursor == "" {
			break
		}
	}
	t.Fatalf("no payment link for order %s", order)
}

func TestSquareExampleTakesAndRefundsAPayment(t *testing.T) {
	ctx := context.Background()
	f, merchant := squareExample(t)
	a, err := f.runner.StartPayment(ctx, PaymentStart{PluginID: "square", Amount: "12.34", Currency: "USD",
		Description: "MissionFlow sandbox test", Return: func(id string) (string, string) {
			return "https://mf.example.org/paid/" + id, "https://mf.example.org/cancel/" + id
		}})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(a.RedirectURL)
	if a.Status != actions.Pending || u.Host != "sandbox.square.link" || a.ExternalID == "" {
		t.Fatalf("started %+v", a)
	}
	if err := f.runner.CheckPayment(ctx, a, "check"); err != nil {
		t.Fatal(err)
	}
	if a.Status != actions.Pending {
		t.Fatalf("before paying: %s %s", a.Status, a.Error)
	}

	payInSandbox(t, merchant, a.ExternalID)
	if err := f.runner.CheckPayment(ctx, a, "check"); err != nil {
		t.Fatal(err)
	}
	if a.Status != actions.Completed || a.Actual["amount"] != "12.34" || a.Actual["currency"] != "USD" {
		t.Fatalf("after paying: %s %q %v", a.Status, a.Error, a.Actual)
	}

	if err := f.runner.RefundPayment(ctx, a, adminID); err != nil {
		t.Fatal(err)
	}
	// Square finishes a refund a moment after it's asked for.
	for try := 0; a.Status != actions.Refunded && try < 15; try++ {
		time.Sleep(2 * time.Second)
		if err := f.runner.CheckPayment(ctx, a, "check"); err != nil {
			t.Fatal(err)
		}
	}
	if a.Status != actions.Refunded {
		t.Fatalf("after refund: %s %v", a.Status, a.Steps)
	}
}
