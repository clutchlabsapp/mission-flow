package meta

import (
	"testing"
	"time"
)

func TestTodayFollowsTheOrganizationsTimeZone(t *testing.T) {
	pacific, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatal(err)
	}
	evening := time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC) // 7 pm on the 19th in Los Angeles
	if got := Today(evening).Format(DateLayout); got != "2026-12-20" {
		t.Errorf("UTC today = %s", got)
	}
	SetZone(pacific)
	defer SetZone(nil)
	if got := Today(evening).Format(DateLayout); got != "2026-12-19" {
		t.Errorf("Los Angeles today = %s", got)
	}
	from, to, err := ViewFilter{Op: OpToday}.DateRange(evening)
	if err != nil || from != "2026-12-19" || to != "2026-12-20" {
		t.Errorf("today = %s..%s, %v", from, to, err)
	}
	if got := MomentBound("2026-12-19"); got != "2026-12-19T08:00:00Z" {
		t.Errorf("the 19th starts at %s", got)
	}
	for text, want := range map[string]string{
		"2026-12-19T18:00":          "2026-12-20T02:00:00Z",
		"2026-07-01 18:00:00":       "2026-07-02T01:00:00Z",
		"2026-12-19":                "2026-12-19T08:00:00Z",
		"2026-12-19T18:00:00Z":      "2026-12-19T18:00:00Z",
		"2026-12-19T18:00:00+01:00": "2026-12-19T17:00:00Z",
	} {
		if got, ok := ParseMoment(text); !ok || got.Format(DateTimeLayout) != want {
			t.Errorf("ParseMoment(%q) = %s, want %s", text, got.Format(DateTimeLayout), want)
		}
	}
	// A formula's dates don't move with the zone.
	if got, _ := ParseDate("2026-12-19T18:00"); got.Format(DateTimeLayout) != "2026-12-19T18:00:00Z" {
		t.Errorf("ParseDate = %s", got)
	}
	if MomentBound("") != "" {
		t.Error("an open bound stays open")
	}
}
