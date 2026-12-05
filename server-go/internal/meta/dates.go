package meta

import (
	"strings"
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
	DateTimeLayout,
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
	"2006-01-02 15:04:05",
	DateLayout,
	time.RFC3339,
}

// ParseDate reads a date or date and time, taken as UTC when it has no zone.
func ParseDate(text string) (time.Time, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return time.Time{}, false
	}
	for _, layout := range acceptedDateLayouts {
		if t, err := time.ParseInLocation(layout, trimmed, time.UTC); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}
