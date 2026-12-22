package pluginrun

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

func wants(t *testing.T, what string, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("%s: %v, want %q", what, err, want)
	}
}

func TestScreensPastTheirLimitsAreRefused(t *testing.T) {
	deep := strings.Repeat(`[{"type":"row","children":`, maxDepth+1) + "[]" + strings.Repeat("}]", maxDepth+1)
	pieces := "[" + strings.TrimSuffix(strings.Repeat(`{"type":"text"},`, maxNodes+1), ",") + "]"
	rows := strings.TrimSuffix(strings.Repeat("{},", maxRows+1), ",")
	for want, raw := range map[string]string{
		"nests more than":    deep,
		"pieces":             pieces,
		"unknown input type": `[{"type":"input","inputType":"rocket"}]`,
		"a table may show":   `[{"type":"table","rows":[` + rows + `]}]`,
		"a text is longer":   `[{"type":"text","text":"` + strings.Repeat("x", maxText+1) + `"}]`,
	} {
		_, err := readView(json.RawMessage(raw))
		wants(t, want, err, want)
	}
	f, _ := everything(t)
	ctx := context.Background()
	viewer := &auth.Context{UserID: adminID, IsAdmin: true}
	for handler, want := range map[string]string{"render": "No such handler", "huge": "larger than 64 KB"} {
		view, err := f.runner.Screen(ctx, viewer, "all", "team", ScreenRequest{})
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.runner.Screen(ctx, viewer, "all", "team", ScreenRequest{State: view.State, Token: view.Token, Event: &ScreenEvent{Handler: handler}})
		wants(t, handler, err, want)
	}
}

func TestPluginsAreHeldToTheirLimits(t *testing.T) {
	ctx := context.Background()
	f, l := everything(t)
	list := func(args ...any) json.RawMessage { raw, _ := json.Marshal(args); return raw }
	hosts := f.runner.hosts(l, Caller(l), readWrite, nil)
	ask := func(name, want string, args ...any) {
		t.Helper()
		_, err := hosts[name](ctx, list(args...))
		wants(t, name, err, want)
	}
	ask("store.set", "a key is 1 to", "", 1)
	ask("store.set", "a stored value may be", "k", strings.Repeat("x", maxStateValue))
	ask("email.send", "no email account sends from", map[string]any{"to": "x@example.org", "subject": "Hi", "body": "Hi", "from": "else@example.org"})
	if err := f.runner.setState(ctx, "all", sharedPrefix+"a", json.RawMessage(`1`), "", 0); err != nil {
		t.Fatal(err)
	}
	wants(t, "too many values", f.runner.setState(ctx, "all", sharedPrefix+"b", json.RawMessage(`1`), sharedPrefix, 1), "at most 1 values")

	// A screen's code, and code working one connection, reach less.
	screen := f.runner.hosts(l, Caller(l), readWrite, &onScreen{viewer: &auth.Context{UserID: adminID, IsAdmin: true}, screen: &plugins.Screen{Fetch: true}})
	_, err := screen["http.fetch"](ctx, list("https://example.com/me", map[string]any{"connection": "pay"}))
	wants(t, "keys on a screen", err, "only background code")
	_, err = f.runner.connectionHosts(l, "pay")["http.fetch"](ctx, list("https://example.com/me", map[string]any{"connection": "other"}))
	wants(t, "another connection", err, "only through the pay connection")

	// Where a site may lead a request, and how much it may say.
	f.runner.HTTP = fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		case "/away":
			http.Redirect(w, r, "https://evil.example.net/", http.StatusFound)
		default:
			w.Write(make([]byte, MaxResponse+1))
		}
	})
	for path, want := range map[string]string{"/loop": "too many redirects", "/away": "may not reach evil.example.net", "/big": "larger than 1 MB"} {
		_, err := f.runner.fetch(ctx, []string{"example.com"}, "https://example.com"+path, fetchOptions{})
		wants(t, path, err, want)
	}
	c, err := f.runner.Connections().Find(ctx, "all", "pay")
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.runner.fetchConnected(ctx, l.Manifest.Connections[0], c, "https://example.com/away", fetchOptions{})
	if err != nil || got.(fetched).Status != http.StatusFound {
		t.Errorf("a request with keys was led away: %+v %v", got, err)
	}

	if err := f.runner.Connections().Delete(ctx, "all", "pay"); err != nil {
		t.Fatal(err)
	}
	ask("http.fetch", "isn't set up", "https://example.com/me", map[string]any{"connection": "pay"})
	if got := message(api.Fail(400, "why")); got != "why" {
		t.Errorf("message = %q", got)
	}
}

func TestAnAccountMustBeNamed(t *testing.T) {
	f, p, _ := paymentSetup(t)
	c, _ := connections.Candidate(payManifest.Connections[0], "shop", nil, map[string]string{"key": "k-123"})
	for account, want := range map[string]string{" ": "didn't say which account", strings.Repeat("9", 201): "over 200 characters"} {
		p.account = account
		_, err := f.runner.VerifyConnection(context.Background(), "shop", c)
		wants(t, want, err, want)
	}
}

