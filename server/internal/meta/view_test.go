package meta

import (
	"encoding/json"
	"testing"
	"time"
)

func TestViewsTakeDefaults(t *testing.T) {
	var view ViewDef
	if err := json.Unmarshal([]byte(`{"objectApiName":"person","columns":["name"],"sorts":[{"field":"name"}]}`), &view); err != nil {
		t.Fatal(err)
	}
	if view.RowLimit != 500 || !view.ShowRows || view.Sorts[0].Direction != Asc || view.Filters == nil {
		t.Errorf("defaults: %+v", view)
	}
	encoded, _ := json.Marshal(NewViewDef("person", []string{"name"}))
	want := `{"objectApiName":"person","columns":["name"],"filters":[],"sorts":[],"rowLimit":500,"summarizeBy":[],"aggregates":[],"showRows":true}`
	if string(encoded) != want {
		t.Errorf("got  %s\nwant %s", encoded, want)
	}
}

func TestAggregateKeys(t *testing.T) {
	amount := "amount"
	if got := (ViewAggregate{Function: AggSum, Field: &amount}).Key(); got != "sum:amount" {
		t.Error(got)
	}
	if got := (ViewAggregate{Function: AggCount}).Key(); got != "count" {
		t.Error(got)
	}
}

func TestDateRangesCountFromToday(t *testing.T) {
	// A Wednesday, late in the day: the range is by its UTC date.
	now := time.Date(2026, 12, 16, 23, 30, 0, 0, time.UTC)
	cases := []struct {
		filter   ViewFilter
		from, to string
	}{
		{ViewFilter{Op: OpToday}, "2026-12-16", "2026-12-17"},
		{ViewFilter{Op: OpLastDays, Value: 7.0}, "2026-12-09", "2026-12-17"},
		{ViewFilter{Op: OpNextDays, Value: "30"}, "2026-12-16", "2027-01-16"},
		{ViewFilter{Op: OpThisWeek}, "2026-12-14", "2026-12-21"},
		{ViewFilter{Op: OpThisMonth}, "2026-12-01", "2027-01-01"},
		{ViewFilter{Op: OpThisYear}, "2026-01-01", "2027-01-01"},
		{ViewFilter{Op: OpBeforeToday}, "", "2026-12-16"},
		{ViewFilter{Op: OpAfterToday}, "2026-12-17", ""},
	}
	for _, c := range cases {
		from, to, err := c.filter.DateRange(now)
		if err != nil || from != c.from || to != c.to {
			t.Errorf("%s: %s to %s (%v), want %s to %s", c.filter.Op, from, to, err, c.from, c.to)
		}
	}
	// A Sunday is the last day of its week.
	if from, _, _ := (ViewFilter{Op: OpThisWeek}).DateRange(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)); from != "2026-12-14" {
		t.Errorf("Sunday's week starts %s", from)
	}
	for _, value := range []any{nil, "soon", -1.0, 2.5, 4000.0} {
		if _, _, err := (ViewFilter{Op: OpLastDays, Value: value}).DateRange(now); err == nil {
			t.Errorf("%v days was taken", value)
		}
	}
	if _, _, err := (ViewFilter{Op: OpEq}).DateRange(now); err == nil {
		t.Error("eq has no date range")
	}
}

// First and last pick one record's value; a view's groups have no order
// to pick by, so they are for roll-ups only.
func TestViewsCannotTakeFirstOrLast(t *testing.T) {
	var aggregate ViewAggregate
	if err := json.Unmarshal([]byte(`{"function":"last","field":"x"}`), &aggregate); err == nil {
		t.Error("a view took last")
	}
	var rollup RollupDef
	if err := json.Unmarshal([]byte(`{"object":"a","via":"b","function":"last","field":"x","orderBy":"on"}`), &rollup); err != nil {
		t.Errorf("a roll-up refused last: %v", err)
	}
}
