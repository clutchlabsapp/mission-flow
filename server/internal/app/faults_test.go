package app

import (
	"bytes"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/jobs"
)

// Every request the tests here make is also tried with the database failing:
// serve answers it, then replays it on copies of the database as it was
// before, failing each database call in turn. See dbtest.Sweep.

// swept is each kind of request already replayed, by its route, who asked
// and how it went, so a request made by many tests is replayed once.
var swept = map[string]bool{}

// holdReplays is for a test whose stand-ins count what they are asked.
var holdReplays bool

// aroundReplays, when a test sets it, notes what its stand-ins remember and
// returns a function that puts it back after a request's replays.
var aroundReplays func() (restore func())

// bestEffort is what any request may carry on without: an audit entry,
// whose failure is logged instead; indexes, which only make searches
// faster; clearing out expired sessions, which are refused anyway; and what
// a plugin logged, whose loss is in the server's log.
var bestEffort = []string{"plugin_logs", "DELETE FROM user_sessions WHERE expires_at", "INTO audit_log", "CREATE INDEX", "DROP INDEX", "FROM sqlite_master"}

// mayLog is what a request may log and carry on without, once the thing it
// was asked to do is saved.
var mayLog = []string{
	"form confirmation not sent", "form confirmation not queued", "form confirmation's PDF not made",
	"payment's form not found", "payment check on return failed",
}

// mayCarryOn is what one route may carry on without, and why.
var mayCarryOn = map[string][]string{
	// Emailing administrators comes after the change it reports.
	"DELETE /api/admin/plugins/{id}/connections/{connection}": {"FROM email_accounts", "FROM users", "INTO email_messages"},
	"PUT /api/admin/plugins/{id}/connections/{connection}":    {"FROM users", "INTO email_messages"},
	"PUT /api/admin/plugins/_sso/connections/{connection}":    {"FROM users", "INTO email_messages"},
	"DELETE /api/admin/plugins/_sso/connections/{connection}": {"FROM email_accounts", "FROM users", "INTO email_messages"},
	// So does the email about a payment, which is looked up by its form. The
	// keys: the replays share a payment service that has already refunded, and
	// asking it settles a refund that seemed to fail.
	"POST /api/entry-forms/{id}/entries/{entry}/payments/{action}/refund": {"FROM forms", "FROM plugin_connections"},
	// Someone coming back from paying is sent on to their form. What the
	// return couldn't check or send, the scheduled check does or the log says.
	"GET /api/forms/{slug}/payments/{action}/return": {""},
	// A damaged copy of a release is as good as none: the next check gets it
	// again.
	"GET /api/admin/plugin-updates":         {"SELECT value FROM plugin_state"},
	"POST /api/admin/plugins/check-updates": {"SELECT value FROM plugin_state"},
	// Each row's failure is in the result.
	"POST /api/admin/import/{object}/run": {""},
	// One damaged entry is listed without its details, not the whole log lost.
	"GET /api/admin/audit":    {"FROM audit_log a"},
	"GET /api/admin/overview": {"FROM audit_log a"},
	// A secret under the old key still opens, and moves at the next sign-in.
	"POST /api/auth/mfa/verify": {"SET mfa_secret"},
	// A saved catalog that can't be read is downloaded again.
	"GET /api/admin/plugin-catalog": {"SELECT value FROM plugin_state"},
}

// mayKeep is what a failed request may still change.
var mayKeep = map[string][]string{
	// The downloaded catalog is kept however the rest goes.
	"GET /api/admin/plugin-catalog": {"plugin_state"},
	// So is each release found.
	"POST /api/admin/plugins/check-updates": {"plugin_state"},
	// The two-step code is used up.
	"PUT /api/admin/plugins/{id}/connections/{connection}": {"users"},
	"PUT /api/admin/plugins/_sso/connections/{connection}": {"users"},
	// The account a single sign-on made or brought up to date stays when the
	// session can't start: signing in again finds it as it is.
	"GET /api/auth/sso/{provider}/callback": {"users", "audit_log"},
	// The money has gone back, whatever happens next.
	"POST /api/entry-forms/{id}/entries/{entry}/payments/{action}/refund": {"plugin_actions", "audit_log"},
}

// serve answers a request as the caller in its context.
func serve(t *testing.T, a *App, r *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	return replay(t, a, r, func(a *App) http.Handler { return a.router() })
}

