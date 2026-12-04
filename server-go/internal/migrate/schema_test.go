package migrate

import (
	"context"
	"os"
	"strings"
	"testing"
)

// swiftSQLiteSchema is what the Swift server's migrations left in
// sqlite_master, by object name.
func swiftSQLiteSchema(t *testing.T) map[string]string {
	t.Helper()
	text, err := os.ReadFile("testdata/swift-sqlite-schema.txt")
	if err != nil {
		t.Fatal(err)
	}
	objects := map[string]string{}
	for _, block := range strings.Split(strings.TrimSpace(string(text)), "\n\n-- ") {
		name, sql, _ := strings.Cut(strings.TrimPrefix(block, "-- "), "\n")
		objects[name] = sql
	}
	return objects
}

// Every table and index the Go migrations make is the one the Swift server
// made, character for character.
func TestSQLiteSchemaMatchesTheSwiftServers(t *testing.T) {
	d := openSQLite(t)
	if _, err := Run(context.Background(), d, All(noDefaultViews)); err != nil {
		t.Fatal(err)
	}
	want := swiftSQLiteSchema(t)
	rows, err := d.Read.Query(`SELECT name, sql FROM sqlite_master WHERE sql IS NOT NULL ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var name, sql string
		rows.Scan(&name, &sql)
		seen[name] = true
		if want[name] != sql {
			t.Errorf("%s:\ngot  %s\nwant %s", name, sql, want[name])
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("missing %s", name)
		}
	}
}

func noDefaultViews(context.Context, *Tx) error { return nil }
