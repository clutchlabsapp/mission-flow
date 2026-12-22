package records

import (
	"context"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// A recount the database interrupts is picked up again by the next run.
func TestAnInterruptedRecountIsFinishedLater(t *testing.T) {
	r := newRollupFixture(t)
	ctx := context.Background()
	var shifts []string
	for i := range 3 {
		id := r.insert(t, "shift", meID, meta.Data{"name": "Shift", "slots": 5.0}, 10+i)
		r.insert(t, "signup", otherID, meta.Data{"name": "Ann", "shift": id, "status": "confirmed", "on": "2026-05-01"}, 20+i)
		shifts = append(shifts, id)
	}
	if err := QueueRecount(ctx, r.d, "shift", []string{"signups"}); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	on := func(d *db.DB) rollupFixture {
		f := *r.fixture
		f.d = d
		copied := r
		copied.fixture = &f
		return copied
	}
	run := func(d *db.DB) error {
		w := on(d).worker(now)
		if err := w.Nightly(ctx); err != nil {
			return err
		}
		return w.Tick(ctx)
	}
	dbtest.Take(t, r.d).Sweep(t, dbtest.SweepOptions{
		Name: "recounting roll-ups",
		Finish: func(d *db.DB) string {
			if err := run(d); err != nil {
				return err.Error()
			}
			if state, err := ReadRollupState(ctx, d); err != nil || len(state.Pending) != 0 || len(state.Problems) != 0 {
				return "roll-ups are still waiting"
			}
			for _, id := range shifts {
				if data := on(d).shiftData(t, id); data["signups"] != 1.0 || data["thisYear"] != 1.0 {
					return "a shift's roll-ups are wrong"
				}
			}
			return ""
		},
	}, func(d *db.DB) dbtest.Outcome { return dbtest.Outcome{Failed: run(d) != nil} })
}
