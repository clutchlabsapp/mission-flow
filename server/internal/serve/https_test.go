package serve

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/crypto/acme"

	"github.com/clutchlabsapp/mission-flow/server/internal/config"
)

const testDomain = "crm.example.org"

// saveCertificate puts a certificate for the test domain where one from
// Let's Encrypt would be saved, so nothing has to be asked for. It returns
// what a browser would need to trust it.
func saveCertificate(t *testing.T, folder string) *x509.CertPool {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{testDomain},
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
	if err := os.WriteFile(filepath.Join(folder, testDomain), saved, 0o600); err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	trusted := x509.NewCertPool()
	trusted.AddCert(leaf)
	return trusted
}

// usePorts stands two free ports in for 443 and 80.
func usePorts(t *testing.T) (secure, plain string) {
	t.Helper()
	oldSecure, oldPlain := securePort, redirectPort
	t.Cleanup(func() { securePort, redirectPort = oldSecure, oldPlain })
	a, secure := freePort(t)
	b, plain := freePort(t)
	a.Close()
	b.Close()
	securePort, _ = strconv.Atoi(secure)
	redirectPort, _ = strconv.Atoi(plain)
	return secure, plain
}

func TestTheServerSpeaksHTTPSForItsDomain(t *testing.T) {
	environment(t)
	folder := t.TempDir()
	trusted := saveCertificate(t, folder)
	secure, plain := usePorts(t)
	t.Setenv("HTTPS_DOMAIN", testDomain)
	t.Setenv("CERTIFICATES_DIR", folder)
	done := make(chan int, 1)
	go func() { done <- Run([]string{"--env", "production"}) }()

	// The domain leads to this computer, as its DNS record would.
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			ForceAttemptHTTP2: true,
			TLSClientConfig:   &tls.Config{RootCAs: trusted},
			DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
				_, port, _ := net.SplitHostPort(address)
				return (&net.Dialer{}).DialContext(ctx, network, map[string]string{
					"443": "127.0.0.1:" + secure, "80": "127.0.0.1:" + plain}[port])
			},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	defer client.CloseIdleConnections()
	get := func(url string) (*http.Response, string) {
		t.Helper()
		resp, err := client.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp, string(body)
	}
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if resp, err := client.Get("http://" + testDomain + "/health"); err == nil {
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("the health check got %d", resp.StatusCode)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("it never answered")
		}
	}

	resp, body := get("https://" + testDomain + "/health")
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "ok") || resp.ProtoMajor != 2 {
		t.Errorf("over HTTPS: %s %d %q", resp.Proto, resp.StatusCode, body)
	}
	if resp.Header.Get("Strict-Transport-Security") == "" {
		t.Error("the app doesn't know it is on HTTPS")
	}
	resp, _ = get("http://" + testDomain + "/records/person?view=1")
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "https://"+testDomain+"/records/person?view=1" {
		t.Errorf("redirected: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	resp, err := client.Post("http://"+testDomain+"/api/auth/login", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("a plain HTTP post got %d", resp.StatusCode)
	}
	if _, err := tls.Dial("tcp", "127.0.0.1:"+secure, &tls.Config{ServerName: "other.example.org", InsecureSkipVerify: true}); err == nil {
		t.Error("it answered for a domain that isn't its own")
	}

	syscall.Kill(syscall.Getpid(), syscall.SIGTERM)
	select {
	case code := <-done:
		if code != 0 {
			t.Errorf("exited with %d", code)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("it never stopped")
	}
}

func TestAnHTTPSDomainMustBeADomain(t *testing.T) {
	for _, domain := range []string{"https://crm.example.org", "crm.example.org:443", "crm.example.org/app",
		"203.0.113.9", "localhost", "*.example.org", "a.example.org,b.example.org", "crm..example.org"} {
		if _, err := newHTTPS(config.Config{HTTPSDomain: domain, CertificatesDir: t.TempDir()}); err == nil ||
			!strings.Contains(err.Error(), "HTTPS_DOMAIN") {
			t.Errorf("%s: %v", domain, err)
		}
	}
	for _, domain := range []string{"example.org", "crm.example.org", "my-crm.example.org", "xn--bcher-kva.example"} {
		if h, err := newHTTPS(config.Config{HTTPSDomain: domain, CertificatesDir: t.TempDir()}); err != nil || h == nil {
			t.Errorf("%s: %v", domain, err)
		}
	}
	if h, err := newHTTPS(config.Config{}); h != nil || err != nil {
		t.Errorf("with no domain: %v %v", h, err)
	}
}

func TestCertificatesThatCannotBeSavedStopTheStart(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a file")
	os.WriteFile(file, nil, 0o600)
	_, err := newHTTPS(config.Config{HTTPSDomain: testDomain, CertificatesDir: filepath.Join(file, "certificates")})
	if err == nil || !strings.Contains(err.Error(), "Cannot save HTTPS certificates") {
		t.Errorf("got %v", err)
	}
}

// Whichever of the two ports is taken, the message names it, and the other
// one is let go.
func TestAPortHTTPSNeedsIsNamedWhenTaken(t *testing.T) {
	h, err := newHTTPS(config.Config{HTTPSDomain: testDomain, CertificatesDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	usePorts(t)
	for _, port := range []*int{&securePort, &redirectPort} {
		address := net.JoinHostPort("127.0.0.1", strconv.Itoa(*port))
		taken, err := net.Listen("tcp", address)
		if err != nil {
			t.Fatal(err)
		}
		_, err = open(Options{Hostname: "127.0.0.1"}, h, http.NotFoundHandler())
		taken.Close()
		if err == nil || !strings.Contains(err.Error(), "Cannot use port "+strconv.Itoa(*port)) {
			t.Errorf("port %d: %v", *port, err)
		}
	}
	free, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(securePort)))
	if err != nil {
		t.Fatalf("the first port was kept: %v", err)
	}
	free.Close()
}

func TestAFailedCertificateSaysWhatToCheck(t *testing.T) {
	h, err := newHTTPS(config.Config{HTTPSDomain: testDomain, CertificatesDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	h.manager.Client = &acme.Client{DirectoryURL: "http://127.0.0.1:1/"}
	var out bytes.Buffer
	h.fetch(slog.New(slog.NewTextHandler(&out, nil)))
	if !strings.Contains(out.String(), "check that the domain points at this server") {
		t.Errorf("logged %s", out.String())
	}
}
