package objects

import (
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

const someGroup = "6F1C2E9A-0B7D-4C55-9E21-3A4B5C6D7E8F"

func sharedAccount(filters ...meta.ViewFilter) meta.ObjectSchema {
	s := account()
	s.Fields = append(s.Fields,
		meta.FieldDef{APIName: "worth", Label: "Worth", Type: meta.TypeFormula, Formula: ptr("revenue * 2")},
		meta.FieldDef{APIName: "pin", Label: "PIN", Type: meta.TypeText, Encrypted: true},
		meta.FieldDef{APIName: "since", Label: "Since", Type: meta.TypeDate})
	s.AccessRules = []meta.AccessRule{{APIName: "big", Label: "Big accounts", Groups: []string{someGroup},
		Access: meta.AccessRead, Filters: filters, Active: true}}
	return s
}

func TestAccessRulesFilterOnStoredFields(t *testing.T) {
	good := sharedAccount(
		meta.ViewFilter{Field: "revenue", Op: meta.OpGt, Value: 1000.0},
		meta.ViewFilter{Field: "ownerId", Op: meta.OpNotNull},
		meta.ViewFilter{Field: "since", Op: meta.OpLastDays, Value: 30.0})
	if err := Validate(good, nil, nil); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		schema meta.ObjectSchema
		want   string
	}{
		"formula":   {sharedAccount(meta.ViewFilter{Field: "worth", Op: meta.OpGt, Value: 1.0}), "a formula is worked out when read"},
		"encrypted": {sharedAccount(meta.ViewFilter{Field: "pin", Op: meta.OpEq, Value: "1"}), "which is encrypted"},
		"unknown":   {sharedAccount(meta.ViewFilter{Field: "nope", Op: meta.OpEq, Value: "1"}), "unknown field 'nope'"},
	}
	for name, c := range cases {
		if err := Validate(c.schema, nil, nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	noGroups := sharedAccount()
	noGroups.AccessRules[0].Groups = nil
	if err := Validate(noGroups, nil, nil); err == nil || !strings.Contains(err.Error(), "at least one group") {
		t.Errorf("no groups: %v", err)
	}
	twice := sharedAccount()
	twice.AccessRules = append(twice.AccessRules, twice.AccessRules[0])
	if err := Validate(twice, nil, nil); err == nil || !strings.Contains(err.Error(), "Duplicate access rule") {
		t.Errorf("twice: %v", err)
	}
}
