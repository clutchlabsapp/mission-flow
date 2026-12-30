package actions

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestADamagedPaymentIsNotReadAsWhole(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	s := Store{DB: d}
	a := payment()
	if err := s.Create(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(ctx, a, Change{To: Pending}); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(ctx, a, Change{To: Completed, Actual: map[string]any{"amount": "25.00"}, By: "check"}); err != nil {
		t.Fatal(err)
	}
	dbtest.Take(t, d).Sweep(t, dbtest.SweepOptions{Name: "reading a payment"}, func(d *db.DB) dbtest.Outcome {
		_, err := Store{DB: d}.Get(ctx, a.ID)
		return dbtest.Outcome{Failed: err != nil}
	})
	for _, column := range []string{"steps", "actual", "expected"} {
		if _, err := d.Write.Exec(`UPDATE plugin_actions SET ` + column + ` = '5'`); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Get(ctx, a.ID); err == nil {
			t.Errorf("read a payment whose %s are damaged", column)
		}
		if _, err := d.Write.Exec(`UPDATE plugin_actions SET `+column+` = $1`, map[string]string{"steps": "[]", "actual": "{}"}[column]); column != "expected" && err != nil {
			t.Fatal(err)
		}
	}
}
