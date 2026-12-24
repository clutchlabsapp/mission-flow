package app

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/mfa"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// shopManifest is a payment plugin with one connection, "pay", whose key
// goes on as a bearer token.
var shopManifest = plugins.Manifest{Format: 1, ID: "shop", Name: "Shop", Version: "1.0.0",
	Logic: &plugins.Logic{Entry: "logic/index.ts"},
	Connections: []plugins.Connection{{ID: "pay", Label: "Pay", Hosts: []string{"example.com"}, Webhooks: true,
		Auth: plugins.ConnectionAuth{Kind: plugins.AuthBearer, Token: "key"},
		Fields: []plugins.ConnectionField{{Key: "key", Label: "Key", Secret: true},
			{Key: "mode", Label: "Mode", Options: []string{"sandbox", "live"}}}}},
	Payments: &plugins.Payments{Connection: "pay", Currencies: []string{"USD"}}}

// installShop installs the shop plugin with the code, and sends its web
// requests to handler, as if it were example.com.
func installShop(t *testing.T, a *App, logic string, handler http.Handler) {
	t.Helper()
	ctx := context.Background()
	if err := shopManifest.Check(); err != nil {
		t.Fatal(err)
	}
	bundle, err := plugins.Bundle(map[string][]byte{"logic/index.ts": []byte(logic)}, "logic/index.ts")
	if err != nil {
		t.Fatal(err)
	}
	installer := a.pluginInstaller()
	plan, err := installer.Plan(ctx, plugins.Release{URL: "https://example.com/shop", Tag: "v1.0.0",
		Commit: strings.Repeat("b", 40), Manifest: shopManifest,
		Code: plugins.Code{Logic: bundle, Sources: map[string]string{"logic/index.ts": logic}}})
	if err != nil {
		t.Fatal(err)
	}
	plan.Enabled = true
	if _, err := installer.Install(ctx, plan, nil); err != nil {
		t.Fatal(err)
	}
	a.Plugins.Reset()
	reach(t, a, handler)
}

// reach sends plugins' web requests to handler, as if it were example.com.
func reach(t *testing.T, a *App, handler http.Handler) {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	transport := server.Client().Transport.(*http.Transport).Clone()
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	transport.TLSClientConfig = &tls.Config{RootCAs: transport.TLSClientConfig.RootCAs, ServerName: "example.com"}
	a.Plugins.HTTP = &http.Client{Transport: transport}
}

const verifyLogic = `import { http } from "mission-flow"
export const verify = {
  pay() {
    const r = http.fetch("https://example.com/me", { connection: "pay" })
    if (!r.ok) throw new Error("the keys were refused")
    return r.json()
  },
}
`

// accounts answers /me with the account each key belongs to.
var accounts = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	switch r.Header.Get("Authorization") {
	case "Bearer k-1", "Bearer k-1b":
		w.Write([]byte(`{"id":"ACC1","name":"Arts Center"}`))
	case "Bearer k-2":
		w.Write([]byte(`{"id":"ACC2","name":"Someone else"}`))
	default:
		w.WriteHeader(http.StatusUnauthorized)
	}
})

// adminWithTwoStep makes Ada an administrator with two-step sign-in on,
// and gives the secret her codes come from.
func adminWithTwoStep(t *testing.T, a *App) (*auth.Context, string) {
	t.Helper()
	ctx := context.Background()
	hash, _ := bcrypt.GenerateFromPassword([]byte(adaPassword), bcrypt.MinCost)
	seedAda(t, a, string(hash))
	if _, err := a.DB.Write.Exec(`UPDATE users SET is_admin = $1`, true); err != nil {
		t.Fatal(err)
	}
	setup, err := mfa.NewSetup(a.Cipher, "MissionFlow", "ada@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetPendingMFA(ctx, a.DB, adaID, setup.Sealed); err != nil {
		t.Fatal(err)
	}
	if err := store.EnableMFA(ctx, a.DB, adaID, setup.Sealed, 0, nil); err != nil {
		t.Fatal(err)
	}
	return &auth.Context{UserID: adaID, Name: "Ada", Email: "ada@example.com", IsAdmin: true}, setup.Secret
}

