package desktop

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func testPaths(t *testing.T) Paths {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	os.MkdirAll(home, 0o700)
	return PathsIn(filepath.Join(root, "data"), home)
}

func TestLoadKeyMakesOneOnlyForANewInstall(t *testing.T) {
	p := testPaths(t)
	os.MkdirAll(p.Data, 0o700)
	key, created, err := LoadKey(p)
	if err != nil || !created || len(key) < 32 {
		t.Fatalf("first load: %q %v %v", key, created, err)
	}
	info, _ := os.Stat(p.Key)
	if info.Mode().Perm() != 0o600 || filepath.Base(p.Key) != ".missionflow-key" {
		t.Errorf("key file %s has mode %v", p.Key, info.Mode())
	}
	again, created, err := LoadKey(p)
	if err != nil || created || again != key {
		t.Fatalf("second load: %q %v %v", again, created, err)
	}

	// A database whose key has gone never gets a new one.
	os.WriteFile(p.Database, []byte("data"), 0o600)
	os.Remove(p.Key)
	if _, _, err := LoadKey(p); err == nil || !strings.Contains(err.Error(), "key is missing") {
		t.Errorf("missing key: %v", err)
	}
	if _, err := os.Stat(p.Key); err == nil {
		t.Error("a key was made for a database that had one")
	}
}
