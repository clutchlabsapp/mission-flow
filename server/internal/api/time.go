package api

import "time"

// Time is a moment in a response: ISO 8601 in UTC to the second, as the web
// app reads them.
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

// Stamp is a moment to the nanosecond, for a value a caller sends back to
// say which version of something it saw, such as a record's updatedAt.
type Stamp struct{ time.Time }

// StampOf is t as a Stamp, or nil when t is nil.
func StampOf(t *time.Time) *Stamp {
	if t == nil {
		return nil
	}
	return &Stamp{*t}
}

func (s Stamp) MarshalJSON() ([]byte, error) {
	return []byte(`"` + s.UTC().Format(time.RFC3339Nano) + `"`), nil
}

func (s *Stamp) UnmarshalJSON(data []byte) error {
	parsed, err := time.Parse(`"`+time.RFC3339Nano+`"`, string(data))
	s.Time = parsed
	return err
}
