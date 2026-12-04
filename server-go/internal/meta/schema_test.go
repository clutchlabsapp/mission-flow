package meta

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestASchemaTakesSwiftsDefaults(t *testing.T) {
	var schema ObjectSchema
	err := json.Unmarshal([]byte(`{
		"apiName": "client", "label": "Client", "labelPlural": "Clients", "nameField": "name",
		"fields": [{"apiName": "name", "label": "Name", "type": "text"}]
	}`), &schema)
	if err != nil {
		t.Fatal(err)
	}
	if schema.SharingModel != SharingPublicRead || !schema.ShowInNavigation {
		t.Errorf("defaults: %+v", schema)
	}
	if schema.ValidationRules == nil {
		t.Error("validationRules should default to an empty list")
	}
	field := schema.Fields[0]
	if field.Required || field.Unique || field.Encrypted || !field.TracksHistory() {
		t.Errorf("field defaults: %+v", field)
	}
}

func TestOptionalSettingsStayOutOfTheJSON(t *testing.T) {
	encoded, _ := json.Marshal(FieldDef{APIName: "name", Label: "Name", Type: TypeText})
	got := string(encoded)
	want := `{"apiName":"name","label":"Name","type":"text","required":false,"unique":false,"indexed":false,"encrypted":false}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	// A default of false is a value, not an absence.
	encoded, _ = json.Marshal(FieldDef{APIName: "done", Label: "Done", Type: TypeCheckbox, DefaultValue: false})
	if !strings.Contains(string(encoded), `"defaultValue":false`) {
		t.Errorf("default false went missing: %s", encoded)
	}
}

func TestBadDefinitionsAreRefused(t *testing.T) {
	cases := map[string]string{
		`{"label": "Name", "type": "text"}`:                                 "apiName",
		`{"apiName": "x", "label": "X", "type": "hologram"}`:                "hologram",
		`{"apiName": "x", "label": "X", "type": "text", "required": "yes"}`: "",
	}
	for input, mention := range cases {
		var field FieldDef
		err := json.Unmarshal([]byte(input), &field)
		if err == nil {
			t.Errorf("%s: should not parse", input)
		} else if !strings.Contains(err.Error(), mention) {
			t.Errorf("%s: %v should mention %q", input, err, mention)
		}
	}
}

func TestARuleIsActiveUnlessSaidOtherwise(t *testing.T) {
	var rule ValidationRule
	if err := json.Unmarshal([]byte(`{"apiName":"r","label":"R","condition":"true","errorMessage":"no"}`), &rule); err != nil {
		t.Fatal(err)
	}
	if !rule.Active {
		t.Error("rules default to active")
	}
}

func TestWhatIsSearchable(t *testing.T) {
	stored := ObjectSchema{NameField: "name", Fields: []FieldDef{
		{APIName: "name", Type: TypeText}, {APIName: "city", Type: TypeText},
	}}
	if got := stored.SearchableFields(); len(got) != 1 || got[0].APIName != "name" {
		t.Errorf("a stored name is searched alone: %+v", got)
	}
	worked := ObjectSchema{NameField: "full", Fields: []FieldDef{
		{APIName: "full", Type: TypeFormula}, {APIName: "first", Type: TypeText},
		{APIName: "secret", Type: TypeText, Encrypted: true}, {APIName: "age", Type: TypeNumber},
	}}
	got := worked.SearchableFields()
	if len(got) != 1 || got[0].APIName != "first" {
		t.Errorf("a worked-out name searches the stored, unencrypted text fields: %+v", got)
	}
}

func TestWhichFieldsGetAnIndex(t *testing.T) {
	cases := map[bool]FieldDef{
		true:  {Type: TypeReference},
		false: {Type: TypeFormula, Indexed: true},
	}
	for want, field := range cases {
		if field.NeedsIndex() != want {
			t.Errorf("%+v: want %v", field, want)
		}
	}
	if !(FieldDef{Type: TypeText, Unique: true}).NeedsIndex() || !(FieldDef{Type: TypeAutoNumber}).NeedsIndex() {
		t.Error("unique fields and auto-numbers are always indexed")
	}
}
