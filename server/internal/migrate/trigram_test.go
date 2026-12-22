package migrate

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
)

// A database that won't give the trigram extension is still set up, and
// what was done before is kept. SQLite, which has no extensions, refuses it.
func TestSearchIsSetUpWithoutTheTrigramExtension(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if d.Flavor != db.SQLite {
		t.Skip("needs SQLite")
	}
	begun, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	as := *d
	as.Flavor = db.Postgres
	tx := &Tx{Tx: begun, DB: &as}
	if err := tx.Exec(ctx, "CREATE TABLE before (id INTEGER)"); err != nil {
		t.Fatal(err)
	}
	if err := createSearchIndex(ctx, tx); err != nil {
		t.Errorf("refused: %v", err)
	}
	if err := tx.Exec(ctx, "INSERT INTO before VALUES (1)"); err != nil {
		t.Errorf("what was done before is gone: %v", err)
	}
	begun.Rollback()
	if err := createSearchIndex(ctx, tx); err == nil {
		t.Error("set up search after the transaction ended")
	}
}
