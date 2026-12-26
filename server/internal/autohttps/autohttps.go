// Package autohttps is HTTPS without a reverse proxy: the server gets a
// certificate from Let's Encrypt for one domain, renews it, and answers on
// port 443, with port 80 sending people there. An administrator turns it on,
// moves it to another domain or turns it off while the server runs.
package autohttps

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
)

// State is how far HTTPS has got.
type State string

const (
	Off     State = "off"
	Getting State = "getting"
	Ready   State = "ready"
	Failed  State = "failed"
)

// Status is how HTTPS stands, for the Setup overview.
type Status struct {
	Domain string `json:"domain"`
	State  State  `json:"state"`
	// Problem is why it failed, in the words of whatever refused.
	Problem string `json:"problem,omitempty"`
	// Expires is when the certificate in use runs out, unless renewed.
	Expires *time.Time `json:"expires,omitempty"`
}

// Front answers HTTPS for the site once Use names a domain.
type Front struct {
	Site     http.Handler
	Hostname string
	// Folder keeps the certificates. Without them saved, every restart would
	// ask for a new one, and Let's Encrypt limits how many it gives.
	Folder string
	Log    *slog.Logger
	// SecurePort and RedirectPort are 443 and 80, the only ones Let's Encrypt
	// checks a domain on. Tests use others.
	SecurePort, RedirectPort int
	// Directory is where certificates come from; empty is Let's Encrypt.
	Directory string

	// changing lets one change happen at a time; mu guards what follows it.
	changing sync.Mutex
	mu       sync.Mutex
	current  *issuer
	status   Status
	open     []endpoint
}

// endpoint is a server and the port it holds.
type endpoint struct {
	server   *http.Server
	listener net.Listener
}

// New is a front that is off, on the ports Let's Encrypt needs.
func New(site http.Handler, hostname, folder string, log *slog.Logger) *Front {
	return &Front{Site: site, Hostname: hostname, Folder: folder, Log: log, SecurePort: 443, RedirectPort: 80,
		status: Status{State: Off}}
}

