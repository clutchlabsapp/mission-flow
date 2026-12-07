package forms

import (
	"encoding/json"
	"testing"
)

// signup has a hidden source that tags every entry, a phone number that is
// required only for people who want a call, a usually-hidden question that
// a formula can show, and rows whose fields have rules of their own.
func signup(t *testing.T) Definition {
	t.Helper()
	var definition Definition
	err := json.Unmarshal([]byte(`{"title":"Sign up","sections":[{"fields":[
		{"apiName":"source","label":"Source","type":"text","hidden":true,"defaultValue":"web"},
		{"apiName":"call","label":"Call me","type":"checkbox","width":6},
		{"apiName":"phone","label":"Phone","type":"phone","width":6,"requiredWhen":"call"},
		{"apiName":"why","label":"Why","type":"text","hidden":true,"hiddenWhen":"NOT(call)","required":true,"requiredWhen":"nope +"},
		{"apiName":"guests","label":"Guests","type":"repeat","fields":[
			{"apiName":"name","label":"Name","type":"text","required":true},
			{"apiName":"child","label":"Child","type":"checkbox"},
			{"apiName":"age","label":"Age","type":"number","hiddenWhen":"NOT(child)","requiredWhen":"child"},
			{"apiName":"meal","label":"Meal","type":"text","hidden":true,"defaultValue":"standard"}]}]}]}`), &definition)
	if err != nil {
		t.Fatal(err)
	}
	Normalize(&definition)
	return definition
}

func TestRulesValidate(t *testing.T) {
	definition := signup(t)
	// A required-when that does not parse is refused on save.
	if got := reason(Validate(Form{Name: "S", Slug: "sign-up", Definition: definition})); got != "Required when on 'Why': Syntax error: unexpected end of expression" {
		t.Errorf("got %q", got)
	}
}

func TestHiddenFieldsKeepOnlyTheirDefaults(t *testing.T) {
	data, err := Answers(signup(t), map[string]any{
		"source": "typed", "call": false, "why": "typed too",
		"guests": []any{
			map[string]any{"name": "Ann", "age": 40.0, "meal": "fish"},
			map[string]any{"name": " "},
		},
	}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(data)
	// The hidden source keeps its default, not what was typed; why is
	// hidden, so dropped; Ann is not a child, so her age is dropped; her meal
	// is hidden, so it is the default; the blank row is dropped.
	want := `{"call":false,"guests":[{"meal":"standard","name":"Ann"}],"source":"web"}`
	if string(encoded) != want {
		t.Errorf("got  %s\nwant %s", encoded, want)
	}
}

func TestFormulasOverrideTheTickBoxes(t *testing.T) {
	_, err := Answers(signup(t), map[string]any{
		"call": true,
		"guests": []any{
			map[string]any{"name": "Bo", "child": true},
			map[string]any{"child": true},
		},
	}, nil, nil)
	// call shows why, which is required by its tick box because its
	// required-when fails; call makes phone required; a child needs an age;
	// a row with only a tick in it is still a row, and needs a name.
	want := "Phone is required; Why is required; Guests row 1: Age is required; Guests row 2: Name is required; Guests row 2: Age is required"
	if got := reason(err); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	visible := Visible(signup(t), map[string]any{"call": true}, nil, nil)
	if visible["source"] || !visible["why"] || !visible["phone"] {
		t.Errorf("visible %v", visible)
	}
}
