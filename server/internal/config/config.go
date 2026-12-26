// Package config reads the settings the server takes from its environment.
package config

import (
	"strconv"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// DefaultCatalogURL is MissionFlow's own list of plugins.
const DefaultCatalogURL = "https://raw.githubusercontent.com/clutchlabsapp/mission-flow-plugins/main/plugins.yaml"

// Config is every setting, read once at startup.
type Config struct {
	DatabaseURL string
	// Production is --env production: it hides error detail and
	// marks the session cookie Secure unless told otherwise.
	Production bool
	// TrustedProxies is how many reverse proxies in front set X-Forwarded-For
	// and -Proto, so they may be believed. None by default; TRUSTED_PROXY=true
	// is one.
	TrustedProxies int
	// HTTPSDomain is HTTPS_DOMAIN: the app gets its own certificate for this
	// domain and answers on ports 443 and 80. Empty, it speaks plain HTTP.
	HTTPSDomain string
	// CertificatesDir is the folder those certificates are kept in. The image
	// sets it, to a folder in its data volume.
	CertificatesDir string
	SessionTTLDays  int
	// SessionCookieSecure overrides how the cookie's Secure flag is decided.
	SessionCookieSecure *bool
	// WebRoot is a folder of web app files to serve instead of the built-in
	// ones.
	WebRoot string
	// EventRetentionDays is how long the event feed keeps entries;
	// EventLagSeconds is how far behind now the feed reads, so that a slow
	// transaction cannot commit behind a consumer's cursor.
	EventRetentionDays int
	EventLagSeconds    float64
	// EmailLogOnly is EMAIL_DELIVERY=log: email is logged, marked sent, and
	// never handed to a provider, for trying MissionFlow out.
	EmailLogOnly bool
	// Desktop is the app on one computer, set by the desktop app itself: its
	// address works nowhere else, so emails carry no links to it.
	Desktop bool
	// FormsNeedSignIn is FORMS_NEED_SIGN_IN: forms are only for people
	// signed in, as in the desktop app, where nobody else can reach them.
	FormsNeedSignIn bool
	// PluginCatalogURL is where the list of plugins on offer is read from;
	// empty when PLUGIN_CATALOG_URL is "off".
	PluginCatalogURL string
}

// FromEnvironment reads the settings through getenv, usually os.Getenv.
func FromEnvironment(getenv func(string) string) Config {
	c := Config{
		DatabaseURL:        getenv("DATABASE_URL"),
		TrustedProxies:     proxies(getenv("TRUSTED_PROXY")),
		HTTPSDomain:        strings.TrimSuffix(strings.ToLower(strings.TrimSpace(getenv("HTTPS_DOMAIN"))), "."),
		CertificatesDir:    getenv("CERTIFICATES_DIR"),
		SessionTTLDays:     intOr(getenv("SESSION_TTL_DAYS"), 14),
		WebRoot:            getenv("WEB_ROOT"),
		EventRetentionDays: max(intOr(getenv("EVENT_RETENTION_DAYS"), 7), 1),
		EventLagSeconds:    max(floatOr(getenv("EVENT_LAG_SECONDS"), 5), 0),
		EmailLogOnly:       strings.EqualFold(getenv("EMAIL_DELIVERY"), "log"),
		FormsNeedSignIn:    IsTrue(getenv("FORMS_NEED_SIGN_IN")),
	}
	switch catalog := strings.TrimSpace(getenv("PLUGIN_CATALOG_URL")); {
	case catalog == "":
		c.PluginCatalogURL = DefaultCatalogURL
	case !strings.EqualFold(catalog, "off"):
		c.PluginCatalogURL = catalog
	}
	if c.CertificatesDir == "" {
		c.CertificatesDir = "certificates"
	}
	if c.HTTPSDomain != "" {
		// Browsers reach the app directly, so a forwarding header is always
		// a visitor's own, whatever TRUSTED_PROXY says.
		c.TrustedProxies = 0
	}
	if c.DatabaseURL == "" {
		c.DatabaseURL = db.DefaultURL
	}
	if secure := getenv("SESSION_COOKIE_SECURE"); secure != "" {
		value := IsTrue(secure)
		c.SessionCookieSecure = &value
	}
	return c
}

// IsTrue reads a yes-or-no setting: true, 1 and yes, in any case, are yes.
func IsTrue(value string) bool {
	switch strings.ToLower(value) {
	case "true", "1", "yes":
		return true
	}
	return false
}

// proxies reads TRUSTED_PROXY: true for one, or how many there are.
func proxies(value string) int {
	if IsTrue(value) {
		return 1
	}
	return max(intOr(value, 0), 0)
}

func intOr(value string, fallback int) int {
	if n, err := strconv.Atoi(value); err == nil {
		return n
	}
	return fallback
}

func floatOr(value string, fallback float64) float64 {
	if n, err := strconv.ParseFloat(value, 64); err == nil {
		return n
	}
	return fallback
}
