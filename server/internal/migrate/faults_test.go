package migrate_test

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

// A migration the database interrupts leaves its tables as they were, and
// the next start finishes the work.
func TestInterruptedMigrationsAreFinishedByTheNextStart(t *testing.T) {
	ctx := context.Background()
	dbtest.Take(t, dbtest.Empty(t)).SweepNew(t, dbtest.SweepOptions{
		Name: "migrating",
		Finish: func(d *db.DB) string {
			if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
				return err.Error()
			}
			if left, err := migrate.Pending(ctx, d, migrate.All()); err != nil || len(left) > 0 {
				return "migrations are left to run"
			}
			return ""
		},
	}, func(d *db.DB) dbtest.Outcome {
		_, err := migrate.Run(ctx, d, migrate.All())
		return dbtest.Outcome{Failed: err != nil}
	})
}
