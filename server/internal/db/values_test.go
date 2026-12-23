package db

import (
	"strings"
	"testing"
	"time"
)

func TestIDsAreUppercase(t *testing.T) {
	id := NewID()
	if id != strings.ToUpper(id) || len(id) != 36 {
		t.Error(id)
	}
	if got := (&DB{Flavor: SQLite}).ID("ab-cd"); got != "AB-CD" {
		t.Error(got)
	}
	if got := (&DB{Flavor: Postgres}).ID("ab-cd"); got != "ab-cd" {
		t.Error(got)
	}
}

func TestAMissingIDIsStoredAsNothing(t *testing.T) {
	id := "ab-cd"
	if got := (&DB{Flavor: SQLite}).OptionalID(&id); got != "AB-CD" {
		t.Error(got)
	}
	if got := (&DB{Flavor: SQLite}).OptionalID(nil); got != nil {
		t.Error(got)
	}
}

func TestSQLiteTimesAreFluentsSeconds(t *testing.T) {
	moment := time.Date(2026, 10, 18, 21, 27, 48, 250_000_000, time.UTC)
	stored := (&DB{Flavor: SQLite}).Time(moment)
	if stored != 1792358868.25 {
		t.Errorf("stored %v", stored)
	}
	back, err := ScanTime(stored)
	if err != nil || !back.Equal(moment) {
		t.Errorf("read back %v %v", back, err)
	}
	if (&DB{Flavor: Postgres}).Time(moment) != moment {
		t.Error("Postgres stores the time itself")
	}
}

func TestNullableScans(t *testing.T) {
	var moment NullTime
	if moment.Scan(nil) != nil || moment.Ptr() != nil {
		t.Error("an empty time")
	}
	if moment.Scan(1.5) != nil || moment.Ptr() == nil || moment.Time.UnixMilli() != 1500 {
		t.Error("a SQLite time")
	}
	var id NullID
	if id.Scan(nil) != nil || id.Ptr() != nil || id.Arg() != nil {
		t.Error("an empty id")
	}
	if id.Scan("ab-cd") != nil || *id.Ptr() != "AB-CD" {
		t.Error("a Postgres id comes back uppercase")
	}
}
