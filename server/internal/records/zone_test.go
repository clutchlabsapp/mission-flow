package records

import (
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// A moment counts as today when it falls on today in the organization's
// time zone, in SQL and in memory alike.
func TestMomentsFallOnTheOrganizationsDays(t *testing.T) {
	pacific, _ := time.LoadLocation("America/Los_Angeles")
	meta.SetZone(pacific)
	defer meta.SetZone(nil)
	now := time.Now()
	start, _ := meta.DayStart(meta.Today(now).Format(meta.DateLayout))
	field := meta.FieldDef{APIName: "at", Type: meta.TypeDatetime}
	today := meta.ViewFilter{Field: "at", Op: meta.OpToday}
	for _, c := range []struct {
		at   time.Time
		want bool
	}{{start, true}, {start.Add(-time.Second), false}, {start.Add(24*time.Hour - time.Second), true}, {start.Add(24 * time.Hour), false}} {
		value := c.at.UTC().Format(meta.DateTimeLayout)
		if got, err := MatchFilter(today, value, field); err != nil || got != c.want {
			t.Errorf("%s in memory = %v, %v", value, got, err)
		}
	}
	q := Query{Schema: meta.ObjectSchema{Fields: []meta.FieldDef{field}}, Dialect: Dialect{Flavor: db.SQLite}}
	clause, err := q.Clause(today)
	if err != nil {
		t.Fatal(err)
	}
	if _, args := clause.Build(); len(args) != 2 || args[0] != start.Format(meta.DateTimeLayout) {
		t.Errorf("bounds = %v", args)
	}
}
