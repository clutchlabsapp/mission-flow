package document

import (
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestShown(t *testing.T) {
	money := meta.FieldDef{Type: meta.TypeCurrency}
	number := meta.FieldDef{Type: meta.TypeNumber}
	many := meta.FieldDef{Type: meta.TypeMultipicklist, PicklistValues: []meta.PicklistValue{{Value: "a", Label: "Apples"}, {Value: "b", Label: "Beans"}}}
	for _, c := range []struct {
		field meta.FieldDef
		value any
		want  string
	}{
		{money, 1234567.5, "$1,234,567.50"},
		{money, -0.999, "-$1.00"},
		{money, 5.0, "$5.00"},
		{number, 1234.25, "1,234.25"},
		{number, 12.0, "12"},
		{meta.FieldDef{Type: meta.TypePercent}, 12.5, "12.5%"},
		{many, []any{"a", "b", "c"}, "Apples, Beans, c"},
		{meta.FieldDef{Type: meta.TypeCheckbox}, false, "No"},
		{meta.FieldDef{Type: meta.TypeDatetime}, "2026-05-03T14:05:00Z", "3 May 2026, 14:05 UTC"},
		{meta.FieldDef{Type: meta.TypeDate}, "not a date", "not a date"},
		{meta.FieldDef{Type: meta.TypeText}, nil, ""},
		{meta.FieldDef{Type: meta.TypeReference}, "gone", "gone"},
	} {
		if got := Shown(c.field, c.value, nil); got != c.want {
			t.Errorf("%s %v = %q, want %q", c.field.Type, c.value, got, c.want)
		}
	}
}

func TestAMomentIsPrintedInTheOrganizationsZone(t *testing.T) {
	chicago, _ := time.LoadLocation("America/Chicago")
	meta.SetZone(chicago)
	defer meta.SetZone(nil)
	if got := Shown(meta.FieldDef{Type: meta.TypeDatetime}, "2026-05-03T01:05:00Z", nil); got != "2 May 2026, 20:05 CDT" {
		t.Error(got)
	}
}
