package meta

import (
	"strings"
	"sync/atomic"
	"time"
)

// DateLayout and DateTimeLayout are how dates and moments are stored in
// record data, always in UTC.
const (
	DateLayout     = "2006-01-02"
	DateTimeLayout = "2006-01-02T15:04:05Z"
)

// acceptedDateLayouts are the shapes a date may arrive in. Browsers submit
// datetime-local values without seconds or a zone, so several must work.
var acceptedDateLayouts = []string{
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
	"2006-01-02 15:04:05",
	DateLayout,
	time.RFC3339,
}

// ParseDate reads a date or date and time, taken as UTC when it has no zone.
func ParseDate(text string) (time.Time, bool) { return parseIn(text, time.UTC) }

// ParseMoment reads a date and time someone gave, such as in a form, a filter
// or a spreadsheet. One with no zone is in the organization's.
func ParseMoment(text string) (time.Time, bool) { return parseIn(text, Zone()) }

func parseIn(text string, loc *time.Location) (time.Time, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return time.Time{}, false
	}
	// The Z of a stored moment is only a letter to time.Parse.
	if t, err := time.ParseInLocation(DateTimeLayout, trimmed, time.UTC); err == nil {
		return t, true
	}
	for _, layout := range acceptedDateLayouts {
		if t, err := time.ParseInLocation(layout, trimmed, loc); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// zone is the organization's time zone: the one moments are typed and shown
// in, and where a day starts and ends for "today", date filters and
// schedules. Moments are still stored in UTC.
var zone atomic.Pointer[time.Location]

// SetZone makes loc the organization's time zone; nil means UTC.
func SetZone(loc *time.Location) { zone.Store(loc) }

// Zone is the organization's time zone, UTC until one is set.
func Zone() *time.Location {
	if loc := zone.Load(); loc != nil {
		return loc
	}
	return time.UTC
}

// Today is the organization's calendar date at now, as midnight UTC.
func Today(now time.Time) time.Time {
	local := now.In(Zone())
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

// DayStart is the moment a YYYY-MM-DD day begins in the organization's
// time zone, in UTC: what a moment is compared with to fall on that day.
func DayStart(day string) (time.Time, bool) {
	t, err := time.ParseInLocation(DateLayout, day, Zone())
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

// MomentBound is a day bound as a stored moment, for comparing with
// date-and-time values as text; "" stays "".
func MomentBound(day string) string {
	if t, ok := DayStart(day); ok {
		return t.Format(DateTimeLayout)
	}
	return day
}
