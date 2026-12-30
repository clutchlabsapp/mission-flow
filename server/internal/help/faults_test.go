package help

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestSyncingHelpIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	shipped, err := Read(docs())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(ctx, d, shipped[:1]); err != nil {
		t.Fatal(err)
	}
	shipped[0].Body, shipped[0].Hash = "New words", Hash(shipped[0].Title, "New words")
	dbtest.Take(t, d).Sweep(t, dbtest.SweepOptions{Name: "syncing help"}, func(d *db.DB) dbtest.Outcome {
		_, err := Sync(ctx, d, shipped)
		return dbtest.Outcome{Failed: err != nil}
	})
}
