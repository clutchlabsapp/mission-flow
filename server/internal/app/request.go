package app

import (
	"net"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// firstForwarded is the first value of a comma-separated forwarding header.
func firstForwarded(r *http.Request, header string) string {
	first, _, _ := strings.Cut(r.Header.Get(header), ",")
	return strings.TrimSpace(first)
}

// proxies is how many proxies a request came through that are trusted to say
// so. None on the server's own HTTPS: browsers reach that directly, so any
// forwarding header there is the visitor's own.
func (a *App) proxies(r *http.Request) int {
	if r.TLS != nil {
		return 0
	}
	return a.Config.TrustedProxies
}

// ClientIP is the caller's address. X-Forwarded-For is believed only when
// TRUSTED_PROXY says a proxy sets it: anyone can send that header, and the
// server may be reached directly. Each proxy adds the address it was called
// from to the end, so only as many as there are proxies are theirs. Anything
// before those came with the request, and may be made up.
func (a *App) ClientIP(r *http.Request) string {
	if proxies := a.proxies(r); proxies > 0 {
		// Some proxies add a header of their own rather than to the one there.
		hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if forwarded := strings.TrimSpace(hops[max(len(hops)-proxies, 0)]); forwarded != "" {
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
// On the server's own HTTPS, yes. Otherwise TLS ends at a proxy in front, so
// the answer comes from X-Forwarded-Proto, when a proxy is trusted to set it.
// SESSION_COOKIE_SECURE overrides that; with neither, production says yes.
// Wrong either way fails quietly: too eager and sign-in breaks on plain HTTP,
// too lax and the cookie travels unencrypted.
func (a *App) BrowserIsOnHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	if a.Config.SessionCookieSecure != nil {
		return *a.Config.SessionCookieSecure
	}
	if a.proxies(r) > 0 {
		if proto := firstForwarded(r, "X-Forwarded-Proto"); proto != "" {
			return strings.EqualFold(proto, "https")
		}
	}
	return a.Config.Production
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
