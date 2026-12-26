package serve

import (
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"time"

	"golang.org/x/crypto/acme/autocert"

	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/health"
	"github.com/clutchlabsapp/mission-flow/server/internal/startup"
)

// The ports HTTPS_DOMAIN uses. They are not settings: Let's Encrypt only
// checks a domain on these two. Tests replace them.
var (
	securePort   = 443
	redirectPort = health.RedirectPort
)

// domainName is a full ASCII domain, such as crm.example.org: no scheme, port
// or path, and not an IP address or a bare name such as localhost.
var domainName = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]([a-z0-9-]*[a-z0-9])$`)

// builtInHTTPS is HTTPS without a reverse proxy: a certificate from Let's
// Encrypt for one domain, renewed for as long as the server runs.
type builtInHTTPS struct {
	domain  string
	manager *autocert.Manager
}

// newHTTPS is the HTTPS the settings ask for, or nil without HTTPS_DOMAIN.
func newHTTPS(cfg config.Config) (*builtInHTTPS, error) {
	if cfg.HTTPSDomain == "" {
		return nil, nil
	}
	if !domainName.MatchString(cfg.HTTPSDomain) {
		return nil, startup.Error(fmt.Sprintf("HTTPS_DOMAIN is %q; it must be a full domain name and nothing else,"+
			" such as crm.example.org, with no https:// and no port. Let's Encrypt gives no certificates here for"+
			" IP addresses or for names such as localhost.", cfg.HTTPSDomain))
	}
	if err := keepsFiles(cfg.CertificatesDir); err != nil {
		return nil, startup.Error(fmt.Sprintf("Cannot save HTTPS certificates in %s: %v. Without them saved, every"+
			" restart asks Let's Encrypt for a new one, and it soon refuses. Let the user the app runs as write to"+
			" that folder.", cfg.CertificatesDir, err))
	}
	return &builtInHTTPS{domain: cfg.HTTPSDomain, manager: &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		Cache:      autocert.DirCache(cfg.CertificatesDir),
		HostPolicy: autocert.HostWhitelist(cfg.HTTPSDomain),
	}}, nil
}

// keepsFiles makes the folder, for this user only since it holds private
// keys, and checks it can be written to. autocert ignores a failed save.
func keepsFiles(folder string) error {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	probe, err := os.CreateTemp(folder, ".write-check-*")
	if err != nil {
		return err
	}
	probe.Close()
	return os.Remove(probe.Name())
}

// redirect answers port 80: Let's Encrypt's checks, the container's health
// check, and everyone else sent to the same page over HTTPS.
func (h *builtInHTTPS) redirect() http.Handler {
	return h.manager.HTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method != http.MethodGet && r.Method != http.MethodHead:
			// What it carried has already crossed the network unencrypted;
			// passing it on would hide that.
			http.Error(w, "Use HTTPS", http.StatusBadRequest)
		case r.URL.Path == "/health":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintln(w, `{"status":"ok"}`)
		default:
			http.Redirect(w, r, "https://"+h.domain+r.URL.RequestURI(), http.StatusFound)
		}
	}))
}

// fetch gets the certificate as the server starts, so that a domain set up
// wrong shows in the log now rather than when the first person visits.
func (h *builtInHTTPS) fetch(log *slog.Logger) {
	cert, err := h.manager.GetCertificate(&tls.ClientHelloInfo{
		ServerName: h.domain,
		// Asks for the kind of certificate today's browsers use.
		CipherSuites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256},
	})
	if err != nil {
		log.Error("could not get an HTTPS certificate: check that the domain points at this server and that"+
			" the internet can reach its ports 80 and 443; the next visit tries again", "domain", h.domain, "error", err)
		return
	}
	log.Info("HTTPS certificate ready", "domain", h.domain, "expires", cert.Leaf.NotAfter.Format(time.DateOnly))
}

// endpoint is a server and the port it already holds.
type endpoint struct {
	server *http.Server
	serve  func() error
}

// open takes the ports the app answers on: the one in options over plain
// HTTP, or, with secure, 443 for the app and 80 for the redirect.
func open(options Options, secure *builtInHTTPS, site http.Handler) ([]endpoint, error) {
	server := &http.Server{Handler: site, ReadHeaderTimeout: 10 * time.Second}
	if secure == nil {
		listener, err := listen(options.Hostname, options.Port)
		if err != nil {
			return nil, err
		}
		return []endpoint{{server, func() error { return server.Serve(listener) }}}, nil
	}
	encrypted, err := listen(options.Hostname, securePort)
	if err != nil {
		return nil, portNeeded(securePort, err)
	}
	plain, err := listen(options.Hostname, redirectPort)
	if err != nil {
		encrypted.Close()
		return nil, portNeeded(redirectPort, err)
	}
	server.TLSConfig = secure.manager.TLSConfig()
	// Strangers connect here directly, with no proxy to drop the idle ones.
	server.IdleTimeout = 2 * time.Minute
	redirect := &http.Server{Handler: secure.redirect(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: server.IdleTimeout}
	return []endpoint{
		{server, func() error { return server.ServeTLS(encrypted, "", "") }},
		{redirect, func() error { return redirect.Serve(plain) }},
	}, nil
}

func listen(hostname string, port int) (net.Listener, error) {
	return net.Listen("tcp", net.JoinHostPort(hostname, strconv.Itoa(port)))
}

func portNeeded(port int, err error) error {
	return startup.Error(fmt.Sprintf("Cannot use port %d, which HTTPS_DOMAIN needs: %v. Stop whatever else uses it,"+
		" or let this user open ports below 1024. If another web server has to keep it, unset HTTPS_DOMAIN and put"+
		" that server in front as a reverse proxy.", port, err))
}
