package forms

import (
	"encoding/json"
	"testing"
)

// shipment works out a shipping address from the billing one, and each line's
// price from its product, until someone answers them.
func shipment(t *testing.T) Definition {
	t.Helper()
	var definition Definition
	err := json.Unmarshal([]byte(`{"title":"Order","sections":[{"fields":[
		{"apiName":"billing","label":"Billing","type":"text"},
		{"apiName":"shipping","label":"Shipping","type":"text","defaultFormula":"billing"},
		{"apiName":"label","label":"Label","type":"text","hidden":true,"defaultFormula":"'To: ' & shipping"},
		{"apiName":"lines","label":"Lines","type":"repeat","fields":[
			{"apiName":"product","label":"Product","type":"text"},
			{"apiName":"price","label":"Price","type":"currency","defaultFormula":"IF(product = 'pen', 2, 5)"},
			{"apiName":"total","label":"Total","type":"formula","formula":"price * 2","formulaReturnType":"currency"}]}]}]}`), &definition)
	if err != nil {
		t.Fatal(err)
	}
	Normalize(&definition)
	return definition
}

func TestCalculatedDefaultsFollowTheAnswersUntilTyped(t *testing.T) {
	answers := func(input map[string]any) string {
		data, err := Answers(shipment(t), input, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		encoded, _ := json.Marshal(data)
		return string(encoded)
	}
	// Left blank, shipping follows billing, and the hidden label follows
	// shipping; each row's price follows its product.
	got := answers(map[string]any{"billing": "1 Main St", "lines": []any{
		map[string]any{"product": "pen"}, map[string]any{"product": "book", "price": 7.0},
	}})
	want := `{"billing":"1 Main St","label":"To: 1 Main St","lines":[{"price":2,"product":"pen","total":4},{"price":7,"product":"book","total":14}],"shipping":"1 Main St"}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	// Cleared, shipping stays blank rather than taking the default again.
	got = answers(map[string]any{"billing": "1 Main St", "shipping": ""})
	if want := `{"billing":"1 Main St","label":"To: "}`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	// Typed in, shipping is what was typed.
	got = answers(map[string]any{"billing": "1 Main St", "shipping": "2 Side Rd"})
	if want := `{"billing":"1 Main St","label":"To: 2 Side Rd","shipping":"2 Side Rd"}`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestCalculatedDefaultsAreChecked(t *testing.T) {
	for source, want := range map[string]string{
		"shipping & 'x'": "The default on 'Shipping' cannot read its own answer",
		"nope":           "The default on 'Shipping' reads 'nope', which it cannot see",
	} {
		definition := shipment(t)
		definition.Sections[0].Fields[1].DefaultFormula = &source
		if got := reason(Validate(Form{Name: "O", Slug: "order", Definition: definition})); got != want {
			t.Errorf("%s: got %q", source, got)
		}
	}
	if err := Validate(Form{Name: "O", Slug: "order", Definition: shipment(t)}); err != nil {
		t.Errorf("a good form: %v", err)
	}
}
