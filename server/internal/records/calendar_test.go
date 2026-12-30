package records

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestCalendarsReadTheDaysTheyShow(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	schema := f.define(t, `{"apiName":"shift","label":"Shift","labelPlural":"Shifts","nameField":"name","sharingModel":"publicReadWrite","fields":[
		{"apiName":"name","label":"Name","type":"text"},
		{"apiName":"place","label":"Place","type":"text"},
		{"apiName":"starts","label":"Starts","type":"datetime"},
		{"apiName":"ends","label":"Ends","type":"datetime"},
		{"apiName":"day","label":"Day","type":"date"}]}`)
	perms := map[string]meta.ObjectPermission{"shift": {Read: true}}
	s := f.as(meID, perms)
	for i, shift := range []meta.Data{
		{"name": "before", "starts": "2026-03-01T09:00:00Z", "ends": "2026-03-01T10:00:00Z", "day": "2026-03-01", "place": "hall"},
		{"name": "overnight", "starts": "2026-03-01T22:00:00Z", "ends": "2026-03-02T06:00:00Z", "day": "2026-03-01", "place": "hall"},
		{"name": "inside", "starts": "2026-03-03T09:00:00Z", "ends": "2026-03-03T12:00:00Z", "day": "2026-03-03", "place": "hall"},
		{"name": "elsewhere", "starts": "2026-03-03T09:00:00Z", "day": "2026-03-03", "place": "shed"},
		{"name": "after", "starts": "2026-03-09T09:00:00Z", "day": "2026-03-09", "place": "hall"},
	} {
		f.insert(t, "shift", meID, shift, i)
	}
	names := func(view meta.ViewDef, query ListQuery, from, to string) map[string]bool {
		t.Helper()
		query, err := CalendarRange(view, schema, query, from, to)
		if err != nil {
			t.Fatal(err)
		}
		page, _, err := s.Run(ctx, schema, query, view)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, r := range page.Records {
			got[r.Data["name"].(string)] = true
		}
		return got
	}

	view := meta.NewViewDef("shift", []string{"name"})
	view.Layout, view.LayoutField = meta.LayoutCalendar, "starts"
	week := names(view, ListQuery{}, "2026-03-02T00:00:00Z", "2026-03-09T00:00:00Z")
	if len(week) != 2 || !week["inside"] || !week["elsewhere"] {
		t.Errorf("by start alone: %v", week)
	}

	// With an end, a record that began before the range but runs into it
	// shows too.
	view.EndField = "ends"
	week = names(view, ListQuery{}, "2026-03-02T00:00:00Z", "2026-03-09T00:00:00Z")
	if len(week) != 3 || !week["overnight"] {
		t.Errorf("with an end: %v", week)
	}

	// The view's own filters, and their logic, still apply.
	query := ListQuery{Filters: []meta.ViewFilter{
		{Field: "place", Op: meta.OpEq, Value: "hall"}, {Field: "name", Op: meta.OpEq, Value: "nobody"}},
		FilterLogic: "1 OR 2"}
	week = names(view, query, "2026-03-02T00:00:00Z", "2026-03-09T00:00:00Z")
	if len(week) != 2 || week["elsewhere"] {
		t.Errorf("with filters: %v", week)
	}

	// A date field takes days.
	days := meta.NewViewDef("shift", []string{"name"})
	days.Layout, days.LayoutField = meta.LayoutCalendar, "day"
	if got := names(days, ListQuery{}, "2026-03-01", "2026-03-02"); len(got) != 2 || !got["before"] || !got["overnight"] {
		t.Errorf("by day: %v", got)
	}
	if _, err := CalendarRange(days, schema, ListQuery{}, "March", "2026-03-02"); api.StatusOf(err) != 400 {
		t.Errorf("a bad day: %v", err)
	}
	if _, err := CalendarRange(meta.NewViewDef("shift", []string{"name"}), schema, ListQuery{}, "2026-03-01", "2026-03-02"); api.StatusOf(err) != 400 {
		t.Errorf("a table asked for days: %v", err)
	}
}
