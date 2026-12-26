package health

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A real server on a real port: the check opens a socket, so a stubbed one
// would prove nothing about it.
func serve(t *testing.T, status int) Options {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(server.Close)
	_, port, _ := net.SplitHostPort(server.Listener.Addr().String())
	return ParseOptions([]string{"--port", port}, func(string) string { return "" })
}

func TestPassesWhenTheServerAnswers(t *testing.T) {
	if code := Run(serve(t, http.StatusOK), io.Discard); code != 0 {
		t.Fatalf("exit code %d", code)
	}
}

// A server that is up but broken is not healthy.
func TestFailsOnAnythingButTwoHundred(t *testing.T) {
	if code := Run(serve(t, http.StatusServiceUnavailable), io.Discard); code != 1 {
		t.Fatalf("exit code %d", code)
	}
}

// Nothing listening: the ordinary case while a container is starting.
func TestFailsWhenNothingIsListening(t *testing.T) {
	// Port 1 needs privileges to bind, so nothing of ours can be on it.
	options := ParseOptions([]string{"--port", "1"}, func(string) string { return "" })
	if code := Run(options, io.Discard); code != 1 {
		t.Fatalf("exit code %d", code)
	}
}

// The check and the server read the same setting, which is the point of
// having it in the binary rather than in the Dockerfile.
func TestThePortComesFromOnePlace(t *testing.T) {
	env := func(port string) func(string) string { return func(string) string { return port } }
	for value, want := range map[string]int{"": 8080, "9000": 9000, "not a port": 8080} {
		if got := ConfiguredPort(env(value)); got != want {
			t.Errorf("PORT=%q: got %d, want %d", value, got, want)
		}
	}
	if got := ParseOptions([]string{"--port", "1234"}, env("9000")).Port; got != 1234 {
		t.Errorf("an argument should still win, got %d", got)
	}
}

// With HTTPS_DOMAIN nothing listens on PORT; plain HTTP is on port 80.
func TestWithAnHTTPSDomainItAsksTheRedirectPort(t *testing.T) {
	env := func(key string) string {
		return map[string]string{"PORT": "8080", "HTTPS_DOMAIN": "crm.example.org"}[key]
	}
	if got := ParseOptions(nil, env).Port; got != RedirectPort {
		t.Errorf("got %d", got)
	}
	if got := ParseOptions([]string{"--port", "1234"}, env).Port; got != 1234 {
		t.Errorf("an argument should still win, got %d", got)
	}
}

func TestAnAddressThatIsNotOneFails(t *testing.T) {
	var out strings.Builder
	if Run(Options{Host: "%zz", Port: 1}, &out) != 1 || !strings.Contains(out.String(), "unreachable") {
		t.Fatalf("got %q", out.String())
	}
}
