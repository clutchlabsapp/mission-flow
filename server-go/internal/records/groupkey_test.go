package records

import (
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

func TestGroupKeysAgreeBetweenSQLAndRecords(t *testing.T) {
	checkbox := &meta.FieldDef{Type: meta.TypeCheckbox}
	number := &meta.FieldDef{Type: meta.TypeNumber}
	text := &meta.FieldDef{Type: meta.TypeText}
	pairs := []struct {
		sql    any
		field  *meta.FieldDef
		record any
		want   string
	}{
		{int64(1), checkbox, true, "true"},
		{"true", checkbox, true, "true"},
		{int64(0), checkbox, false, "false"},
		{"500.0", number, 500.0, "500"},
		{[]byte("12.5"), number, 12.5, "12.5"},
		{float64(3), number, 3.0, "3"},
		{"Gold", text, "Gold", "Gold"},
	}
	for _, p := range pairs {
		fromSQL, fromRecord := groupKeyFromSQL(p.sql, p.field, false), groupKeyFromValue(p.record)
		if fromSQL == nil || fromRecord == nil || *fromSQL != p.want || *fromRecord != p.want {
			t.Errorf("%#v / %#v = %v / %v, want %s", p.sql, p.record, fromSQL, fromRecord, p.want)
		}
	}
	for _, blank := range []any{nil, "", []byte{}} {
		if groupKeyFromSQL(blank, text, false) != nil {
			t.Errorf("%#v should have no key", blank)
		}
	}
	if groupKeyFromValue([]any{"a"}) != nil || groupKeyFromValue("") != nil {
		t.Error("lists and blanks have no key")
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, stored := range []any{at, float64(at.Unix())} {
		if key := groupKeyFromSQL(stored, nil, true); key == nil || *key != "2026-01-02T03:04:05Z" {
			t.Errorf("%#v = %v", stored, key)
		}
	}
}
