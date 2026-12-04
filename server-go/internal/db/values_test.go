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
