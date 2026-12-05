package records

import (
	"reflect"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

func ptr[T any](v T) *T { return &v }

func TestCoerceStoresEachTypeOneWay(t *testing.T) {
	picks := []meta.PicklistValue{{Value: "a", Label: "A", Active: true}, {Value: "b", Label: "B", Active: true}, {Value: "old", Label: "Old"}}
	cases := []struct {
		field meta.FieldDef
		in    any
		want  any
	}{
		{meta.FieldDef{Type: meta.TypeText}, 12.0, "12"},
		{meta.FieldDef{Type: meta.TypeText}, true, "true"},
		{meta.FieldDef{Type: meta.TypeText}, nil, nil},
		{meta.FieldDef{Type: meta.TypeEmail}, " Ada@Example.ORG ", "ada@example.org"},
		{meta.FieldDef{Type: meta.TypeEmail}, "  ", nil},
		{meta.FieldDef{Type: meta.TypeURL}, " https://example.org/x ", "https://example.org/x"},
		{meta.FieldDef{Type: meta.TypeURL}, "", nil},
		{meta.FieldDef{Type: meta.TypeNumber}, "12.5", 12.5},
		{meta.FieldDef{Type: meta.TypeCurrency, Scale: ptr(2)}, 1.005001, 1.01},
		{meta.FieldDef{Type: meta.TypePercent, Scale: ptr(0)}, -2.5, -3.0},
		{meta.FieldDef{Type: meta.TypeCheckbox}, "yes", true},
		{meta.FieldDef{Type: meta.TypeCheckbox}, "maybe", false},
		{meta.FieldDef{Type: meta.TypeDate}, "2026-03-04T10:00:00Z", "2026-03-04"},
		{meta.FieldDef{Type: meta.TypeDatetime}, "2026-03-04T10:30", "2026-03-04T10:30:00Z"},
		{meta.FieldDef{Type: meta.TypeDatetime}, "2026-03-04T10:30:00+02:00", "2026-03-04T08:30:00Z"},
		{meta.FieldDef{Type: meta.TypePicklist, PicklistValues: picks}, "a", "a"},
		{meta.FieldDef{Type: meta.TypePicklist, PicklistValues: picks}, "", nil},
		{meta.FieldDef{Type: meta.TypePicklist, PicklistValues: picks, RestrictedPicklist: ptr(false)}, "zz", "zz"},
		{meta.FieldDef{Type: meta.TypePicklist}, "anything", "anything"},
		{meta.FieldDef{Type: meta.TypeMultipicklist, PicklistValues: picks}, []any{"a", "b"}, []any{"a", "b"}},
		{meta.FieldDef{Type: meta.TypeMultipicklist, PicklistValues: picks}, "a;b", []any{"a", "b"}},
		{meta.FieldDef{Type: meta.TypeMultipicklist, PicklistValues: picks}, "", []any{}},
		{meta.FieldDef{Type: meta.TypeReference}, "0f8fad5b-d9cb-469f-a165-70867728950e", "0F8FAD5B-D9CB-469F-A165-70867728950E"},
		{meta.FieldDef{Type: meta.TypeReference}, "", nil},
		{meta.FieldDef{Type: meta.TypeFormula}, "x", nil},
		{meta.FieldDef{Type: meta.TypeAutoNumber}, "x", nil},
	}
	for _, c := range cases {
		got, err := Coerce(c.in, c.field)
		if err != nil {
			t.Errorf("%s %v: %s", c.field.Type, c.in, err.Message)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %#v = %#v, want %#v", c.field.Type, c.in, got, c.want)
		}
	}
}

func TestCoerceSaysWhatIsWrong(t *testing.T) {
	picks := []meta.PicklistValue{{Value: "a", Label: "A", Active: true}, {Value: "old", Label: "Old"}}
	field := func(typ meta.FieldType) meta.FieldDef {
		return meta.FieldDef{APIName: "f", Label: "F", Type: typ, PicklistValues: picks}
	}
	cases := []struct {
		field meta.FieldDef
		in    any
		want  string
	}{
		{meta.FieldDef{APIName: "f", Label: "F", Type: meta.TypeText, MaxLength: ptr(3)}, "abcd", "F must be 3 characters or fewer"},
		{field(meta.TypeEmail), "ada", "F must be a valid email address"},
		{field(meta.TypeEmail), "ada@", "F must be a valid email address"},
		{field(meta.TypeEmail), "a@b@c", "F must be a valid email address"},
		{field(meta.TypeURL), "javascript:alert(1)", "F must be a web address starting with http:// or https://"},
		{field(meta.TypeNumber), "ten", "F must be a number"},
		{field(meta.TypeNumber), "NaN", "F must be a number"},
		{meta.FieldDef{APIName: "f", Label: "F", Type: meta.TypeNumber, MinValue: ptr(5.0)}, 4.0, "F must be at least 5"},
		{meta.FieldDef{APIName: "f", Label: "F", Type: meta.TypeNumber, MaxValue: ptr(5.5)}, 6.0, "F must be at most 5.5"},
		{field(meta.TypeDate), "03/04/2026", "F must be a date (YYYY-MM-DD)"},
		{field(meta.TypeDatetime), "soon", "F must be a date and time"},
		{field(meta.TypePicklist), "old", "old is not a valid value for F"},
		{field(meta.TypeMultipicklist), []any{"a", "zz"}, "zz is not a valid value for F"},
		{field(meta.TypeReference), "123", "F must reference a valid record"},
	}
	for _, c := range cases {
		_, err := Coerce(c.in, c.field)
		if err == nil || err.Message != c.want || *err.Field != "f" {
			t.Errorf("%s %v: %+v, want %q", c.field.Type, c.in, err, c.want)
		}
	}
}
