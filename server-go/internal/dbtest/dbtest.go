// Package dbtest gives tests an empty database: SQLite in a temporary folder,
// or a scratch Postgres database when TEST_DATABASE_URL names a server, so
// the same tests prove each query on both engines.
package dbtest

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
)

// Empty is a new, empty database, removed when the test ends.
func Empty(t *testing.T) *db.DB {
	t.Helper()
	target := "sqlite://" + filepath.Join(t.TempDir(), "test.sqlite")
	if server := os.Getenv("TEST_DATABASE_URL"); server != "" {
		target = scratchPostgres(t, server)
	}
	d, err := db.Open(context.Background(), target)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

// Postgres is an empty Postgres database; the test is skipped without one.
func Postgres(t *testing.T) *db.DB {
	t.Helper()
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("set TEST_DATABASE_URL to a Postgres server to run this")
	}
	return Empty(t)
}

func scratchPostgres(t *testing.T, server string) string {
	t.Helper()
	admin, err := db.Open(context.Background(), server)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("mf_test_%d", time.Now().UnixNano())
	if _, err := admin.Write.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		admin.Write.Exec("DROP DATABASE " + name + " WITH (FORCE)")
		admin.Close()
	})
	parsed, err := url.Parse(server)
	if err != nil {
		t.Fatal(err)
	}
	parsed.Path = "/" + name
	return parsed.String()
}
