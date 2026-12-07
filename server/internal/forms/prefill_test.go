package forms

import (
	"encoding/json"
	"testing"
)

// bakery is a weekly order: a hidden customer, a note with a default, and
// lines of products with a quantity a day and a total.
func bakery(t *testing.T) Definition {
	t.Helper()
	var definition Definition
	err := json.Unmarshal([]byte(`{"title":"Weekly order","sections":[{"fields":[
		{"apiName":"customer","label":"Customer","type":"text","hidden":true},
		{"apiName":"note","label":"Note","type":"text","defaultValue":"None"},
		{"apiName":"lines","label":"Lines","type":"repeat","fields":[
			{"apiName":"product","label":"Product","type":"text"},
			{"apiName":"mon","label":"Monday","type":"number","defaultValue":1},
			{"apiName":"tue","label":"Tuesday","type":"number"}]},
		{"apiName":"loaves","label":"Loaves","type":"formula","formula":"SUM(lines.mon)","formulaReturnType":"number"}]}]}`), &definition)
	if err != nil {
		t.Fatal(err)
	}
	Normalize(&definition)
	return definition
}

func TestAPrefillTakesTheDefaultsPlace(t *testing.T) {
	saved := func(input map[string]any, prefill Prefill) string {
		t.Helper()
		data, err := Answers(bakery(t), input, prefill, nil)
		if err != nil {
			t.Fatal(err)
		}
		encoded, _ := json.Marshal(data)
		return string(encoded)
	}
	prefill := Prefill{"customer": "C-17", "note": "Back door", "loaves": 99,
		"lines": []any{map[string]any{"product": "Rye", "mon": 4.0, "tue": 2.0}, map[string]any{"product": "Bagel"}}}

	// Nothing sent: the hidden customer, the note and the rows come from the
	// link; a row field the link left out takes its own default, and the
	// calculation is worked out, not taken from the link.
	if got := saved(map[string]any{}, prefill); got != `{"customer":"C-17","lines":[{"mon":4,"product":"Rye","tue":2},{"mon":1,"product":"Bagel"}],"loaves":5,"note":"Back door"}` {
		t.Errorf("prefilled: %s", got)
	}
	// What is sent wins, blank and an empty list of rows included; a value
	// sent for the hidden customer is not taken.
	if got := saved(map[string]any{"customer": "C-99", "note": "", "lines": []any{}}, prefill); got != `{"customer":"C-17","loaves":0}` {
		t.Errorf("sent: %s", got)
	}
	// Without a link, the defaults stand.
	if got := saved(map[string]any{}, nil); got != `{"loaves":0,"note":"None"}` {
		t.Errorf("no prefill: %s", got)
	}
	// A blank prefill, or rows that are not rows, are ignored rather than
	// refused.
	if got := saved(map[string]any{}, Prefill{"note": "", "lines": "Rye"}); got != `{"loaves":0,"note":"None"}` {
		t.Errorf("wrong kinds: %s", got)
	}
}
