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
	return Migration{Name: "App." + name, Prepare: func(ctx context.Context, tx *Tx) error {
		return tx.Exec(ctx, "CREATE TABLE "+name+" (id TEXT)")
	}}
}

func TestOnlyPendingMigrationsRunAndEachRunIsABatch(t *testing.T) {
	ctx := context.Background()
	d := openSQLite(t)
	first := []Migration{createTable("one"), createTable("two")}
	if names, err := Run(ctx, d, first); err != nil || len(names) != 2 {
		t.Fatalf("%v %v", names, err)
	}
	if names, err := Run(ctx, d, first); err != nil || len(names) != 0 {
		t.Fatalf("ran again: %v %v", names, err)
	}
	if names, err := Run(ctx, d, append(first, createTable("three"))); err != nil || len(names) != 1 {
		t.Fatalf("%v %v", names, err)
	}
	var batch int
	d.Read.QueryRow(`SELECT batch FROM _fluent_migrations WHERE name = 'App.three'`).Scan(&batch)
	if batch != 2 {
		t.Errorf("batch %d", batch)
	}
}

func TestAFailedMigrationLeavesNothingBehind(t *testing.T) {
	ctx := context.Background()
	d := openSQLite(t)
	broken := Migration{Name: "App.Broken", Prepare: func(ctx context.Context, tx *Tx) error {
		return tx.Exec(ctx, "CREATE TABLE half (id TEXT)", "NOT SQL")
	}}
	if _, err := Run(ctx, d, []Migration{broken}); err == nil {
		t.Fatal("expected a failure")
	}
	var tables, logged int
	d.Read.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name = 'half'`).Scan(&tables)
	d.Read.QueryRow(`SELECT COUNT(*) FROM _fluent_migrations`).Scan(&logged)
	if tables != 0 || logged != 0 {
		t.Errorf("left %d tables and %d log rows", tables, logged)
	}
}
