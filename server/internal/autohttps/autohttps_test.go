package autohttps

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const testDomain = "crm.example.org"

// saveCertificate puts a certificate for a domain where one from Let's
// Encrypt would be saved, so nothing has to be asked for.
func saveCertificate(t *testing.T, folder, domain string, trusted *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{domain},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(80 * 24 * time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	private, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	saved := append(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: private}),
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	if err := os.WriteFile(filepath.Join(folder, domain), saved, 0o600); err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	trusted.AddCert(leaf)
}

// newFront is a front on two free ports, where asking for a certificate
// fails at once.
func newFront(t *testing.T, log io.Writer) *Front {
	t.Helper()
	site := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "the site") })
	f := New(site, "127.0.0.1", t.TempDir(), slog.New(slog.NewTextHandler(log, nil)))
	f.Directory = "http://127.0.0.1:1/"
	for _, port := range []*int{&f.SecurePort, &f.RedirectPort} {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		*port = l.Addr().(*net.TCPAddr).Port
	}
	t.Cleanup(func() { f.Use("") })
	return f
}

// browser is a client for which every domain leads to the front, as its DNS
// record would, and that shows redirects rather than following them.
func browser(t *testing.T, f *Front, trusted *x509.CertPool) *http.Client {
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			ForceAttemptHTTP2: true,
			TLSClientConfig:   &tls.Config{RootCAs: trusted},
			DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
				port := f.RedirectPort
				if strings.HasSuffix(address, ":443") {
					port = f.SecurePort
				}
				return (&net.Dialer{}).DialContext(ctx, network, "127.0.0.1:"+strconv.Itoa(port))
			},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	t.Cleanup(client.CloseIdleConnections)
	return client
}

func waitFor(t *testing.T, f *Front, want State) Status {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if status := f.Status(); status.State == want {
			return status
		} else if time.Now().After(deadline) {
			t.Fatalf("still %+v, want %s", status, want)
		}
	}
}

func TestADomainIsTurnedOnMovedAndTurnedOff(t *testing.T) {
	f := newFront(t, io.Discard)
	trusted := x509.NewCertPool()
	saveCertificate(t, f.Folder, testDomain, trusted)
	saveCertificate(t, f.Folder, "new.example.org", trusted)
	client := browser(t, f, trusted)
	if f.Start(""); f.Status().State != Off {
		t.Errorf("with no domain: %+v", f.Status())
	}
	if err := f.Use(testDomain); err != nil {
		t.Fatal(err)
	}
	if status := waitFor(t, f, Ready); status.Domain != testDomain || status.Expires == nil {
		t.Errorf("%+v", status)
	}

	resp, err := client.Get("https://" + testDomain + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "the site" || resp.ProtoMajor != 2 {
		t.Errorf("over HTTPS: %s %q", resp.Proto, body)
	}
	resp, err = client.Get("http://" + testDomain + "/o/person?view=1")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "https://"+testDomain+"/o/person?view=1" {
		t.Errorf("redirected: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	resp, err = client.Post("http://"+testDomain+"/api/auth/login", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("a plain HTTP post got %d", resp.StatusCode)
	}

	if err := f.Use("new.example.org"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, f, Ready)
	client.CloseIdleConnections()
	if resp, err := client.Get("https://new.example.org/"); err != nil {
		t.Errorf("the new domain: %v", err)
	} else {
		resp.Body.Close()
	}
	if resp, err := client.Get("https://" + testDomain + "/"); err == nil {
		resp.Body.Close()
		t.Error("the old domain still answers")
	}

	if err := f.Use(""); err != nil || f.Status() != (Status{State: Off}) {
		t.Errorf("off: %v %+v", err, f.Status())
	}
	// The ports are free again at once, so it can be turned straight back on.
	if err := f.Use(testDomain); err != nil {
		t.Error(err)
	}
	waitFor(t, f, Ready)
	f.Shutdown(t.Context())
	if _, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(f.SecurePort))); err == nil {
		t.Error("it still answers after shutting down")
	}
}

func TestAFailedCertificateSaysWhyAndCanBeTriedAgain(t *testing.T) {
	var log bytes.Buffer
	f := newFront(t, &log)
	if err := f.Use(testDomain); err != nil {
		t.Fatal(err)
	}
	if status := waitFor(t, f, Failed); status.Domain != testDomain || !strings.Contains(status.Problem, "127.0.0.1:1") {
		t.Errorf("%+v", status)
	}
	if !strings.Contains(log.String(), "check that the domain points at this server") {
		t.Errorf("logged %s", log.String())
	}
	saveCertificate(t, f.Folder, testDomain, x509.NewCertPool())
	if err := f.Use(testDomain); err != nil {
		t.Fatal(err)
	}
	if status := waitFor(t, f, Ready); status.Problem != "" {
		t.Errorf("%+v", status)
	}
}

// Whichever of the two ports is taken, the message names it and the other
// one is let go. A server starting up shows the same message instead.
func TestAPortInUseIsNamed(t *testing.T) {
	f := newFront(t, io.Discard)
	for _, port := range []int{f.SecurePort, f.RedirectPort} {
		taken, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Use(testDomain); err == nil || !strings.Contains(err.Error(), "can't use port "+strconv.Itoa(port)) || f.Status().State != Off {
			t.Errorf("port %d: %v %+v", port, err, f.Status())
		}
		if f.Start(testDomain); f.Status().State != Failed || f.Status().Domain != testDomain || !strings.Contains(f.Status().Problem, strconv.Itoa(port)) {
			t.Errorf("starting: %+v", f.Status())
		}
		taken.Close()
		f.Use("")
	}
}

func TestAFolderThatCantBeWrittenToIsNamed(t *testing.T) {
	f := newFront(t, io.Discard)
	file := filepath.Join(f.Folder, "a file")
	os.WriteFile(file, nil, 0o600)
	f.Folder = filepath.Join(file, "certificates")
	if err := f.Use(testDomain); err == nil || !strings.Contains(err.Error(), f.Folder) {
		t.Errorf("got %v", err)
	}
}

func TestAnIssuerNoLongerUsedAsksForNothing(t *testing.T) {
	i := newIssuer(testDomain, t.TempDir(), "")
	i.retire()
	r, _ := http.NewRequest("GET", "http://127.0.0.1:1/", nil)
	if _, err := i.RoundTrip(r); err == nil || !strings.Contains(err.Error(), "no longer") {
		t.Errorf("got %v", err)
	}
}

func TestWhatCountsAsADomain(t *testing.T) {
	for typed, want := range map[string]string{"": "", " CRM.Example.org. ": testDomain, "https://crm.example.org/": testDomain,
		"my-crm.example.org": "my-crm.example.org", "xn--bcher-kva.example": "xn--bcher-kva.example"} {
		if got, err := Domain(typed); got != want || err != nil {
			t.Errorf("%q: %q %v", typed, got, err)
		}
	}
	for _, typed := range []string{"crm.example.org:443", "crm.example.org/app", "203.0.113.9", "localhost",
		"*.example.org", "a.example.org,b.example.org", "crm..example.org", "bücher.example"} {
		if got, err := Domain(typed); err == nil {
			t.Errorf("%q was taken as %q", typed, got)
		}
	}
}