func sendingAccount(t *testing.T, a *App) {
	t.Helper()
	if err := a.emailStore().Save(context.Background(), &email.Account{Name: "Office", FromAddress: "office@example.org",
		Provider: email.SMTP, Settings: email.Settings{Host: "smtp.example.org"}, IsActive: true}); err != nil {
		t.Fatal(err)
	}
}

func queued(t *testing.T, a *App) int {
	var n int
	a.DB.Read.QueryRow(`SELECT COUNT(*) FROM email_messages`).Scan(&n)
	return n
}

func TestConnectionKeysNeedTwoStepAndTellEveryAdmin(t *testing.T) {
	a := testApp(t, config.Config{})
	installShop(t, a, verifyLogic, accounts)
	admin, secret := adminWithTwoStep(t, a)
	path := "/api/admin/plugins/shop/connections/pay"
	now := time.Now()
	body := func(key, code, confirm string) string {
		return `{"values":{"key":"` + key + `","mode":"sandbox"},"password":"` + adaPassword + `","code":"` + code +
			`","confirmAccount":"` + confirm + `"}`
	}

	if w := callAs(t, a, admin, "PUT", path, body("k-1", codeAt(t, secret, now), ""), nil); w.Code != http.StatusConflict ||
		!strings.Contains(w.Body.String(), "Setup › Email") {
		t.Fatalf("no email account = %d %s", w.Code, w.Body)
	}
	sendingAccount(t, a)
	if w := callAs(t, a, admin, "PUT", path, body("k-9", codeAt(t, secret, now), ""), nil); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "refused") {
		t.Errorf("refused keys = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "PUT", path, body("k-1", "000000", ""), nil); w.Code != http.StatusForbidden {
		t.Errorf("a wrong code = %d %s", w.Code, w.Body)
	}
	var saved connectionView
	if w := callAs(t, a, admin, "PUT", path, body("k-1", codeAt(t, secret, now), ""), &saved); w.Code != http.StatusOK ||
		saved.Saved == nil || saved.Saved.AccountID != "ACC1" {
		t.Fatalf("save = %d %s", w.Code, w.Body)
	}
	if queued(t, a) != 1 {
		t.Errorf("emails queued = %d", queued(t, a))
	}
	if w := callAs(t, a, admin, "PUT", path, body("k-1", codeAt(t, secret, now), ""), nil); w.Code != http.StatusForbidden {
		t.Errorf("a code used twice = %d", w.Code)
	}

	// Codes can't be used twice, so the rest start the clock again.
	fresh := func() string {
		a.DB.Write.Exec(`UPDATE users SET mfa_last_step = 0`)
		return codeAt(t, secret, now)
	}
	// New keys for the same account save.
	if w := callAs(t, a, admin, "PUT", path, body("k-1b", fresh(), ""), nil); w.Code != http.StatusOK {
		t.Fatalf("new keys = %d %s", w.Code, w.Body)
	}
	// Keys for another account are only saved once confirmed.
	var answer map[string]accountChange
	if w := callAs(t, a, admin, "PUT", path, body("k-2", fresh(), ""), &answer); w.Code != http.StatusOK ||
		answer["confirmAccount"].AccountTo != "ACC2" {
		t.Fatalf("another account = %d %s", w.Code, w.Body)
	}
	if c, _ := a.Plugins.Connections().Find(context.Background(), "shop", "pay"); c.AccountID != "ACC1" {
		t.Fatal("another account's keys were saved before confirming")
	}
	if w := callAs(t, a, admin, "PUT", path, body("k-2", fresh(), "ACC2"), nil); w.Code != http.StatusOK {
		t.Fatalf("confirmed = %d %s", w.Code, w.Body)
	}
	if !strings.Contains(auditActions(t, a), "connection.saved connection.saved connection.saved") {
		t.Errorf("audit = %s", auditActions(t, a))
	}

	var list []connectionView
	callAs(t, a, admin, "GET", "/api/admin/plugins/shop/connections", "", &list)
	if len(list) != 1 || list[0].Saved.AccountID != "ACC2" || !strings.Contains(list[0].WebhookURL, "/api/hooks/shop/pay/") ||
		strings.Contains(fmtJSON(list), "k-2") {
		t.Errorf("list = %+v", list)
	} // Nothing can call the desktop app, so it gives no address.
	a.Config.Desktop = true
	var onDesktop []connectionView
	callAs(t, a, admin, "GET", "/api/admin/plugins/shop/connections", "", &onDesktop)
	a.Config.Desktop = false
	if len(onDesktop) != 1 || onDesktop[0].WebhookURL != "" || !onDesktop[0].Desktop {
		t.Errorf("on the desktop: %+v", onDesktop)
	}

	// Without two-step sign-in, keys can't be saved at all.
	store.ResetMFA(context.Background(), a.DB, adaID)
	if w := callAs(t, a, admin, "PUT", path, body("k-2", fresh(), ""), nil); w.Code != http.StatusForbidden ||
		!strings.Contains(w.Body.String(), "Turn on two-step") {
		t.Errorf("without two-step = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "DELETE", path, "", nil); w.Code != http.StatusNoContent && w.Code != http.StatusOK {
		t.Errorf("delete = %d %s", w.Code, w.Body)
	}
	if c, _ := a.Plugins.Connections().Find(context.Background(), "shop", "pay"); c != nil {
		t.Error("the keys stayed after delete")
	}
}

// shopKeys saves keys for the shop's connection.
func shopKeys(t *testing.T, a *App) *connections.Connection {
	t.Helper()
	c, err := connections.Candidate(shopManifest.Connections[0], "shop", nil, map[string]string{"key": "k-1", "mode": "sandbox"})
	if err != nil {
		t.Fatal(err)
	}
	c.AccountID = "ACC1"
	if err := a.Plugins.Connections().Save(context.Background(), c, adaID); err != nil {
		t.Fatal(err)
	}
	return c
}

func fmtJSON(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

func TestWebhooksNeedTheirAddressesToken(t *testing.T) {
	a := testApp(t, config.Config{})
	installShop(t, a, verifyLogic+`
export const webhooks = {
  pay(call) {
    if (call.headers["x-sig"] !== "1") throw new Error("no signature")
    return { externalIds: [JSON.parse(call.body).order] }
  },
}
`, accounts)
	ctx := context.Background()
	keys := a.Plugins.Connections()
	c, err := connections.Candidate(shopManifest.Connections[0], "shop", nil, map[string]string{"key": "k-1", "mode": "sandbox"})
	if err != nil {
		t.Fatal(err)
	}
	c.AccountID = "ACC1"
	if err := keys.Save(ctx, c, adaID); err != nil {
		t.Fatal(err)
	}
	post := func(token, signature, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/hooks/shop/pay/"+token, strings.NewReader(body))
		r.Header.Set("X-Sig", signature)
		w := serve(t, a, r)
		return w
	}
	if w := post("wrong", "1", `{"order":"O-1"}`); w.Code != http.StatusNotFound {
		t.Errorf("wrong token = %d %s", w.Code, w.Body)
	}
	if w := post(c.WebhookToken(), "0", `{"order":"O-1"}`); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "no signature") {
		t.Errorf("refused by the plugin = %d %s", w.Code, w.Body)
	}
	if w := post(c.WebhookToken(), "1", `{"order":"O-1"}`); w.Code != http.StatusOK {
		t.Errorf("taken = %d %s", w.Code, w.Body)
	}
	if w := post(c.WebhookToken(), "1", strings.Repeat("x", pluginrun.MaxPaymentWebhook+1)); w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("too large = %d", w.Code)
	}
}
