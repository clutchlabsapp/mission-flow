package meta

import (
	"encoding/json"
	"testing"
)

// Every setting read from JSON refuses a value of the wrong kind rather
// than taking it as blank.
func TestSettingsOfTheWrongKindAreRefused(t *testing.T) {
	for name, c := range map[string]struct {
		into   any
		good   string
		broken []string
	}{
		"picklist option":   {&PicklistValue{}, `{"value":"a","label":"A","active":true}`, []string{`{"value":7,"label":"A","active":true}`, `{"label":"A"}`, `[]`}},
		"roll-up":           {&RollupDef{}, `{"object":"gift","via":"person","function":"count"}`, []string{`{"object":7,"via":"person","function":"count"}`, `7`}},
		"validation rule":   {&ValidationRule{}, `{"apiName":"a","label":"A","condition":"TRUE","errorMessage":"no"}`, []string{`{"apiName":7,"label":"A","condition":"TRUE","errorMessage":"no"}`, `7`}},
		"access rule":       {&AccessRule{}, `{"apiName":"a","label":"A","groups":[],"access":"read"}`, []string{`{"apiName":7,"label":"A","groups":[],"access":"read"}`, `7`}},
		"layout field":      {&LayoutFieldRef{}, `{"fieldApiName":"a"}`, []string{`{"fieldApiName":7}`, `7`}},
		"layout section":    {&LayoutSection{}, `{"label":"A","fields":[]}`, []string{`{"label":7,"fields":[]}`, `7`}},
		"related list":      {&RelatedList{}, `{"label":"A","childObject":"gift","viaField":"person","columns":[]}`, []string{`{"label":7,"childObject":"gift","viaField":"person","columns":[]}`, `7`}},
		"layout":            {&LayoutDef{}, `{"sections":[]}`, []string{`{"sections":7}`, `7`}},
		"filter":            {&ViewFilter{}, `{"field":"a","op":"eq"}`, []string{`{"field":7,"op":"eq"}`, `7`}},
		"sort":              {&ViewSort{}, `{"field":"a"}`, []string{`{"field":7}`, `7`}},
		"total":             {&ViewAggregate{}, `{"function":"count"}`, []string{`{"function":7}`, `7`}},
		"view":              {&ViewDef{}, `{"objectApiName":"gift","columns":[]}`, []string{`{"objectApiName":7,"columns":[]}`, `7`}},
		"object":            {&ObjectSchema{}, `{"apiName":"a","label":"A","labelPlural":"As","nameField":"n","fields":[]}`, []string{`{"apiName":7,"label":"A","labelPlural":"As","nameField":"n","fields":[]}`, `7`}},
		"field":             {&FieldDef{}, `{"apiName":"a","label":"A","type":"text"}`, []string{`{"apiName":7,"label":"A","type":"text"}`, `{"apiName":"a","label":"A","type":7}`, `7`}},
		"permissions":       {&PermissionSet{}, `{"objects":{},"fields":{}}`, []string{`{"objects":7}`, `7`}},
		"object permission": {&ObjectPermission{}, `{"read":true}`, []string{`{"read":7}`, `7`}},
	} {
		if err := json.Unmarshal([]byte(c.good), c.into); err != nil {
			t.Errorf("%s: %s: %v", name, c.good, err)
		}
		for _, text := range c.broken {
			if err := json.Unmarshal([]byte(text), c.into); err == nil {
				t.Errorf("%s: %s was accepted", name, text)
			}
		}
	}
}