// outer is the whole server, which works out who is asking from the
// request's cookie or token.
func outer(t *testing.T, a *App) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := replay(t, a, r, (*App).Handler)
		maps.Copy(w.Header(), got.Header())
		w.WriteHeader(got.Code)
		_, _ = w.Write(got.Body.Bytes())
	})
}

func replay(t *testing.T, a *App, r *http.Request, handler func(a *App) http.Handler) *httptest.ResponseRecorder {
	t.Helper()
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
	}
	send := func(a *App, r *http.Request, body []byte) (*httptest.ResponseRecorder, string) {
		again := r.Clone(r.Context())
		again.Body = io.NopCloser(bytes.NewReader(body))
		w := httptest.NewRecorder()
		handler(a).ServeHTTP(w, again)
		if again.Pattern == "" {
			return w, r.Method + " " + r.URL.Path
		}
		return w, again.Pattern
	}
	kind := "nobody"
	if len(r.Cookies()) > 0 || r.Header.Get("Authorization") != "" {
		kind = "someone signed in"
	}
	if caller := auth.From(r); caller != nil {
		kind = map[bool]string{true: "administrator", false: "user"}[caller.IsAdmin]
	}
	before := dbtest.Take(t, a.DB)
	w, route := send(a, r, body)
	if holdReplays || w.Code >= 500 || strings.Contains(w.Body.String(), `"isError":true`) {
		return w
	}
	if w.Code == http.StatusTooManyRequests {
		// Attempts are counted in memory, which a replay starts afresh.
		return w
	}
	if w.Code >= 400 {
		refused(t, a, before, route+" as "+kind, func(d *db.DB, log io.Writer) *httptest.ResponseRecorder {
			got, _ := send(a.onDatabase(d, log), r, body)
			return got
		}, mayCarryOn[route])
		return w
	}
	first := !swept[route+" "+kind]
	swept[route+" "+kind] = true
	options := dbtest.SweepOptions{Name: route + " as " + kind, MaySwallow: append(bestEffort, mayCarryOn[route]...),
		Parallel: true, MayKeep: append([]string{"plugin_logs"}, mayKeep[route]...)}
	if r.Header.Get("Authorization") != "" {
		// When the token was last used is saved before the request runs.
		options.MayKeep = append(options.MayKeep, "api_tokens")
	}
	work := func(d *db.DB) dbtest.Outcome {
		log := &lockedBuffer{}
		got, _ := send(a.onDatabase(d, log), r, body)
		said := got.Body.String()
		outcome := dbtest.Outcome{
			// A plugin's endpoint may answer that its own work failed.
			Failed: got.Code >= 400 || strings.Contains(said, `"isError":true`),
			Partly: strings.Contains(said, "Your entry was saved, but"),
			Noted: slices.ContainsFunc(mayLog, func(message string) bool {
				return strings.Contains(log.String(), message)
			}),
		}
		switch {
		case strings.Contains(log.String(), "msg=panic"):
			outcome.Problem = "it panicked: " + log.String()
		case got.Code >= 400 && got.Code < 500:
			outcome.Problem = "answered " + http.StatusText(got.Code) + ", as if the caller were at fault: " + got.Body.String()
		}
		return outcome
	}
	if aroundReplays != nil {
		defer aroundReplays()()
	}
	if first {
		refuses(t, a, before, options, route, r, body, send)
		before.Sweep(t, options, work)
	} else {
		before.SweepNew(t, options, work)
	}
	return w
}

// refused replays a request that is turned down: with the database failing,
// the answer is that the server failed, not that the caller was wrong.
func refused(t *testing.T, a *App, before *dbtest.Snapshot, name string, send func(d *db.DB, log io.Writer) *httptest.ResponseRecorder, allowed []string) {
	t.Helper()
	if aroundReplays != nil {
		defer aroundReplays()()
	}
	before.SweepNew(t, dbtest.SweepOptions{Name: name + ", refused",
		// A refusal undoes its own part of a save, then the whole.
		MaySwallow: append(append([]string{"SAVEPOINT nested"}, bestEffort...), allowed...), Parallel: true,
		// When a token was last used, and the check the key is told by.
		MayKeep: []string{"plugin_logs", "api_tokens", "settings"}}, func(d *db.DB) dbtest.Outcome {
		log := &lockedBuffer{}
		got := send(d, log)
		outcome := dbtest.Outcome{Failed: got.Code >= 500}
		if strings.Contains(log.String(), "msg=panic") {
			outcome.Problem = "it panicked: " + log.String()
		} else if got.Code < 400 {
			outcome.Problem = "it was accepted: " + got.Body.String()
		}
		return outcome
	})
}

