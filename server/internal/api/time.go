package api

import "time"

// Time is a moment in a response: ISO 8601 in UTC to the second, as the
// Swift server wrote them and the web app reads them.
type Time struct{ time.Time }

// TimeOf is t for a response, or nil when t is nil.
func TimeOf(t *time.Time) *Time {
	if t == nil {
		return nil
	}
	return &Time{*t}
}

func (t Time) MarshalJSON() ([]byte, error) {
	return []byte(`"` + t.UTC().Format("2006-01-02T15:04:05Z") + `"`), nil
}

func (t *Time) UnmarshalJSON(data []byte) error {
	parsed, err := time.Parse(`"`+time.RFC3339+`"`, string(data))
	t.Time = parsed
	return err
}
