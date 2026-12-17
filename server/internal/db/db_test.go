package db

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSQLitePaths(t *testing.T) {
	cases := map[string]string{
		"sqlite://mission-flow.sqlite":     "mission-flow.sqlite",
		"sqlite:///var/lib/mf/db.sqlite":   "/var/lib/mf/db.sqlite",
		"sqlite:data.sqlite":               "data.sqlite",
		"sqlite://":                        "",
		"postgres://u:p@localhost:5432/mf": "",
	}
	for input, want := range cases {
		if got := SQLitePath(input); got != want {
			t.Errorf("%s: got %q want %q", input, got, want)
		}
	}
}

func TestSQLiteOpensInWALWithForeignKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sqlite")
	d, err := Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var mode string
	var keys, timeout int
	d.Read.QueryRow("PRAGMA journal_mode").Scan(&mode)
	d.Read.QueryRow("PRAGMA foreign_keys").Scan(&keys)
	d.Read.QueryRow("PRAGMA busy_timeout").Scan(&timeout)
	if mode != "wal" || keys != 1 || timeout != 5000 {
		t.Errorf("mode %s, foreign keys %d, busy timeout %d", mode, keys, timeout)
	}
	if d.Write.Stats().MaxOpenConnections != 1 {
		t.Error("SQLite should have one writer")
	}
}

func TestAnUnwritableFolderIsExplained(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can write anywhere")
	}
	folder := t.TempDir()
	os.Chmod(folder, 0o555)
	defer os.Chmod(folder, 0o755)
	_, err := Open(context.Background(), "sqlite://"+filepath.Join(folder, "db.sqlite"))
	if err == nil || !strings.Contains(err.Error(), "Cannot write to") {
		t.Errorf("got %v", err)
	}
}

func TestSQLiteURIEscapesAbsolutePaths(t *testing.T) {
	if got := SQLiteURI("mission-flow.sqlite"); got != "file:mission-flow.sqlite" {
		t.Errorf("relative: %s", got)
	}
	if runtime.GOOS != "windows" {
		if got := SQLiteURI("/home/Jane Doe/data #1.sqlite"); got != "file:///home/Jane%20Doe/data%20%231.sqlite" {
			t.Errorf("absolute: %s", got)
		}
	}
	// A path with a space opens.
	path := filepath.Join(t.TempDir(), "a folder", "x.sqlite")
	os.MkdirAll(filepath.Dir(path), 0o700)
	d, err := Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	d.Close()
	if _, err := os.Stat(path); err != nil {
		t.Errorf("not created at %s: %v", path, err)
	}
}
