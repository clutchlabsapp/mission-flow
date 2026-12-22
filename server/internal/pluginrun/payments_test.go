package pluginrun

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

const paymentLogic = `import { http } from "mission-flow"

const base = "https://example.com"
const call = (path, options) => http.fetch(base + path, { connection: "pay", ...options }).json()

export const verify = {
  pay() { return { id: call("/me").account, name: "Shop" } },
}

export const payments = {
  start(p) {
    const order = call("/orders", { method: "POST", body: JSON.stringify(p) })
    return { externalId: order.id, redirectUrl: order.redirect }
  },
  check(p) {
    const order = call("/orders/" + p.externalId)
    return { status: order.status, externalId: order.id, amount: order.amount, currency: order.currency, accountId: order.payee }
  },
  refund(p) { return call("/orders/" + p.externalId + "/refund", { method: "POST" }) },
}

export const webhooks = {
  pay(call) { return { externalIds: [JSON.parse(call.body).order] } },
}
`

// processor is a pretend payment service with one order.
type processor struct {
	mu       sync.Mutex
	account  string
	status   string
	amount   string
	redirect string
	payee    string
	started  map[string]any
}

func (p *processor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer k-123" {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{}`))
		return
	}
	switch {
	case r.URL.Path == "/me":
		json.NewEncoder(w).Encode(map[string]string{"account": p.account})
	case r.URL.Path == "/orders":
		json.NewDecoder(r.Body).Decode(&p.started)
		json.NewEncoder(w).Encode(map[string]string{"id": "ORDER-1", "redirect": p.redirect})
	case r.URL.Path == "/orders/ORDER-1/refund" && p.status == "refunded":
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`already refunded`))
	case r.URL.Path == "/orders/ORDER-1/refund":
		p.status = "refunded"
		w.Write([]byte(`{"status":"refunded"}`))
	case r.URL.Path == "/orders/ORDER-1":
		json.NewEncoder(w).Encode(map[string]string{"id": "ORDER-1", "status": p.status, "amount": p.amount, "currency": "USD",
			"payee": p.payee})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (p *processor) set(status, amount string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status, p.amount = status, amount
}

var payManifest = plugins.Manifest{Format: 1, ID: "shop", Name: "Shop", Version: "1.0.0",
	Logic: &plugins.Logic{Entry: "logic/index.ts"},
	Connections: []plugins.Connection{{ID: "pay", Label: "Pay", Hosts: []string{"example.com"},
		Auth:   plugins.ConnectionAuth{Kind: plugins.AuthBearer, Token: "key"},
		Fields: []plugins.ConnectionField{{Key: "key", Label: "Key", Secret: true}}, Webhooks: true}},
	Payments: &plugins.Payments{Connection: "pay", Currencies: []string{"USD"}}}

// paymentSetup is a plugin that takes payments, connected to account ACC1.
func paymentSetup(t *testing.T) (*fixture, *processor, *connections.Connection) {
	t.Helper()
	f := setupWith(t, payManifest, paymentLogic)
	p := &processor{account: "ACC1", status: "pending", redirect: "https://example.com/approve/ORDER-1"}
	f.runner.HTTP = fakeServer(t, p.ServeHTTP)
	c, _ := connections.Candidate(payManifest.Connections[0], "shop", nil, map[string]string{"key": "k-123"})
	c.AccountID = "ACC1"
	if err := f.runner.Connections().Save(context.Background(), c, adminID); err != nil {
		t.Fatal(err)
	}
	return f, p, c
}

func start(t *testing.T, f *fixture, amount string) (*actions.Action, error) {
	t.Helper()
	return f.runner.StartPayment(context.Background(), PaymentStart{PluginID: "shop", Amount: amount, Currency: "usd",
		Description: "Gala ticket", Return: func(id string) (string, string) {
			return "https://mf.example.org/paid/" + id, "https://mf.example.org/cancel/" + id
		}})
}

