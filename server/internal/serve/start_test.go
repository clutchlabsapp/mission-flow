package serve

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/seed"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func environment(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "db.sqlite")
	t.Setenv("DATABASE_URL", "sqlite://"+file)
	t.Setenv("ENCRYPTION_KEY", strings.Repeat("k", 40))
	t.Setenv("ADMIN_EMAIL", "boss@example.org")
	t.Setenv("ADMIN_PASSWORD", "a long password")
	return file
}

func freePort(t *testing.T) (net.Listener, string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(l.Addr().String())
	return l, port
}

// Everything that stops a start ends the program with a failure, so
// whatever runs it knows.
func TestAStartThatFailsSaysSo(t *testing.T) {
	environment(t)
	taken, port := freePort(t)
	defer taken.Close()
	for name, change := range map[string]func(t *testing.T) []string{
		"a bad option": func(t *testing.T) []string { return []string{"--port", "x"} },
		"a short key":  func(t *testing.T) []string { t.Setenv("ENCRYPTION_KEY", "short"); return nil },
		"no database": func(t *testing.T) []string {
			t.Setenv("DATABASE_URL", "postgres://nobody@127.0.0.1:1/none?connect_timeout=2")
			return nil
		},
		"a banned password": func(t *testing.T) []string {
			environment(t)
			t.Setenv("ADMIN_PASSWORD", "short")
			return nil
		},
		"a port in use": func(t *testing.T) []string { return []string{"--port", port} },
	} {
		t.Run(name, func(t *testing.T) {
			if code := Run(change(t)); code != 1 {
				t.Errorf("exited with %d", code)
			}
		})
	}
}

func TestTheServerRunsUntilToldToStop(t *testing.T) {
	environment(t)
	l, port := freePort(t)
	l.Close()
	done := make(chan int, 1)
	go func() { done <- Run([]string{"--port", port, "--env", "production"}) }()
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if resp, err := http.Get("http://127.0.0.1:" + port + "/health"); err == nil {
			resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("it never answered")
		}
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

// Later starts, on a database already set up, report every failure except
// what the server can do without.
func TestALaterStartReportsWhatFails(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	c := &cipher.Cipher{Current: cipher.Derive(strings.Repeat("k", 40))}
	start := func(d *db.DB, admin *seed.Admin, log *slog.Logger) error {
		if _, err := ready(ctx, d, c, log); err != nil {
			return err
		}
		_, _, err := Boot(ctx, &Prepared{Config: config.Config{}, DB: d, Cipher: c}, admin, log)
		return err
	}
	admin := &seed.Admin{Email: "boss@example.org", Password: "a long password"}
	if err := start(d, admin, quiet); err != nil {
		t.Fatal(err)
	}
	for name, admin := range map[string]*seed.Admin{"a later start": admin, "a later desktop start": nil} {
		dbtest.Take(t, d).Sweep(t, dbtest.SweepOptions{
			Name: name,
			Finish: func(d *db.DB) string {
				if err := start(d, admin, quiet); err != nil {
					return err.Error()
				}
				return ""
			},
		}, func(d *db.DB) dbtest.Outcome {
			var log strings.Builder
			err := start(d, admin, slog.New(slog.NewTextHandler(&log, nil)))
			return dbtest.Outcome{Failed: err != nil,
				Noted: strings.Contains(log.String(), "could not update the help pages") ||
					strings.Contains(log.String(), "a built-in plugin couldn't be installed")}
		})
	}
}

func TestAWebAppThatCannotBeServedLeavesTheAPI(t *testing.T) {
	if got := webSite(filepath.Join(t.TempDir(), "nothing"), quiet); got != nil {
		t.Error("a folder with no web app is served")
	}
}

// The web app's pages are served in front of the API, and need its headers as
// much as it does: without them another site can put the sign-in page in its own.
func TestWebPagesCarryTheSecurityHeaders(t *testing.T) {
	ctx, d, root := context.Background(), dbtest.Empty(t), t.TempDir()
	for name, content := range map[string]string{"index.html": "<html></html>", "assets/app.js": "let a"} {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c := &cipher.Cipher{Current: cipher.Derive(strings.Repeat("k", 40))}
	if _, err := ready(ctx, d, c, quiet); err != nil {
		t.Fatal(err)
	}
	admin := &seed.Admin{Email: "boss@example.org", Password: "a long password"}
	_, site, err := Boot(ctx, &Prepared{Config: config.Config{WebRoot: root, TrustedProxies: 1}, DB: d, Cipher: c}, admin, quiet)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/", "/login", "/f/volunteer", "/assets/app.js", "/health", "/api/me"} {
		w := httptest.NewRecorder()
		site.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		for name, want := range map[string]string{
			"X-Content-Type-Options":  "nosniff",
			"Content-Security-Policy": "frame-ancestors 'self'",
			"X-Frame-Options":         "SAMEORIGIN",
			"Referrer-Policy":         "same-origin",
		} {
			if got := w.Header().Get(name); got != want {
				t.Errorf("%s: %s is %q, want %q", path, name, got, want)
			}
		}
	}
	// Both the web app and the API are only for HTTPS, when a proxy can tell.
	for path, want := range map[string]int{"/login": 307, "/api/auth/me": 307} {
		w, r := httptest.NewRecorder(), httptest.NewRequest("GET", path, nil)
		r.Header.Set("X-Forwarded-Proto", "http")
		site.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("X-Frame-Options") == "" {
			t.Errorf("%s over plain HTTP: %d %v", path, w.Code, w.Header())
		}
	}
}
