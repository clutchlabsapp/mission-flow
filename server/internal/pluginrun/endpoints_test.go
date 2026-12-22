package pluginrun

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

const endpointLogic = `import { records, store, http, email } from "mission-flow"
const attempt = (work: () => any) => { try { return work() } catch (e: any) { return "refused: " + e.message } }
const tries = () => ({
  people: attempt(() => records.find("person", {}).total),
  secrets: attempt(() => records.find("secret", {}).total),
  create: attempt(() => records.create("person", { firstName: "New" }).data.firstName),
  keep: attempt(() => { store.set("a", 1); return "kept" }),
  fetch: attempt(() => http.fetch("https://api.example.com/").status),
})
export const endpoints = {
  open: (request: any, context: any) => ({ body: { user: context.user, ...tries() } }),
  read: (request: any, context: any) => ({ body: { user: context.user?.name, ...tries() } }),
  write: (request: any, context: any) => ({ body: { user: context.user?.name, ...tries() } }),
  fails: () => { throw new Error("secret detail") },
}`

func endpointSetup(t *testing.T) *fixture {
	t.Helper()
	return setupWith(t, plugins.Manifest{Format: 1, ID: "grants", Name: "Grants", Version: "1.0.0",
		Permissions: []string{"records.write:person", "http:api.example.com"},
		Logic:       &plugins.Logic{Entry: "logic/index.ts"},
		Endpoints: []plugins.Endpoint{{ID: "open", Title: "Open", Access: plugins.AccessPublic}, {ID: "read", Title: "Read"},
			{ID: "write", Title: "Write", Write: true}, {ID: "fails", Title: "Fails", Access: plugins.AccessPublic}}}, endpointLogic)
}

func (f *fixture) ask(t *testing.T, id string, caller *auth.Context) (map[string]any, error) {
	t.Helper()
	ctx := context.Background()
	active, err := f.runner.Active(ctx)
	if err != nil {
		t.Fatal(err)
	}
	response, err := f.runner.Endpoint(ctx, active[0], active[0].Manifest.FindEndpoint(id), caller, EndpointRequest{Method: "GET"})
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(response.Body, &out); err != nil {
		t.Fatalf("%s: %v", response.Body, err)
	}
	return out, nil
}

func refused(v any) bool { s, ok := v.(string); return ok && strings.HasPrefix(s, "refused") }

func TestEndpointsDoOnlyWhatTheirCallerMay(t *testing.T) {
	f := endpointSetup(t)
	if _, err := f.admin.Create(t.Context(), f.person, meta.Data{"firstName": "Ada"}, nil); err != nil {
		t.Fatal(err)
	}
	admin := &auth.Context{UserID: adminID, Name: "Admin", IsAdmin: true}
	stranger := &auth.Context{UserID: adminID, Name: "Limited"}

	// Public: the plugin's own reading, no user, even when one calls.
	got, err := f.ask(t, "open", admin)
	if err != nil {
		t.Fatal(err)
	}
	if got["user"] != nil || got["people"] != 1.0 || !refused(got["secrets"]) || !refused(got["create"]) ||
		!refused(got["keep"]) || !refused(got["fetch"]) {
		t.Errorf("public = %v", got)
	}
	// A token's endpoint without write only reads, even for an administrator.
	if got, err = f.ask(t, "read", admin); err != nil {
		t.Fatal(err)
	}
	if got["user"] != "Admin" || got["people"] != 1.0 || !refused(got["create"]) || !refused(got["keep"]) || !refused(got["fetch"]) {
		t.Errorf("read = %v", got)
	}
	// With write it also creates, but still not past the plugin's permissions.
	if got, err = f.ask(t, "write", admin); err != nil {
		t.Fatal(err)
	}
	if got["create"] != "New" || got["keep"] != "kept" || !refused(got["secrets"]) || !refused(got["fetch"]) {
		t.Errorf("write = %v", got)
	}
	// Nor past the user's.
	if got, err = f.ask(t, "write", stranger); err != nil {
		t.Fatal(err)
	}
	if !refused(got["people"]) || !refused(got["create"]) {
		t.Errorf("a user with no access = %v", got)
	}
	if _, err = f.ask(t, "read", nil); err == nil {
		t.Error("a token endpoint ran without a caller")
	}

	// A failure tells the caller nothing, and the log everything.
	_, err = f.ask(t, "fails", nil)
	var abort api.Abort
	if !errors.As(err, &abort) || abort.Status != http.StatusBadGateway || strings.Contains(abort.Reason, "secret detail") {
		t.Errorf("a failure = %v", err)
	}
	f.runner.FlushLogs()
	logs, err := Logs(t.Context(), f.d, "grants", 10)
	if err != nil || len(logs) != 1 || logs[0].Message != "secret detail" {
		t.Errorf("logs = %+v, %v", logs, err)
	}
	calls, err := Calls(t.Context(), f.d, "grants", 10)
	if err != nil || len(calls) != 5 || calls[0].Hook != "fails" || calls[0].Level != "error" ||
		!strings.HasPrefix(calls[4].Message, "GET by Public: 200") {
		t.Errorf("calls = %+v, %v", calls, err)
	}
}