func TestAPaymentIsCheckedWithTheServiceAndRefunded(t *testing.T) {
	ctx := context.Background()
	f, p, c := paymentSetup(t)
	var heard []actions.Status
	f.runner.OnAction = func(_ context.Context, a actions.Action) { heard = append(heard, a.Status) }

	a, err := start(t, f, "25")
	if err != nil {
		t.Fatal(err)
	}
	if a.Status != actions.Pending || a.ExternalID != "ORDER-1" || a.RedirectURL != "https://example.com/approve/ORDER-1" ||
		a.Expected["amount"] != "25.00" || a.Expected["currency"] != "USD" || a.AccountID != "ACC1" || a.Code == "" {
		t.Fatalf("started %+v", a)
	}
	if p.started["amount"] != "25.00" || p.started["returnUrl"] != "https://mf.example.org/paid/"+a.ID {
		t.Fatalf("the service was asked for %v", p.started)
	}

	// A webhook while the payer is still on the checkout page changes nothing.
	if err := f.runner.Webhook(ctx, "shop", "pay", c.WebhookToken(), http.Header{}, `{"order":"ORDER-1"}`); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.runner.Actions().Get(ctx, a.ID); got.Status != actions.Pending {
		t.Fatal(got.Status)
	}

	p.set("completed", "25.00")
	if err := f.runner.Webhook(ctx, "shop", "pay", c.WebhookToken(), http.Header{}, `{"order":"ORDER-1"}`); err != nil {
		t.Fatal(err)
	}
	got, _ := f.runner.Actions().Get(ctx, a.ID)
	if got.Status != actions.Completed || got.Actual["amount"] != "25.00" {
		t.Fatalf("after the webhook %+v", got)
	}

	if err := f.runner.RefundPayment(ctx, got, adminID); err != nil {
		t.Fatal(err)
	}
	if got.Status != actions.Refunded || len(heard) != 3 || heard[2] != actions.Refunded {
		t.Fatalf("refund: %s, heard %v", got.Status, heard)
	}
	if err := f.runner.RefundPayment(ctx, got, adminID); err != ErrNotPaid {
		t.Fatalf("second refund: %v", err)
	}
}

func TestAPaymentThatDoesntMatchIsHeldForSomeone(t *testing.T) {
	ctx := context.Background()
	f, p, c := paymentSetup(t)

	a, _ := start(t, f, "25.00")
	p.set("completed", "1.00")
	if err := f.runner.CheckPayment(ctx, a, "check"); err != nil {
		t.Fatal(err)
	}
	if a.Status != actions.Mismatch || !strings.Contains(a.Error, "paid 1.00 USD, not 25.00 USD") {
		t.Fatalf("less paid: %s %q", a.Status, a.Error)
	}

	// Keys for another account, swapped in after the payment started.
	b, _ := start(t, f, "25.00")
	p.set("completed", "25.00")
	c.AccountID = "ACC2"
	if err := f.runner.Connections().Save(ctx, c, adminID); err != nil {
		t.Fatal(err)
	}
	if err := f.runner.CheckPayment(ctx, b, "check"); err != nil {
		t.Fatal(err)
	}
	if b.Status != actions.Mismatch || !strings.Contains(b.Error, "no longer points at account ACC1") {
		t.Fatalf("swapped keys: %s %q", b.Status, b.Error)
	}

	// The service says the money went to another account.
	c.AccountID = "ACC1"
	f.runner.Connections().Save(ctx, c, adminID)
	d, _ := start(t, f, "25.00")
	p.mu.Lock()
	p.payee = "ACC9"
	p.mu.Unlock()
	if err := f.runner.CheckPayment(ctx, d, "check"); err != nil {
		t.Fatal(err)
	}
	if d.Status != actions.Mismatch || !strings.Contains(d.Error, "went to account ACC9") {
		t.Fatalf("paid elsewhere: %s %q", d.Status, d.Error)
	}
}

func TestAPaymentCantSendThePayerElsewhere(t *testing.T) {
	ctx := context.Background()
	f, p, _ := paymentSetup(t)
	p.redirect = "https://evil.example.net/pay"
	a, err := start(t, f, "10")
	if err == nil || a == nil || a.Status != actions.Failed || !strings.Contains(a.Error, "isn't one of Pay's addresses") {
		t.Fatalf("redirect elsewhere: %+v, %v", a, err)
	}
	if _, err := start(t, f, "-5"); err == nil {
		t.Fatal("a negative amount started")
	}
	if err := f.runner.Webhook(ctx, "shop", "pay", "wrong", http.Header{}, `{}`); err != errNoWebhook {
		t.Fatalf("wrong token: %v", err)
	}
}
