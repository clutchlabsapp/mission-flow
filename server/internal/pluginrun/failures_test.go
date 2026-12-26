package pluginrun

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// everythingLogic does whatever it is told to get wrong.
const everythingLogic = `import { records } from "mission-flow"
export function beforeSave(record: any) {
  if (record.data.firstName === "seven") return 7
  if (record.data.firstName === "rename") return { changes: { firstName: "renamed" } }
}
export function onEvent() {}
const screen = {
  render: (state: any) => state === "junk" ? 7 : [{ type: "text", text: "hi" }],
  junk: () => "junk",
  huge: () => "x".repeat(70000),
  fails: () => { throw new Error("no") },
}
export const screens = { team: screen, admin: screen }
export const endpoints = { good: () => ({ body: "ok" }), odd: () => ({ nope: 1 }) }
`

func everything(t *testing.T) (*fixture, *plugins.Loaded) {
	t.Helper()
	f := setupWith(t, plugins.Manifest{Format: 1, ID: "all", Name: "All", Version: "1.0.0",
		Permissions: []string{"records.write:person", "records.delete", "email.send", "http:example.com", "files.read", "files.write"},
		Logic:       &plugins.Logic{Entry: "logic/index.ts", BeforeSave: []string{"person"}, Events: []string{"person"}},
		Screens:     []plugins.Screen{{ID: "team", Title: "Team", Audience: plugins.AudienceEveryone}, {ID: "admin", Title: "Admin"}},
		Endpoints:   []plugins.Endpoint{{ID: "good", Title: "Good"}, {ID: "odd", Title: "Odd"}},
		Connections: []plugins.Connection{{ID: "pay", Label: "Pay", Hosts: []string{"example.com"},
			Auth:   plugins.ConnectionAuth{Kind: plugins.AuthBearer, Token: "key"},
			Fields: []plugins.ConnectionField{{Key: "key", Label: "Key", Secret: true}}}}}, everythingLogic)
	f.runner.HTTP = fakeService(t)
	f.runner.QueueEmail = func(_ context.Context, m *email.Message) error { m.ID = "queued"; return nil }
	c, _ := connections.Candidate(plugins.Connection{ID: "pay", Fields: []plugins.ConnectionField{{Key: "key", Secret: true}}}, "all", nil, map[string]string{"key": "k-123"})
	if err := f.runner.Connections().Save(context.Background(), c, adminID); err != nil {
		t.Fatal(err)
	}
	account := email.Account{Name: "A", FromAddress: "a@example.org", Provider: email.SendGrid, Secret: "SG.key", IsActive: true}
	if err := (email.Store{DB: f.d, Cipher: testCipher}).Save(context.Background(), &account); err != nil {
		t.Fatal(err)
	}
	active, err := f.runner.Active(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return f, active[0]
}

// on is the fixture's runner on another database.
func (f *fixture) on(d *db.DB) *Runner {
	return &Runner{DB: d, Cipher: f.runner.Cipher, HTTP: f.runner.HTTP, QueueEmail: f.runner.QueueEmail, Lag: f.runner.Lag,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

// Whatever a plugin's code asks for that goes wrong is an error it sees.
func TestEverythingAPluginAsksForCanFail(t *testing.T) {
	ctx := context.Background()
	f, l := everything(t)
	person, err := f.admin.Create(ctx, f.person, meta.Data{"firstName": "Ada"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	spare, err := f.admin.Create(ctx, f.person, meta.Data{"firstName": "Spare"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (plugins.Installer{DB: f.d}).SetDeletable(ctx, "all", []string{"person"}); err != nil {
		t.Fatal(err)
	}
	f.runner.Reset()
	if active, err := f.runner.Active(ctx); err != nil {
		t.Fatal(err)
	} else {
		l = active[0]
	}
	if err := f.runner.setState(ctx, "all", sharedPrefix+"k", json.RawMessage(`1`), "", 0); err != nil {
		t.Fatal(err)
	}
	list := func(args ...any) json.RawMessage { raw, _ := json.Marshal(args); return raw }
	kept, err := f.admin.Attach(ctx, f.person, person.ID, records.Upload{Bytes: []byte("hello"), Filename: "a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	good := map[string]json.RawMessage{
		"records.find":     list("person", map[string]any{}),
		"records.get":      list("person", person.ID),
		"records.create":   list("person", map[string]any{"firstName": "Bo"}),
		"records.update":   list("person", person.ID, map[string]any{"firstName": "Bo"}),
		"records.delete":   list("person", spare.ID),
		"schema.access":    list(),
		"schema.get":       list("person"),
		"schema.linksTo":   list("person"),
		"store.get":        list("k"),
		"store.getShared":  list("k"),
		"store.set":        list("new", 1),
		"connections.get":  list("pay"),
		"http.fetch":       list("https://example.com/me", map[string]any{"connection": "pay"}),
		"files.list":       list("person", person.ID),
		"files.open":       list(kept.Attachment.FileID),
		"files.create":     list(map[string]any{"filename": "b.txt", "content": "hi"}),
		"files.read":       list("1", map[string]any{}),
		"files.append":     list("1", " there", ""),
		"files.close":      list("1"),
		"files.attach":     list("person", person.ID, "1"),
		"email.matchReply": list(map[string]any{"text": "mf-" + strings.Repeat("a", 32), "from": "x@example.org"}),
		"email.send": list(map[string]any{"to": "x@example.org", "subject": "Hi", "body": "Hello", "object": "person",
			"recordId": person.ID}),
	}
	// Each run starts with a file open, as a webhook's may.
	holding := func(r *Runner) map[string]jsvm.Host {
		open := r.newHeld()
		if _, err := open.add(ctx, &heldFile{name: "c.txt", data: []byte("held"), size: 4}); err != nil {
			return map[string]jsvm.Host{}
		}
		return r.hostsHolding(l, Caller(l), readWrite, nil, open)
	}
	hosts := holding(f.runner)
	narrow := f.runner.connectionHosts(l, "pay")
	snapshot := dbtest.Take(t, f.d)
	for name := range hosts {
		if name == "records.deletable" {
			continue // takes nothing and reads only what is loaded
		}
		if _, tested := good[name]; !tested {
			t.Errorf("%s is not tested", name)
		}
	}
	for name, args := range good {
		for _, bad := range []string{`{}`, `[[],[],[],[]]`} {
			if name == "schema.access" && bad != `{}` {
				continue // takes nothing, so extra arguments do no harm
			}
			if _, err := hosts[name](ctx, json.RawMessage(bad)); err == nil {
				t.Errorf("%s took %s", name, bad)
			}
			if narrow[name] != nil {
				if _, err := narrow[name](ctx, json.RawMessage(bad)); err == nil {
					t.Errorf("%s of a connection took %s", name, bad)
				}
			}
		}
		snapshot.SweepNew(t, dbtest.SweepOptions{Name: name}, func(d *db.DB) dbtest.Outcome {
			host := holding(f.on(d))[name]
			if host == nil {
				return dbtest.Outcome{Failed: true}
			}
			_, err := host(ctx, args)
			return dbtest.Outcome{Failed: err != nil}
		})
	}
	f.runner.QueueEmail = func(context.Context, *email.Message) error { return errors.New("the queue is full") }
	for what, call := range map[string]struct {
		host string
		args json.RawMessage
	}{
		"finding a secret":       {"records.find", list("secret")},
		"reading a secret":       {"records.get", list("secret", person.ID)},
		"making a secret":        {"records.create", list("secret", map[string]any{})},
		"deleting a secret":      {"records.delete", list("secret", person.ID)},
		"changing a secret":      {"records.update", list("secret", person.ID, map[string]any{})},
		"mail about a secret":    {"email.send", list(map[string]any{"to": "x@example.org", "subject": "Hi", "body": "Hello", "object": "secret", "recordId": person.ID})},
		"mail about nothing":     {"email.send", list(map[string]any{"to": "x@example.org", "subject": "Hi", "body": "Hello", "object": "person", "recordId": adminID})},
		"mail to nobody":         {"email.send", list(map[string]any{"subject": "Hi", "body": "Hello"})},
		"mail that isn't queued": {"email.send", good["email.send"]},
		"an unknown connection":  {"connections.get", list("nope")},
		"its keys":               {"http.fetch", list("https://example.com", map[string]any{"connection": "nope"})},
		"its keys elsewhere":     {"http.fetch", list("https://example.net", map[string]any{"connection": "pay"})},
		"another site":           {"http.fetch", list("https://example.net")},
		"an odd method":          {"http.fetch", list("https://example.com", map[string]any{"method": "BREW"})},
	} {
		if _, err := f.runner.hosts(l, Caller(l), readWrite, nil)[call.host](ctx, call.args); err == nil {
			t.Errorf("%s was allowed", what)
		}
	}
}

func TestASiteThatStopsAnsweringIsAnError(t *testing.T) {
	ctx := context.Background()
	f, l := everything(t)
	fetch := func(options map[string]any) error {
		raw, _ := json.Marshal([]any{"https://example.com/", options})
		_, err := f.runner.hosts(l, Caller(l), readWrite, nil)["http.fetch"](ctx, raw)
		return err
	}
	cut := fakeServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.Write([]byte("short"))
	})
	gone := fakeServer(t, func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })
	f.runner.HTTP, f.runner.tokens = gone, nil
	oauth := l.Manifest.Connections[0]
	oauth.Auth = plugins.ConnectionAuth{Kind: plugins.AuthOAuth2, TokenURL: "https://example.com/token", Username: "key", Password: "key"}
	c, err := f.runner.Connections().Find(ctx, "all", "pay")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.runner.fetchConnected(ctx, oauth, c, "https://example.com/", fetchOptions{}); err == nil {
		t.Error("asked without a token")
	}
	for name, client := range map[string]*http.Client{"cut short": cut, "dropped": gone} {
		for _, options := range []map[string]any{{}, {"connection": "pay"}} {
			f.runner.HTTP, f.runner.tokens = client, nil
			if fetch(options) == nil {
				t.Errorf("%s: %v was taken as an answer", name, options)
			}
		}
	}
}

// Two servers starting at once settle on one value: the second to claim it
// is told so and changes nothing.
func TestOnlyOneServerClaimsAValue(t *testing.T) {
	ctx := context.Background()
	f, _ := everything(t)
	claim := func(old, new string) bool {
		t.Helper()
		var from json.RawMessage
		if old != "" {
			from = json.RawMessage(old)
		}
		ok, err := f.runner.claimState(ctx, "all", "x", from, json.RawMessage(new))
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !claim("", "1") || claim("", "2") || !claim("1", "3") || claim("1", "4") {
		t.Error("two servers claimed the same value")
	}
	if got, err := f.runner.state(ctx, "all", "x"); err != nil || string(got) != "3" {
		t.Errorf("kept %s, %v", got, err)
	}
}

func TestSavesStopWhenAPluginsCheckIsOdd(t *testing.T) {
	ctx := context.Background()
	f, _ := everything(t)
	if _, err := f.admin.Create(ctx, f.person, meta.Data{"firstName": "seven"}, nil); err == nil {
		t.Error("saved past a check that answered 7")
	}
}

// Events the database interrupts are delivered by the next run.
func TestInterruptedEventsAreDeliveredLater(t *testing.T) {
	ctx := context.Background()
	f, _ := everything(t)
	work := func(d *db.DB) dbtest.Outcome { return dbtest.Outcome{Failed: f.on(d).Events(ctx) != nil} }
	finish := func(d *db.DB) string {
		if err := f.on(d).Events(ctx); err != nil {
			return err.Error()
		}
		var cursor int
		var last int
		if err := d.Read.QueryRow(`SELECT value FROM plugin_state WHERE plugin_id = 'all' AND key = $1`, cursorKey).Scan(&cursor); err != nil {
			return err.Error()
		}
		if err := d.Read.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM events`).Scan(&last); err != nil || cursor < last {
			return "events are still waiting"
		}
		return ""
	}
	if _, err := f.d.Write.Exec(`DELETE FROM plugin_state WHERE key = $1`, cursorKey); err != nil {
		t.Fatal(err)
	}
	options := dbtest.SweepOptions{Name: "the first look at events", Finish: finish, MaySwallow: []string{"plugin_logs"}}
	dbtest.Take(t, f.d).SweepNew(t, options, work)
	if err := f.runner.Events(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := f.admin.Create(ctx, f.person, meta.Data{"firstName": "Ada"}, nil); err != nil {
		t.Fatal(err)
	}
	options.Name = "delivering events"
	dbtest.Take(t, f.d).SweepNew(t, options, work)
	if err := f.runner.setState(ctx, "all", cursorKey, json.RawMessage(`"x"`), "", 0); err != nil {
		t.Fatal(err)
	}
	if err := f.runner.Events(ctx); err == nil {
		t.Error("delivered from a place that isn't a number")
	}
}

func TestScreensAndEndpointsThatFail(t *testing.T) {
	ctx := context.Background()
	f, l := everything(t)
	admin := &auth.Context{UserID: adminID, Name: "Admin", IsAdmin: true}
	staff := &auth.Context{UserID: adminID, Name: "Staff", ProfileID: new(string)}
	if err := f.runner.SetScreenProfiles(ctx, "all", "team", []string{""}); err != nil {
		t.Fatal(err)
	}
	if err := f.runner.SetEndpoint(ctx, "all", l.Manifest.Endpoints[0], true); err != nil {
		t.Fatal(err)
	}
	open := func(r *Runner) error { _, err := r.Screen(ctx, staff, "all", "team", ScreenRequest{}); return err }
	for _, c := range []*cipher.Cipher{testCipher, {}} {
		f.runner.Cipher = c
		snapshot := dbtest.Take(t, f.d)
		for name, work := range map[string]func(r *Runner) error{
			"a screen":    open,
			"screens":     func(r *Runner) error { _, err := r.ScreenLinks(ctx, staff); return err },
			"an endpoint": func(r *Runner) error { _, _, err := r.OpenEndpoint(ctx, "all", "good"); return err },
			"an endpoint's switch": func(r *Runner) error {
				return r.SetEndpoint(ctx, "all", l.Manifest.Endpoints[1], true)
			},
			"a screen's profiles": func(r *Runner) error { return r.SetScreenProfiles(ctx, "all", "team", nil) },
		} {
			// The key a screen's state is signed with is made once and kept.
			snapshot.SweepNew(t, dbtest.SweepOptions{Name: name, MayKeep: []string{"plugin_state"}, MaySwallow: []string{"plugin_logs"}},
				func(d *db.DB) dbtest.Outcome { return dbtest.Outcome{Failed: work(f.on(d)) != nil} })
		}
	}
	f.runner.Cipher = testCipher
	if err := f.runner.SetScreenProfiles(ctx, "all", "nope", nil); err == nil {
		t.Error("narrowed a screen that isn't there")
	}
	act := func(handler string) error {
		_, err := f.runner.Screen(ctx, admin, "all", "admin", ScreenRequest{Event: &ScreenEvent{Handler: handler}})
		return err
	}
	for _, handler := range []string{"fails", "junk", "missing"} {
		if act(handler) == nil {
			t.Errorf("the handler %s worked", handler)
		}
	}
	for _, kept := range []string{`7`, `"not hex"`} {
		r := f.on(f.d)
		r.Cipher = &cipher.Cipher{}
		if err := r.setState(ctx, screenOwner, screenKey, json.RawMessage(kept), "", 0); err != nil {
			t.Fatal(err)
		}
		if open(r) == nil {
			t.Errorf("signed with %s", kept)
		}
	}
	e := &l.Manifest.Endpoints[1]
	if _, err := f.runner.Endpoint(ctx, l, e, admin, EndpointRequest{Method: "GET"}); err == nil {
		t.Error("an endpoint's odd answer was passed on")
	}
	if err := f.runner.setState(ctx, "all", plugins.EndpointKeys+"odd", json.RawMessage(`7`), "", 0); err != nil {
		t.Fatal(err)
	}
	if on, err := f.runner.EndpointOn(ctx, "all", *e); err == nil || on {
		t.Error("an endpoint with a damaged switch is on")
	}
	stopped, cancel := context.WithCancel(ctx)
	cancel()
	for range maxTokenCalls {
		done, err := f.runner.takeTurn(ctx, false)
		if err != nil {
			t.Fatal(err)
		}
		defer done()
	}
	if _, err := f.runner.Endpoint(stopped, l, e, admin, EndpointRequest{Method: "GET"}); err == nil {
		t.Error("answered a caller who had gone, past the limit")
	}
}

func TestPaymentsThatCannotBeCheckedAreReported(t *testing.T) {
	ctx := context.Background()
	f, p, c := paymentSetup(t)
	if _, err := f.runner.StartPayment(ctx, PaymentStart{PluginID: "nope"}); err == nil {
		t.Error("started a payment with a plugin that isn't there")
	}
	a, err := start(t, f, "25")
	if err != nil {
		t.Fatal(err)
	}
	p.set("completed", "25.00")
	dbtest.Take(t, f.d).SweepNew(t, dbtest.SweepOptions{Name: "checking one payment",
		MaySwallow: []string{"plugin_logs", "FROM plugin_connections"},
		Finish: func(d *db.DB) string {
			r := f.on(d)
			again, err := r.Actions().Get(ctx, a.ID)
			if err == nil {
				err = r.CheckPayment(ctx, again, "check")
			}
			if err != nil || again.Status != actions.Completed {
				return "the payment is not marked paid"
			}
			return ""
		}}, func(d *db.DB) dbtest.Outcome {
		copied := *a
		return dbtest.Outcome{Failed: f.on(d).CheckPayment(ctx, &copied, "check") != nil}
	})
	// A payment whose plugin was removed waits, and expires in the end.
	orphan := *a
	orphan.PluginID = "gone"
	if err := f.runner.CheckPayment(ctx, &orphan, "check"); err != nil || orphan.Status != actions.Pending {
		t.Errorf("before its time: %s, %v", orphan.Status, err)
	}
	past := time.Now().Add(-time.Minute)
	orphan.ExpiresAt = &past
	if err := f.runner.CheckPayment(ctx, &orphan, "check"); err != nil || orphan.Status != actions.Expired {
		t.Errorf("after its time: %s, %v", orphan.Status, err)
	}
	// A webhook whose plugin answers something else.
	odd := strings.Replace(paymentLogic, "return { externalIds: [JSON.parse(call.body).order] }", "return 7", 1)
	bundle, err := plugins.Bundle(map[string][]byte{"logic/index.ts": []byte(odd)}, "logic/index.ts")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.d.Write.Exec(`UPDATE plugins SET logic = $1`, bundle); err != nil {
		t.Fatal(err)
	}
	if err := f.on(f.d).Webhook(ctx, "shop", "pay", c.WebhookToken(), http.Header{}, `{}`); err == nil {
		t.Error("took 7 as the payments to check")
	}
}
