package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
)

// openPostgres makes a fresh, empty database on the server TEST_DATABASE_URL
// names, and drops it afterwards. Without that variable the test is skipped.
func openPostgres(t *testing.T) *db.DB {
	t.Helper()
	server := os.Getenv("TEST_DATABASE_URL")
	if server == "" {
		t.Skip("set TEST_DATABASE_URL to a Postgres server to run this")
	}
	ctx := context.Background()
	admin, err := db.Open(ctx, server)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("mf_test_%d", time.Now().UnixNano())
	if _, err := admin.Write.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatal(err)
	}
	parsed, _ := url.Parse(server)
	parsed.Path = "/" + name
	d, err := db.Open(ctx, parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		d.Close()
		admin.Write.Exec("DROP DATABASE " + name)
		admin.Close()
	})
	return d
}

// The Go migrations leave Postgres's catalog exactly as the Swift server's
// did: every column, type, default, constraint and index.
func TestPostgresSchemaMatchesTheSwiftServers(t *testing.T) {
	d := openPostgres(t)
	if _, err := Run(context.Background(), d, All(noDefaultViews)); err != nil {
		t.Fatal(err)
	}
	query, err := os.ReadFile("testdata/postgres-catalog.sql")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/swift-postgres-catalog.txt")
	if err != nil {
		t.Fatal(err)
	}
	got := catalogLines(t, d.Read, string(query))
	wantLines := strings.Split(strings.TrimSpace(string(want)), "\n")
	missing, extra := difference(wantLines, got), difference(got, wantLines)
	for _, line := range missing {
		t.Errorf("missing: %s", line)
	}
	for _, line := range extra {
		t.Errorf("extra:   %s", line)
	}
}

func catalogLines(t *testing.T, pool *sql.DB, query string) []string {
	rows, err := pool.Query(query)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var line string
		rows.Scan(&line)
		lines = append(lines, line)
	}
	return lines
}

func difference(a, b []string) []string {
	inB := map[string]bool{}
	for _, line := range b {
		inB[line] = true
	}
	var out []string
	for _, line := range a {
		if !inB[line] {
			out = append(out, line)
		}
	}
	return out
}
