package main

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v2/pkg/options"

	"github.com/clutchlabsapp/mission-flow/server/internal/desktop"
)

func page(running *desktop.Running, err error, log *slog.Logger) string {
	w := httptest.NewRecorder()
	first(running, err, log).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	return w.Body.String()
}

func TestTheWindowOpensTheAppOrSaysWhyNot(t *testing.T) {
	var out bytes.Buffer
	log := slog.New(slog.NewTextHandler(&out, nil))
	if got := page(nil, errors.New("no <key>"), log); !strings.Contains(got, "no &lt;key&gt;") || !strings.Contains(out.String(), "could not start") {
		t.Errorf("page: %s\nlog: %s", got, out.String())
	}
	if got := page(&desktop.Running{Enter: "http://127.0.0.1:1/x"}, nil, log); !strings.Contains(got, "http://127.0.0.1:1/x") {
		t.Errorf("page: %s", got)
	}
	if show(func(*options.App) error { return errors.New("no screen") }, nil, log) || !strings.Contains(out.String(), "no screen") {
		t.Errorf("log: %s", out.String())
	}
	if !show(func(*options.App) error { return nil }, nil, log) {
		t.Error("a window that closed was a failure")
	}
}

func TestTheLogStartsAfreshWhenLongAndIsNeverRequired(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "MissionFlow.log")
	if err := os.WriteFile(path, make([]byte, 5<<20+1), 0o600); err != nil {
		t.Fatal(err)
	}
	openLog(desktop.Paths{Data: folder}).Info("hello")
	if got, _ := os.ReadFile(path); len(got) > 1000 || !strings.Contains(string(got), "hello") {
		t.Errorf("the log is %d bytes", len(got))
	}
	// A file where the folder should be: the log goes to the terminal.
	openLog(desktop.Paths{Data: path}).Info("still here")
}

func TestSavingAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.txt")
	if got, err := save([]byte("x"), func() (string, error) { return path, nil }); got != path || err != nil {
		t.Errorf("%q %v", got, err)
	}
	if got, err := save(nil, func() (string, error) { return "", nil }); got != "" || err != nil {
		t.Errorf("cancelled: %q %v", got, err)
	}
	if _, err := save(nil, func() (string, error) { return "", errors.New("no dialog") }); err == nil {
		t.Error("a dialog that failed passed")
	}
	if _, err := save(nil, func() (string, error) { return filepath.Join(path, "b"), nil }); err == nil {
		t.Error("a file that could not be written passed")
	}
}
