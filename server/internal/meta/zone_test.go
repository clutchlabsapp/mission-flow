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
	if MomentBound("") != "" {
		t.Error("an open bound stays open")
	}
}
