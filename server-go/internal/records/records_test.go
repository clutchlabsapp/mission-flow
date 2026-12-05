package records

import (
	"context"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/migrate"
)

// testDB is an empty, migrated database on the engine under test.
func testDB(t *testing.T) *db.DB {
	t.Helper()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(context.Background(), d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	return d
}

func exec(t *testing.T, d *db.DB, query string, args ...any) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func timeNow() time.Time { return time.Now() }
