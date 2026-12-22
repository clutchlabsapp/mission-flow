package app

import (
	"bytes"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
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

// bestEffort is what any request may carry on without: an audit entry,
// whose failure is logged instead; indexes, which only make searches
// faster; and clearing out expired sessions, which are refused anyway.
var bestEffort = []string{"DELETE FROM user_sessions WHERE expires_at", "INTO audit_log", "CREATE INDEX", "DROP INDEX", "FROM sqlite_master"}

// mayCarryOn is what one route may carry on without, and why.
var mayCarryOn = map[string][]string{
	// Emailing administrators comes after the change it reports.
	"DELETE /api/admin/plugins/{id}/connections/{connection}": {"FROM email_accounts", "FROM users", "INTO email_messages"},
	"PUT /api/admin/plugins/{id}/connections/{connection}":    {"FROM users", "INTO email_messages"},
	// So does the email about a payment, which is looked up by its form. The
	// keys: the replays share a payment service that has already refunded, and
	// asking it settles a refund that seemed to fail.
	"POST /api/entry-forms/{id}/entries/{entry}/payments/{action}/refund": {"FROM forms", "FROM plugin_connections"},
	// Each row's failure is in the result.
	"POST /api/admin/import/{object}/run": {""},
}

// mayKeep is what a failed request may still change.
var mayKeep = map[string][]string{
	// The downloaded catalog is kept however the rest goes.
	"GET /api/admin/plugin-catalog": {"plugin_state"},
	// The two-step code is used up.
	"PUT /api/admin/plugins/{id}/connections/{connection}": {"users"},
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
	var route string
	send := func(a *App) *httptest.ResponseRecorder {
		again := r.Clone(r.Context())
		again.Body = io.NopCloser(bytes.NewReader(body))
		w := httptest.NewRecorder()
		handler(a).ServeHTTP(w, again)
		if route = again.Pattern; route == "" {
			route = r.Method + " " + r.URL.Path
		}
		return w
	}
	kind := "nobody"
	if len(r.Cookies()) > 0 || r.Header.Get("Authorization") != "" {
		kind = "someone signed in"
	}
	if caller := auth.From(r); caller != nil {
		kind = map[bool]string{true: "administrator", false: "user"}[caller.IsAdmin]
	}
	before := dbtest.Take(t, a.DB)
	w := send(a)
	if w.Code >= 300 || holdReplays || swept[route+" "+kind] {
		return w
	}
	swept[route+" "+kind] = true
	options := dbtest.SweepOptions{Name: route + " as " + kind, MaySwallow: append(bestEffort, mayCarryOn[route]...),
		MayKeep: append([]string{"plugin_logs"}, mayKeep[route]...)}
	before.Sweep(t, options, func(d *db.DB) dbtest.Outcome {
		log := &bytes.Buffer{}
		got := send(a.onDatabase(d, log))
		outcome := dbtest.Outcome{Failed: got.Code >= 400}
		switch {
		case strings.Contains(log.String(), "msg=panic"):
			outcome.Problem = "it panicked: " + log.String()
		case outcome.Failed && got.Code < 500:
			outcome.Problem = "answered " + http.StatusText(got.Code) + ", as if the caller were at fault: " + got.Body.String()
		}
		return outcome
	})
	return w
}

// onDatabase is the same app over another database, with its own memory.
func (a *App) onDatabase(d *db.DB, log io.Writer) *App {
	copied := New(a.Config, d, a.Cipher, slog.New(slog.NewTextHandler(log, nil)))
	copied.PluginSource, copied.FetchCatalog = a.PluginSource, a.FetchCatalog
	copied.HelpDocs = a.HelpDocs
	copied.Plugins.HTTP = a.Plugins.HTTP
	if a.Jobs != nil {
		copied.Jobs = &jobs.Scheduler{DB: d, Log: copied.Log, Zone: a.Jobs.Zone, Sources: a.Jobs.Sources}
	}
	if a.SignIns != nil {
		copied.SignIns = &email.SignIns{Store: copied.emailStore(), Endpoint: a.SignIns.Endpoint}
	}
	return copied
}
