package records

import (
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestDateFiltersMatchInMemory(t *testing.T) {
	today := time.Now().UTC()
	date := meta.FieldDef{APIName: "due", Label: "Due", Type: meta.TypeDate}
	moment := meta.FieldDef{APIName: "at", Label: "At", Type: meta.TypeDatetime}
	cases := []struct {
		field meta.FieldDef
		value any
		op    meta.FilterOperator
		days  any
		want  bool
	}{
		{date, today.Format(meta.DateLayout), meta.OpToday, nil, true},
		{moment, today.Format(meta.DateTimeLayout), meta.OpToday, nil, true},
		{date, today.AddDate(0, 0, -3).Format(meta.DateLayout), meta.OpLastDays, 3.0, true},
		{date, today.AddDate(0, 0, -4).Format(meta.DateLayout), meta.OpLastDays, 3.0, false},
		{date, today.AddDate(0, 0, 5).Format(meta.DateLayout), meta.OpNextDays, 5.0, true},
		{date, today.AddDate(0, 0, -1).Format(meta.DateLayout), meta.OpBeforeToday, nil, true},
		{date, today.Format(meta.DateLayout), meta.OpBeforeToday, nil, false},
		{date, nil, meta.OpBeforeToday, nil, false},
		{date, "", meta.OpAfterToday, nil, false},
	}
	for _, c := range cases {
		got, err := MatchFilter(meta.ViewFilter{Field: c.field.APIName, Op: c.op, Value: c.days}, c.value, c.field)
		if err != nil || got != c.want {
			t.Errorf("%v %s %v = %v (%v), want %v", c.value, c.op, c.days, got, err, c.want)
		}
	}
	if _, err := MatchFilter(meta.ViewFilter{Op: meta.OpLastDays, Value: "lots"}, "2026-01-01", date); err == nil {
		t.Error("a number of days that is not one was taken")
	}
}
