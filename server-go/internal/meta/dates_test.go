package meta

import (
	"testing"
	"time"
)

func TestDatesArriveInSeveralShapes(t *testing.T) {
	want := time.Date(2026, 3, 4, 5, 6, 0, 0, time.UTC)
	for _, text := range []string{"2026-03-04T05:06:00Z", "2026-03-04T05:06:00", "2026-03-04T05:06", " 2026-03-04 05:06:00 ", "2026-03-04T07:06:00+02:00"} {
		if got, ok := ParseDate(text); !ok || !got.Equal(want) {
			t.Errorf("%q: %v %v", text, got, ok)
		}
	}
	if got, ok := ParseDate("2026-03-04"); !ok || !got.Equal(time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)) {
		t.Error(got)
	}
	for _, text := range []string{"", "soon", "2026-13-01"} {
		if _, ok := ParseDate(text); ok {
			t.Errorf("%q parsed", text)
		}
	}
}
