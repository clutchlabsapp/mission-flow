package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/desktop"
	"github.com/clutchlabsapp/mission-flow/server/internal/serve"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func TestResettingAPasswordInTheDesktopAppsData(t *testing.T) {
	ctx := context.Background()
	folder := t.TempDir()
	paths := desktop.PathsIn(filepath.Join(folder, "data"), folder)
	find := func() (desktop.Paths, error) { return paths, nil }
	reset := []string{"reset-password", "--email", "boss@example.org"}

	// Before the app was ever opened, nothing is made.
	if run(reset, find) == 0 {
		t.Error("it ran with no data")
	}
	if _, err := os.Stat(paths.Key); err == nil {
		t.Error("it made a key")
	}

	if err := os.MkdirAll(paths.Data, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, _, err := desktop.LoadKey(paths); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.Database, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	settings, err := desktop.CommandSettings(paths)
	if err != nil {
		t.Fatal(err)
	}
	p, err := serve.PrepareFrom(ctx, slog.New(slog.NewTextHandler(io.Discard, nil)), settings)
	if err != nil {
		t.Fatal(err)
	}
	// Open all the while, as it is when the app is running.
	defer p.DB.Close()
	boss := store.User{Email: "boss@example.org", Name: "Boss", PasswordHash: "x", IsActive: true}
	if err := store.CreateUser(ctx, p.DB, &boss); err != nil {
		t.Fatal(err)
	}

	was := os.Stdout
	read, write, _ := os.Pipe()
	os.Stdout = write
	code := run(reset, find)
	os.Stdout = was
	write.Close()
	said, _ := io.ReadAll(read)
	user, _ := store.UserByEmail(ctx, p.DB, "boss@example.org")
	_, rest, _ := strings.Cut(string(said), "boss@example.org: ")
	password, _, _ := strings.Cut(rest, "\n")
	if code != 0 || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		t.Errorf("exit %d, said %q", code, said)
	}

	if err := os.Remove(paths.Key); err != nil {
		t.Fatal(err)
	}
	if run(reset, find) == 0 {
		t.Error("it ran without the key")
	}
}

func TestOnlyWhatItIsFor(t *testing.T) {
	nowhere := func() (desktop.Paths, error) { return desktop.Paths{}, errors.New("no home folder") }
	for _, args := range [][]string{nil, {"seed"}, {"reset-password"}} {
		if run(args, nowhere) == 0 {
			t.Errorf("%v ran", args)
		}
	}
	if run([]string{"version"}, nowhere) != 0 {
		t.Error("version failed")
	}
}