func TestEndpointAnswersAreChecked(t *testing.T) {
	for _, bad := range []string{`"text"`, `{"status": 302}`, `{"status": 99}`, `{"extra": 1}`,
		`{"headers": {"Set-Cookie": "a=b"}}`, `{"headers": {"location": "https://example.com"}}`,
		`{"headers": {"Content-Type": "text/html"}, "body": "<script>"}`,
		`{"headers": {"content-type": "text/javascript"}, "body": "x"}`,
		`{"body": "` + strings.Repeat("a", MaxEndpointResponse+1) + `"}`} {
		if _, err := readResponse(json.RawMessage(bad)); err == nil {
			t.Errorf("accepted %.60s", bad)
		}
	}
	for good, want := range map[string]string{
		`null`: "204  ", `{"status": 202}`: "202  ",
		`{"body": "hi"}`:     "200 text/plain; charset=utf-8 hi",
		`{"body": {"a": 1}}`: `200 application/json; charset=utf-8 {"a": 1}`,
		`{"headers": {"content-type": "text/calendar"}, "body": "BEGIN"}`: "200 text/calendar BEGIN",
	} {
		r, err := readResponse(json.RawMessage(good))
		if got := strings.Join([]string{jsonNumber(r.Status), r.Headers["Content-Type"], string(r.Body)}, " "); err != nil || got != want {
			t.Errorf("%s = %q, %v", good, got, err)
		}
	}
}

func jsonNumber(n int) string { out, _ := json.Marshal(n); return string(out) }

func TestAnEndpointThatChangesTurnsOff(t *testing.T) {
	f := endpointSetup(t)
	ctx := t.Context()
	e := plugins.Endpoint{ID: "read", Title: "Read"}
	on := func(e plugins.Endpoint) bool {
		t.Helper()
		on, err := f.runner.EndpointOn(ctx, "grants", e)
		if err != nil {
			t.Fatal(err)
		}
		return on
	}
	if on(e) {
		t.Error("an endpoint started on")
	}
	if err := f.runner.SetEndpoint(ctx, "grants", e, true); err != nil || !on(e) {
		t.Errorf("turned on = %v, %v", on(e), err)
	}
	public, writes := e, e
	public.Access, writes.Write = plugins.AccessPublic, true
	if on(public) || on(writes) {
		t.Error("an endpoint that became public or began to write stayed on")
	}
	if _, _, err := (plugins.Installer{DB: f.d}).Remove(ctx, "grants", false); err != nil {
		t.Fatal(err)
	}
	if on(e) {
		t.Error("removing the plugin left its endpoint on")
	}
}

func TestCallsAtOnceAreLimited(t *testing.T) {
	r := &Runner{}
	var done []func()
	for range maxPublicCalls {
		d, err := r.takeTurn(t.Context(), true)
		if err != nil {
			t.Fatal(err)
		}
		done = append(done, d)
	}
	if _, err := r.takeTurn(t.Context(), true); err == nil {
		t.Error("one call too many ran")
	}
	if _, err := r.takeTurn(t.Context(), false); err != nil {
		t.Error("public calls held up a token's")
	}
	done[0]()
	if _, err := r.takeTurn(t.Context(), true); err != nil {
		t.Error("a finished call kept its turn")
	}
}
