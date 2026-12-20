package pluginrun

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

const connectedLogic = `import { http, connections, store } from "mission-flow"

export const verify = {
  pay() {
    const r = http.fetch("https://example.com/me", { connection: "pay" })
    if (!r.ok) throw new Error("the service said " + r.status)
    return { id: r.json().account, name: "Shop" }
  },
}

export const schedules = {
  use() {
    let elsewhere = ""
    try { http.fetch("https://other.example.org/", { connection: "pay" }) } catch (e) { elsewhere = e.message }
    let unknown = ""
    try { http.fetch("https://example.com/me", { connection: "nope" }) } catch (e) { unknown = e.message }
    let plain = ""
    try { http.fetch("https://example.com/me") } catch (e) { plain = e.message }
    const info = connections.get("pay")
    const r = http.fetch("https://example.com/me", { connection: "pay", headers: { Authorization: "Bearer forged" } })
    store.set("out", { elsewhere, unknown, plain, info, status: r.status, account: r.json().account })
  },
}
`

// fakeService answers at example.com, which every request is sent to.
func fakeService(t *testing.T) *http.Client {
	return fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer k-123" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{}`))
			return
		}
		w.Write([]byte(`{"account":"ACC1"}`))
	})
}

// fakeServer serves the handler at example.com, which every request is
// sent to.
func fakeServer(t *testing.T, handler http.HandlerFunc) *http.Client {
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	transport := server.Client().Transport.(*http.Transport).Clone()
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	transport.TLSClientConfig = &tls.Config{RootCAs: transport.TLSClientConfig.RootCAs, ServerName: "example.com"}
	return &http.Client{Transport: transport}
}

func TestConnectionsAddKeysThePluginNeverSees(t *testing.T) {
	ctx := context.Background()
	manifest := plugins.Manifest{Format: 1, ID: "shop", Name: "Shop", Version: "1.0.0",
		Logic: &plugins.Logic{Entry: "logic/index.ts", Schedules: []plugins.Schedule{{Name: "use", Every: plugins.EveryHour}}},
		Connections: []plugins.Connection{{ID: "pay", Label: "Pay", Hosts: []string{"example.com"},
			Auth: plugins.ConnectionAuth{Kind: plugins.AuthBearer, Token: "key"},
			Fields: []plugins.ConnectionField{{Key: "key", Label: "Key", Secret: true},
				{Key: "mode", Label: "Mode", Options: []string{"sandbox", "live"}}}}}}
	f := setupWith(t, manifest, connectedLogic)
	f.runner.HTTP = fakeService(t)

	def := manifest.Connections[0]
	wrong, _ := connections.Candidate(def, "shop", nil, map[string]string{"key": "k-999", "mode": "sandbox"})
	if _, err := f.runner.VerifyConnection(ctx, "shop", wrong); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("wrong keys: %v", err)
	}
	candidate, _ := connections.Candidate(def, "shop", nil, map[string]string{"key": "k-123", "mode": "sandbox"})
	account, err := f.runner.VerifyConnection(ctx, "shop", candidate)
	if err != nil || account.ID != "ACC1" || account.Name != "Shop" {
		t.Fatalf("account = %+v, %v", account, err)
	}
	candidate.AccountID = account.ID
	if err := f.runner.Connections().Save(ctx, candidate, adminID); err != nil {
		t.Fatal(err)
	}

	list, _ := f.runner.Jobs(ctx)
	if err := list[0].Run(ctx); err != nil {
		t.Fatal(err)
	}
	raw, _ := f.runner.state(ctx, "shop", "kv.out")
	var out struct {
		Elsewhere, Unknown, Plain string
		Info                      map[string]any
		Status                    int
		Account                   string
	}
	json.Unmarshal(raw, &out)
	if out.Status != 200 || out.Account != "ACC1" {
		t.Errorf("the request with the keys: %s", raw)
	}
	if !strings.Contains(out.Elsewhere, "may not reach other.example.org") || !strings.Contains(out.Unknown, "no connection 'nope'") ||
		!strings.Contains(out.Plain, "only make web requests through its connections") {
		t.Errorf("refusals: %s", raw)
	}
	if out.Info["ready"] != true || out.Info["accountId"] != "ACC1" || strings.Contains(string(raw), "k-123") {
		t.Errorf("what the code reads: %s", raw)
	}
}
