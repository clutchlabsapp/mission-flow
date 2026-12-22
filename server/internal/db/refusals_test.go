package db

import "testing"

func TestOddStoredValuesAreErrors(t *testing.T) {
	var at NullTime
	if _, err := ScanTime(true); err == nil {
		t.Error("read true as a time")
	}
	if err := at.Scan(true); err == nil || at.Valid {
		t.Error("read true as a time that may be empty")
	}
	var id NullID
	if err := id.Scan(7); err == nil || id.Valid {
		t.Error("read 7 as an id")
	}
}