// domainName is a full ASCII domain, such as crm.example.org: not an IP
// address, nor a bare name such as localhost.
var domainName = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]([a-z0-9-]*[a-z0-9])$`)

// Domain is what someone typed as a domain name alone: they may well have
// pasted the whole address. Empty stays empty, for off.
func Domain(typed string) (string, error) {
	domain := strings.ToLower(strings.TrimSpace(typed))
	domain = strings.TrimPrefix(strings.TrimPrefix(domain, "https://"), "http://")
	domain = strings.TrimSuffix(strings.TrimSuffix(domain, "/"), ".")
	if domain != "" && (len(domain) > 253 || !domainName.MatchString(domain)) {
		return "", api.BadRequest("Enter a full domain name, such as crm.example.org, with no port. IP addresses and names such as localhost can't have a certificate here.")
	}
	return domain, nil
}

// Start is Use for a server starting up. What is in the way doesn't stop the
// server, which still answers on its own port, where it can be put right.
func (f *Front) Start(domain string) {
	if err := f.Use(domain); err != nil {
		f.Log.Error("HTTPS is not on", "domain", domain, "error", err)
		f.mu.Lock()
		f.status = Status{Domain: domain, State: Failed, Problem: err.Error()}
		f.mu.Unlock()
	}
}

// Use answers HTTPS for a domain, as Domain gives it, or with none stops. It
// returns once the ports are open; the certificate follows, and Status says
// how that goes. Using the same domain again tries again if it had failed.
// After an error everything is as it was.
func (f *Front) Use(domain string) error {
	f.changing.Lock()
	defer f.changing.Unlock()
	if domain == "" {
		f.stop()
		return nil
	}
	if now := f.Status(); now.Domain == domain && (now.State == Ready || now.State == Getting) {
		return nil
	}
	if err := keepsFiles(f.Folder); err != nil {
		return api.BadRequest("The server can't save certificates in its folder %s: %v", f.Folder, err)
	}
	f.mu.Lock()
	listening := f.open != nil
	f.mu.Unlock()
	if !listening {
		if err := f.listen(); err != nil {
			return err
		}
	}
	next := newIssuer(domain, f.Folder, f.Directory)
	f.mu.Lock()
	last := f.current
	f.current, f.status = next, Status{Domain: domain, State: Getting}
	f.mu.Unlock()
	last.retire()
	go f.fetch(next)
	return nil
}

// Status is how HTTPS stands.
func (f *Front) Status() Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}

// listen takes both ports and starts answering on them.
func (f *Front) listen() error {
	secure, err := f.port(f.SecurePort)
	if err != nil {
		return err
	}
	plain, err := f.port(f.RedirectPort)
	if err != nil {
		secure.Close()
		return err
	}
	// Strangers connect here directly, with no proxy to drop the slow and the
	// idle ones.
	server := func(handler http.Handler) *http.Server {
		return &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	}
	https, redirect := server(f.Site), server(http.HandlerFunc(f.redirect))
	https.TLSConfig = &tls.Config{GetCertificate: f.certificate, NextProtos: []string{"h2", "http/1.1", acme.ALPNProto}}
	f.mu.Lock()
	f.open = []endpoint{{https, secure}, {redirect, plain}}
	f.mu.Unlock()
	go f.answer(func() error { return https.ServeTLS(secure, "", "") })
	go f.answer(func() error { return redirect.Serve(plain) })
	return nil
}

func (f *Front) port(number int) (net.Listener, error) {
	listener, err := net.Listen("tcp", net.JoinHostPort(f.Hostname, strconv.Itoa(number)))
	if err != nil {
		return nil, api.BadRequest("The server can't use port %d: %v. Another web server may have it, or the app may not be allowed to open it.", number, err)
	}
	return listener, nil
}

func (f *Front) answer(serve func() error) {
	if err := serve(); !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
		f.Log.Error("HTTPS stopped answering", "error", err)
	}
}

// stop gives both ports back at once and lets requests under way finish: the
// one turning HTTPS off may have come over it.
func (f *Front) stop() {
	f.mu.Lock()
	last, open := f.current, f.open
	f.current, f.open, f.status = nil, nil, Status{State: Off}
	f.mu.Unlock()
	last.retire()
	for _, e := range open {
		e.listener.Close()
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			e.server.Shutdown(ctx)
		}()
	}
}

// Shutdown stops answering as the server ends, once requests under way are
// done or ctx is.
func (f *Front) Shutdown(ctx context.Context) {
	f.changing.Lock()
	defer f.changing.Unlock()
	f.mu.Lock()
	open := f.open
	f.open = nil
	f.mu.Unlock()
	for _, e := range open {
		e.server.Shutdown(ctx)
	}
}

func (f *Front) using() *issuer {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.current
}

// certificate is the one for a browser connecting, or for Let's Encrypt
// checking the domain.
func (f *Front) certificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	from := f.using()
	if from == nil {
		return nil, errors.New("HTTPS is off")
	}
	cert, err := from.manager.GetCertificate(hello)
	if err == nil && cert.Leaf != nil && !slices.Contains(hello.SupportedProtos, acme.ALPNProto) {
		// A visit tries again after a failure, and shows a renewal.
		f.settle(from, Status{Domain: from.domain, State: Ready, Expires: &cert.Leaf.NotAfter})
	}
	return cert, err
}

// settle records how a domain's certificate went, unless the domain has been
// changed since.
func (f *Front) settle(from *issuer, status Status) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.current == from {
		f.status = status
	}
}

// fetch gets the certificate without waiting for the first visit, so that a
// domain set up wrong shows at once.
func (f *Front) fetch(from *issuer) {
	cert, err := from.manager.GetCertificate(&tls.ClientHelloInfo{
		ServerName: from.domain,
		// Asks for the kind of certificate today's browsers use.
		CipherSuites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256},
	})
	if err != nil {
		f.Log.Error("could not get an HTTPS certificate: check that the domain points at this server and that"+
			" the internet can reach its ports 80 and 443", "domain", from.domain, "error", err)
		f.settle(from, Status{Domain: from.domain, State: Failed, Problem: err.Error()})
		return
	}
	f.Log.Info("HTTPS certificate ready", "domain", from.domain, "expires", cert.Leaf.NotAfter.Format(time.DateOnly))
	f.settle(from, Status{Domain: from.domain, State: Ready, Expires: &cert.Leaf.NotAfter})
}

// redirect answers port 80: Let's Encrypt's checks, and everyone else sent to
// the same page over HTTPS.
func (f *Front) redirect(w http.ResponseWriter, r *http.Request) {
	if from := f.using(); from != nil {
		from.plain.ServeHTTP(w, r)
		return
	}
	http.NotFound(w, r)
}

// issuer gets the certificates for one domain.
type issuer struct {
	domain  string
	manager *autocert.Manager
	plain   http.Handler
	retired atomic.Bool
}

func newIssuer(domain, folder, directory string) *issuer {
	i := &issuer{domain: domain}
	i.manager = &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		Cache:      autocert.DirCache(folder),
		HostPolicy: autocert.HostWhitelist(domain),
		Client:     &acme.Client{DirectoryURL: directory, HTTPClient: &http.Client{Transport: i}},
	}
	i.plain = i.manager.HTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			// What it carried has already crossed the network unencrypted;
			// passing it on would hide that.
			http.Error(w, "Use HTTPS", http.StatusBadRequest)
			return
		}
		http.Redirect(w, r, "https://"+domain+r.URL.RequestURI(), http.StatusFound)
	}))
	return i
}

// retire stops an issuer nothing uses any more from renewing: its timers
// can't be stopped, so its requests are.
func (i *issuer) retire() {
	if i != nil {
		i.retired.Store(true)
	}
}

func (i *issuer) RoundTrip(r *http.Request) (*http.Response, error) {
	if i.retired.Load() {
		return nil, fmt.Errorf("%s no longer has its own HTTPS here", i.domain)
	}
	return http.DefaultTransport.RoundTrip(r)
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
