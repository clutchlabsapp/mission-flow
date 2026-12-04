package db

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

// NewID is a fresh random id, written uppercase as the Swift server wrote them.
func NewID() string {
	return strings.ToUpper(uuid.NewString())
}

// ID is an id as stored: uppercase text on SQLite, which compares ids as
// text, and as given on Postgres, which has a uuid type.
func (d *DB) ID(id string) string {
	if d.Flavor == SQLite {
		return strings.ToUpper(id)
	}
	return id
}

// Time is a moment as stored: seconds since 1970 as a REAL on SQLite, as
// Fluent stored dates, and a timestamptz on Postgres.
func (d *DB) Time(t time.Time) any {
	if d.Flavor == SQLite {
		return float64(t.Unix()) + float64(t.Nanosecond())/1e9
	}
	return t
}

// ScanTime reads a stored moment back from either engine.
func ScanTime(value any) (time.Time, error) {
	switch v := value.(type) {
	case time.Time:
		return v, nil
	case float64:
		// A double holds about a microsecond at today's dates, so anything
		// finer is noise from the conversion.
		seconds, fraction := math.Modf(v)
		return time.Unix(int64(seconds), int64(math.Round(fraction*1e6))*1e3).UTC(), nil
	case int64:
		return time.Unix(v, 0).UTC(), nil
	}
	return time.Time{}, fmt.Errorf("cannot read %T as a time", value)
}
