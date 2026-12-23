package db

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

// NewID is a fresh random id, written uppercase like every id the API returns.
func NewID() string {
	return strings.ToUpper(uuid.NewString())
}

// ValidID is true for text that is an id in its usual 36-character form.
// Postgres refuses anything else outright, so callers check first and
// answer "not found".
func ValidID(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil && len(id) == 36
}

// ID is an id as stored: uppercase text on SQLite, which compares ids as
// text, and as given on Postgres, which has a uuid type.
func (d *DB) ID(id string) string { return d.Flavor.ID(id) }

// ID is an id as this engine stores it.
func (f Flavor) ID(id string) string {
	if f == SQLite {
		return strings.ToUpper(id)
	}
	return id
}

// OptionalID is an id to store that may be missing, which is stored as NULL.
func (d *DB) OptionalID(id *string) any { return d.Flavor.OptionalID(id) }

// OptionalID is an id that may be missing, as this engine stores it.
func (f Flavor) OptionalID(id *string) any {
	if id == nil {
		return nil
	}
	return f.ID(*id)
}

// Time is a moment as stored: seconds since 1970 as a REAL on SQLite, as
// Fluent stored dates, and a timestamptz on Postgres.
func (d *DB) Time(t time.Time) any { return d.Flavor.Time(t) }

// Time is a moment as this engine stores it.
func (f Flavor) Time(t time.Time) any {
	if f == SQLite {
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

// NullTime scans a stored moment that may be empty, from either engine.
type NullTime struct {
	Time  time.Time
	Valid bool
}

func (n *NullTime) Scan(value any) error {
	if value == nil {
		*n = NullTime{}
		return nil
	}
	t, err := ScanTime(value)
	*n = NullTime{Time: t, Valid: err == nil}
	return err
}

// Ptr is the time, or nil when empty.
func (n NullTime) Ptr() *time.Time {
	if !n.Valid {
		return nil
	}
	return &n.Time
}

// NullID scans an id that may be empty, from either engine, as uppercase.
type NullID struct {
	ID    string
	Valid bool
}

func (n *NullID) Scan(value any) error {
	switch v := value.(type) {
	case nil:
		*n = NullID{}
	case string:
		*n = NullID{ID: strings.ToUpper(v), Valid: true}
	case []byte:
		*n = NullID{ID: strings.ToUpper(string(v)), Valid: true}
	case [16]byte:
		*n = NullID{ID: strings.ToUpper(uuid.UUID(v).String()), Valid: true}
	default:
		return fmt.Errorf("cannot read %T as an id", value)
	}
	return nil
}

// Ptr is the id, or nil when empty.
func (n NullID) Ptr() *string {
	if !n.Valid {
		return nil
	}
	return &n.ID
}

// Arg is the id to bind in a query, or NULL.
func (n NullID) Arg() any {
	if !n.Valid {
		return nil
	}
	return n.ID
}
