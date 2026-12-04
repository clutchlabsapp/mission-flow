package migrate

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
)

func openSQLite(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func createTable(name string) Migration {
	return Migration{Name: name, Prepare: func(ctx context.Context, tx *Tx) error {
		return tx.Exec(ctx, "CREATE TABLE "+name+" (id TEXT)")
	}}
}

func TestOnlyPendingMigrationsRun(t *testing.T) {
	ctx := context.Background()
	d := openSQLite(t)
	first := []Migration{createTable("one"), createTable("two")}
	if names, err := Run(ctx, d, first); err != nil || len(names) != 2 {
		t.Fatalf("%v %v", names, err)
	}
	if names, err := Run(ctx, d, first); err != nil || len(names) != 0 {
		t.Fatalf("ran again: %v %v", names, err)
	}
	names, err := Run(ctx, d, append(first, createTable("three")))
	if err != nil || len(names) != 1 || names[0] != "three" {
		t.Fatalf("%v %v", names, err)
	}
	var logged int
	d.Read.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE applied_at IS NOT NULL`).Scan(&logged)
	if logged != 3 {
		t.Errorf("logged %d", logged)
	}
}

func TestAFailedMigrationLeavesNothingBehind(t *testing.T) {
	ctx := context.Background()
	d := openSQLite(t)
	broken := Migration{Name: "broken", Prepare: func(ctx context.Context, tx *Tx) error {
		return tx.Exec(ctx, "CREATE TABLE half (id TEXT)", "NOT SQL")
	}}
	if _, err := Run(ctx, d, []Migration{broken}); err == nil {
		t.Fatal("expected a failure")
	}
	var tables, logged int
	d.Read.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name = 'half'`).Scan(&tables)
	d.Read.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&logged)
	if tables != 0 || logged != 0 {
		t.Errorf("left %d tables and %d log rows", tables, logged)
	}
}