// lockedBuffer is a log that background work may write to as well.
type lockedBuffer struct {
	mu   sync.Mutex
	text bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.String()
}

var anID = regexp.MustCompile(`[0-9A-Fa-f]{8}(-[0-9A-Fa-f]{4}){3}-[0-9A-Fa-f]{12}`)

type sender func(a *App, r *http.Request, body []byte) (*httptest.ResponseRecorder, string)

// refuses sends a request that worked again with something wrong with it:
// a broken body, ids that name nothing, or someone without permission. Each
// must be turned down as the caller's mistake, never a server error, and
// change nothing.
func refuses(t *testing.T, a *App, before *dbtest.Snapshot, options dbtest.SweepOptions, route string,
	r *http.Request, body []byte, send sender) {
	t.Helper()
	name := options.Name
	try := func(what string, must bool, r *http.Request, body []byte) {
		t.Helper()
		options.Name = name + ", " + what
		before.Refuses(t, options, func(d *db.DB) dbtest.Outcome {
			log := &lockedBuffer{}
			got, _ := send(a.onDatabase(d, log), r, body)
			outcome := dbtest.Outcome{Failed: got.Code >= 400}
			if got.Code >= 500 || strings.Contains(log.String(), "msg=panic") {
				outcome.Problem = "answered " + got.Body.String() + log.String()
			} else if must && !outcome.Failed {
				outcome.Problem = "was accepted: " + got.Body.String()
			}
			return outcome
		})
	}
	if len(body) > 0 {
		// Reading and deleting take no body, so one sent is not looked at.
		reads := r.Method != http.MethodGet && r.Method != http.MethodDelete && !mayIgnoreBody[route]
		try("broken body", reads, r, body[:len(body)-1])
		try("body of another type", false, r, []byte("[7]"))
	}
	if r.Method != http.MethodGet {
		try("no body", false, r, nil)
	}
	for _, at := range anID.FindAllStringIndex(r.URL.Path, -1) {
		for what, id := range map[string]string{"unknown id": "00000000-0000-4000-8000-000000000001", "nonsense id": "nonsense"} {
			other := r.Clone(r.Context())
			other.URL.Path = r.URL.Path[:at[0]] + id + r.URL.Path[at[1]:]
			try(what, false, other, body)
		}
	}
	signedOut := r.Clone(auth.With(r, nil).Context())
	signedOut.Header.Del("Cookie")
	signedOut.Header.Del("Authorization")
	try("signed out", false, signedOut, body)
	if auth.From(r) != nil {
		try("someone with no permissions", false, auth.With(r, &auth.Context{UserID: "00000000-0000-4000-8000-000000000002", Name: "Nobody"}), body)
	}
}

// mayIgnoreBody is routes that don't read what they are sent.
var mayIgnoreBody = map[string]bool{
	"POST /api/admin/recycle-bin/{id}/restore": true,
	"POST /api/views/{id}/exported":            true,
	"POST /api/admin/plugins/check-updates":    true,
}

// onDatabase is the same app over another database, with its own memory.
func (a *App) onDatabase(d *db.DB, log io.Writer) *App {
	copied := New(a.Config, d, a.Cipher, slog.New(slog.NewTextHandler(log, nil)))
	copied.PluginSource, copied.FetchCatalog = a.PluginSource, a.FetchCatalog
	copied.HelpDocs, copied.FormGuard = a.HelpDocs, a.FormGuard
	copied.Plugins.HTTP = a.Plugins.HTTP
	// What is done after the answer has tests of its own.
	copied.Later = func(func()) {}
	if a.Jobs != nil {
		copied.Jobs = &jobs.Scheduler{DB: d, Log: copied.Log, Zone: a.Jobs.Zone, Sources: a.Jobs.Sources}
	}
	if a.SignIns != nil {
		copied.SignIns = &email.SignIns{Store: copied.emailStore(), Endpoint: a.SignIns.Endpoint}
	}
	return copied
}
