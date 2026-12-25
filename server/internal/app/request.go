package app

import (
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// firstForwarded is the first value of a comma-separated forwarding header.
func firstForwarded(r *http.Request, header string) string {
	first, _, _ := strings.Cut(r.Header.Get(header), ",")
	return strings.TrimSpace(first)
}

// ClientIP is the caller's address. X-Forwarded-For is believed only when
// TRUSTED_PROXY says a proxy sets it: anyone can send that header, and the
// server may be reached directly. Each proxy adds the address it was called
// from to the end, so only as many as there are proxies are theirs. Anything
// before those came with the request, and may be made up.
func (a *App) ClientIP(r *http.Request) string {
	if a.Config.TrustedProxies > 0 {
		// Some proxies add a header of their own rather than to the one there.
		hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if forwarded := strings.TrimSpace(hops[max(len(hops)-a.Config.TrustedProxies, 0)]); forwarded != "" {
			return forwarded
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// BrowserIsOnHTTPS decides whether the session cookie may be marked Secure.
// TLS ends at a proxy in front, so the answer comes from X-Forwarded-Proto,
// when a proxy is trusted to set it. SESSION_COOKIE_SECURE overrides; with
// neither, production says yes. Wrong either way fails quietly: too eager and
// sign-in breaks on plain HTTP, too lax and the cookie travels unencrypted.
func (a *App) BrowserIsOnHTTPS(r *http.Request) bool {
	if a.Config.SessionCookieSecure != nil {
		return *a.Config.SessionCookieSecure
	}
	if a.Config.TrustedProxies > 0 {
		if proto := firstForwarded(r, "X-Forwarded-Proto"); proto != "" {
			return strings.EqualFold(proto, "https")
		}
	}
	return a.Config.Production
}

// RequireHTTPS turns away a browser that a trusted proxy says came over plain
// HTTP, before anyone types a password there: reading a page sends it on to
// the same address on HTTPS. Anything else is refused rather than sent on,
// since what it carried has already crossed the network in the open.
//
// With no such header it can't tell, so requests pass: that is this computer
// itself, a health check, or a proxy that doesn't say. SESSION_COOKIE_SECURE,
// either way, means the operator has answered the question, so it is left
// alone too. The desktop app sets that, and never leaves the computer.
func (a *App) RequireHTTPS(next http.Handler) http.Handler {
	if a.Config.TrustedProxies == 0 || a.Config.SessionCookieSecure != nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.EqualFold(firstForwarded(r, "X-Forwarded-Proto"), "http") {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			a.API.WriteError(w, r, api.Fail(http.StatusForbidden, "Use HTTPS. This address doesn't accept plain HTTP."))
			return
		}
		// The port, if any, is plain HTTP's. Temporary, so that a browser
		// doesn't remember it if the proxy turns out to be set up wrongly.
		host := (&url.URL{Host: a.siteHost(r)}).Hostname()
		if strings.Contains(host, ":") {
			host = "[" + host + "]"
		}
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, "https://"+host+r.URL.RequestURI(), http.StatusTemporaryRedirect)
	})
}

// AuditOptions are the optional parts of an audit entry.
type AuditOptions struct {
	Target     string
	TargetID   string
	Detail     map[string]any
	ActorEmail string
}

// Audit records an administrative or security event against the caller. It
// never fails the action it describes; a failed write is logged instead.
// Actions taken with an API token name the token too, since the token and
// its user are revoked separately.
func (a *App) Audit(r *http.Request, action string, options AuditOptions) {
	entry := store.AuditEntry{Action: action, Detail: options.Detail}
	if options.Target != "" {
		entry.TargetType = &options.Target
	}
	if options.TargetID != "" {
		entry.TargetID = &options.TargetID
	}
	if options.ActorEmail != "" {
		entry.ActorEmail = &options.ActorEmail
	}
	if caller := auth.From(r); caller != nil {
		entry.ActorID, entry.ActorEmail = &caller.UserID, &caller.Email
		if caller.TokenID != nil {
			detail := map[string]any{}
			for key, value := range options.Detail {
				detail[key] = value
			}
			detail["viaApiToken"] = *caller.TokenID
			entry.Detail = detail
		}
	}
	ip := a.ClientIP(r)
	entry.IP = &ip
	// After the action is saved, so the log never lists one that was undone.
	a.DB.AfterCommit(func(d *db.DB) {
		if err := store.WriteAudit(r.Context(), d, entry); err != nil {
			a.Log.Warn("could not write audit entry", "action", action, "error", err)
		}
	})
}