func TestTheCatalogSaysWhyItIsOld(t *testing.T) {
	f, _ := everything(t)
	entries, _, problem, err := f.runner.Catalog(context.Background(), "https://example.com/x", false,
		func(context.Context, string) ([]byte, error) {
			return nil, fmt.Errorf("get: %w", context.DeadlineExceeded)
		})
	if err != nil || len(entries) != 0 || problem == nil || !strings.Contains(problem.Error(), "took too long") {
		t.Errorf("%v %v %v", entries, problem, err)
	}
}

func TestPaymentsThatCannotStartOrBeCheckedSayWhy(t *testing.T) {
	ctx := context.Background()
	f, p, c := paymentSetup(t)
	yen := PaymentStart{PluginID: "shop", Amount: "5", Currency: "JPY", Description: "x", Return: func(string) (string, string) { return "", "" }}
	_, err := f.runner.StartPayment(ctx, yen)
	wants(t, "yen", err, "doesn't take JPY")

	// The service answers about another payment.
	a, err := start(t, f, "25")
	if err != nil {
		t.Fatal(err)
	}
	a.ExternalID = "ORDER-1/"
	f.runner.HTTP = fakeServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"id":"ORDER-2","status":"completed","amount":"25.00","currency":"USD"}`))
	})
	if err := f.runner.CheckPayment(ctx, a, "check"); err != nil || a.Status != actions.Mismatch || !strings.Contains(a.Error, "answered about ORDER-2") {
		t.Errorf("another payment: %s %q %v", a.Status, a.Error, err)
	}

	// Paid, and then the connection was pointed at another account.
	f.runner.HTTP = fakeServer(t, p.ServeHTTP)
	paid, err := start(t, f, "25")
	if err != nil {
		t.Fatal(err)
	}
	p.set("completed", "25.00")
	if err := f.runner.CheckPayment(ctx, paid, "check"); err != nil || paid.Status != actions.Completed {
		t.Fatalf("%s %v", paid.Status, err)
	}
	c.AccountID = "ACC2"
	if err := f.runner.Connections().Save(ctx, c, adminID); err != nil {
		t.Fatal(err)
	}
	wants(t, "checking", f.runner.CheckPayment(ctx, paid, "check"), "no longer points at account ACC1")
	wants(t, "refunding", f.runner.RefundPayment(ctx, paid, "admin"), "can't be refunded here")

	// One that never reached the service is given up on after a while.
	stuck := &actions.Action{PluginID: "shop", ConnectionID: "pay", AccountID: "ACC2", Kind: PaymentKind, Code: "stuck",
		Expected: map[string]any{"amount": "1.00", "currency": "USD"}}
	then := f.runner.Actions()
	then.Now = func() time.Time { return time.Now().Add(-time.Hour) }
	if err := then.Create(ctx, stuck); err != nil {
		t.Fatal(err)
	}
	if err := f.runner.CheckPayment(ctx, stuck, "check"); err != nil || stuck.Status != actions.Failed {
		t.Errorf("stuck: %s %v", stuck.Status, err)
	}

	// A service that names no payment, and a database that then fails too.
	f.runner.HTTP = fakeServer(t, func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`{"redirect":"https://example.com/x"}`)) })
	_, err = start(t, f, "5")
	wants(t, "no id", err, "gave no id for the payment")
	token := c.WebhookToken()
	if _, err := f.d.Write.Exec(`UPDATE plugins SET is_enabled = $1`, false); err != nil {
		t.Fatal(err)
	}
	if err := f.on(f.d).Webhook(ctx, "shop", "pay", token, http.Header{}, `{}`); !errors.Is(err, errNoWebhook) {
		t.Errorf("a webhook to a plugin that is off: %v", err)
	}
	if _, err := f.d.Write.Exec(`UPDATE plugins SET is_enabled = $1`, true); err != nil {
		t.Fatal(err)
	}
	f.runner.HTTP = fakeServer(t, func(w http.ResponseWriter, _ *http.Request) { f.d.Close(); w.Write([]byte(`{}`)) })
	if a, err := start(t, f, "5"); err == nil || a != nil {
		t.Errorf("neither started nor saved as failed: %+v %v", a, err)
	}
}

func TestPaymentsNeedAPluginThatTakesThem(t *testing.T) {
	f, _ := everything(t)
	_, err := f.runner.StartPayment(context.Background(), PaymentStart{PluginID: "all", Amount: "5", Currency: "USD"})
	wants(t, "no payments", err, "doesn't take payments")
	g, _, _ := paymentSetup(t)
	if err := g.runner.Connections().Delete(context.Background(), "shop", "pay"); err != nil {
		t.Fatal(err)
	}
	_, err = start(t, g, "5")
	wants(t, "no keys", err, "isn't set up")
}
