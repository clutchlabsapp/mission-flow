package app

import (
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

// Handler is the whole server: CORS around everything, and the caller worked
// out for API routes only, so serving the web app's files touches no database.
func (a *App) Handler() http.Handler {
	router := a.router()
	authenticated := a.RefuseForged(a.Authenticate(router))
	return api.CORS(a.SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// /health is authenticated too, only to decide whether to show the
		// version: a check with no credentials touches no database.
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/health" {
			authenticated.ServeHTTP(w, r)
			return
		}
		router.ServeHTTP(w, r)
	})))
}

// RefuseForged turns away a change that a page on another site had someone's
// browser send, which would carry their cookies: another subdomain counts as
// the same site, so SameSite cookies alone don't stop it. Signing in and
// resetting a password are covered without a cookie too, so a page can't
// sign someone in to an account of its choosing.
//
// Whatever sends no cookie, such as an embedded form, an API token or a
// webhook, is let through, and so is anything that isn't a browser.
func (a *App) RefuseForged(next http.Handler) http.Handler {
	var origins http.CrossOriginProtection
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A page with no origin of its own, such as a plugin's public page
		// in its sandbox, never acts with anyone's cookie.
		if r.Header.Get("Cookie") != "" && r.Header.Get("Origin") == "null" {
			a.API.WriteError(w, r, api.Fail(http.StatusForbidden, "This came from a page on another site, so nothing was changed"))
			return
		}
		if r.Header.Get("Cookie") != "" || strings.HasPrefix(r.URL.Path, "/api/auth/") {
			// Older browsers say only which site the page was on, so that is
			// compared with the address the browser asked for.
			asked := *r
			asked.Host = a.siteHost(r)
			if origins.Check(&asked) != nil {
				a.API.WriteError(w, r, api.Fail(http.StatusForbidden, "This came from a page on another site, so nothing was changed"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// router is every route, without authentication or CORS around it.
func (a *App) router() *api.Router {
	router := api.NewRouter(a.API)
	// Anyone may ask whether the server is up; only people signed in learn
	// its version, which would otherwise tell an attacker which known bugs
	// to try.
	router.Handle("GET /health", func(r *http.Request) (any, error) {
		if auth.From(r) == nil {
			return map[string]string{"status": "ok"}, nil
		}
		return map[string]string{"status": "ok", "version": version.Number}, nil
	})
	a.authRoutes(router)
	a.mfaRoutes(router)
	a.passwordRoutes(router)
	a.metadataRoutes(router)
	a.recordRoutes(router)
	a.attachmentRoutes(router)
	a.commentRoutes(router)
	a.recycleBinRoutes(router)
	a.objectRoutes(router)
	a.layoutRoutes(router)
	a.userRoutes(router)
	a.groupRoutes(router)
	a.jobRoutes(router)
	a.connectionRoutes(router)
	a.signInRoutes(router)
	a.paymentRoutes(router)
	a.tokenRoutes(router)
	a.auditRoutes(router)
	a.overviewRoutes(router)
	a.supportRoutes(router)
	a.brandingRoutes(router)
	a.languageRoutes(router)
	a.importRoutes(router)
	a.formRoutes(router)
	a.formEntryRoutes(router)
	a.helpRoutes(router)
	a.viewRoutes(router)
	a.formViewRoutes(router)
	a.dashboardRoutes(router)
	a.homeRoutes(router)
	a.navRoutes(router)
	a.sidebarRoutes(router)
	a.eventRoutes(router)
	a.emailRoutes(router)
	a.pluginRoutes(router)
	a.endpointRoutes(router)
	a.sitePageRoutes(router)
	a.recordEmailRoutes(router)
	a.navigationRoutes(router)
	return router
}

// SecurityHeaders are set on every response before next runs, so a handler
// that serves stored content can tighten them (attachments add a sandbox
// policy) but none starts without them. The web app's own pages are served in
// front of Handler, so the server wraps those in this too.
//
//   - nosniff: a browser takes the declared type and never guesses HTML.
//   - frame-ancestors and X-Frame-Options: only the app may frame itself, so
//     another site cannot overlay the signed-in app to trick clicks.
//   - Referrer-Policy: record ids in the app's URLs stay off other sites.
//   - Strict-Transport-Security, on HTTPS only: the browser refuses to come
//     back over plain HTTP.
func (a *App) SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers := w.Header()
		headers.Set("X-Content-Type-Options", "nosniff")
		headers.Set("Content-Security-Policy", "frame-ancestors 'self'")
		headers.Set("X-Frame-Options", "SAMEORIGIN")
		headers.Set("Referrer-Policy", "same-origin")
		if a.BrowserIsOnHTTPS(r) {
			headers.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}
