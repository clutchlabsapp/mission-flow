package meta

import (
	"encoding/json"
	"strings"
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

func TestLayoutsNeedTheRightKindOfField(t *testing.T) {
	var schema ObjectSchema
	if err := json.Unmarshal([]byte(`{"apiName":"event","label":"Event","labelPlural":"Events","nameField":"name","fields":[
		{"apiName":"name","label":"Name","type":"text"},
		{"apiName":"stage","label":"Stage","type":"picklist","picklistValues":[{"value":"a","label":"A","active":true}]},
		{"apiName":"day","label":"Day","type":"date"},
		{"apiName":"starts","label":"Starts","type":"datetime"},
		{"apiName":"ends","label":"Ends","type":"datetime"}]}`), &schema); err != nil {
		t.Fatal(err)
	}
	view := func(layout ViewLayout, field, end string) ViewDef {
		v := NewViewDef("event", []string{"name"})
		v.Layout, v.LayoutField, v.EndField = layout, field, end
		return v
	}
	summarized := view(LayoutKanban, "stage", "")
	summarized.SummarizeBy = []string{"stage"}
	gridSummary := view(LayoutGrid, "", "")
	gridSummary.SummarizeBy = []string{"stage"}
	cases := []struct {
		name string
		view ViewDef
		ok   bool
	}{
		{"table", view("", "", ""), true},
		{"grid", view(LayoutGrid, "", ""), true},
		{"kanban by a picklist", view(LayoutKanban, "stage", ""), true},
		{"calendar by a date", view(LayoutCalendar, "day", ""), true},
		{"calendar with an end", view(LayoutCalendar, "starts", "ends"), true},
		{"table with a field", view(LayoutTable, "stage", ""), false},
		{"kanban without a field", view(LayoutKanban, "", ""), false},
		{"kanban by text", view(LayoutKanban, "name", ""), false},
		{"kanban with an end", view(LayoutKanban, "stage", "ends"), false},
		{"calendar by a picklist", view(LayoutCalendar, "stage", ""), false},
		{"calendar ending on another kind of date", view(LayoutCalendar, "day", "ends"), false},
		{"calendar by an unknown field", view(LayoutCalendar, "nope", ""), false},
		{"summarized kanban", summarized, false},
		{"summarized grid", gridSummary, false},
	}
	for _, c := range cases {
		if err := c.view.LayoutError(schema); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	var bad ViewDef
	if err := json.Unmarshal([]byte(`{"objectApiName":"event","columns":["name"],"layout":"gallery"}`), &bad); err == nil {
		t.Error("an unknown layout was read")
	}
	encoded, _ := json.Marshal(view(LayoutCalendar, "starts", "ends"))
	if !strings.Contains(string(encoded), `"layout":"calendar","layoutField":"starts","endField":"ends"`) {
		t.Errorf("encoded %s", encoded)
	}
}
