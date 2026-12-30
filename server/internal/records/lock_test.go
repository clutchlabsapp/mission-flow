package records

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

// A roll-up isn't counted without its parent's lock. SQLite, which has no
// such lock, refuses it here.
func TestARollupIsNotCountedWithoutItsLock(t *testing.T) {
	d := testdb.Migrated(t)
	if d.Flavor != db.SQLite {
		t.Skip("needs SQLite")
	}
	as := *d
	as.Flavor = db.Postgres
	if err := (&Service{DB: &as}).Recount(context.Background(), d.Write, meta.ObjectSchema{}, db.NewID()); err == nil {
		t.Error("counted without the lock")
	}
}
