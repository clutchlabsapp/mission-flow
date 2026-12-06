package forms

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// priced is a weekly order priced from the records picked: each line's
// product has a price, and the customer a discount that every line reads.
const priced = `{"title":"Weekly order","sections":[{"fields":[
	{"apiName":"customer","label":"Customer","type":"reference","referenceTo":"person","hidden":true,
	 "lookup":{"expose":["discount"]}},
	{"apiName":"lines","label":"Lines","type":"repeat","fields":[
		{"apiName":"product","label":"Product","type":"reference","referenceTo":"product","lookup":{"expose":["price"," price "]}},
		{"apiName":"mon","label":"Monday","type":"number"},
		{"apiName":"amount","label":"Amount","type":"formula","formulaReturnType":"currency","scale":2,
		 "formula":"mon * product.price * (1 - customer.discount / 100)"}]},
	{"apiName":"total","label":"Total","type":"formula","formulaReturnType":"currency","formula":"SUM(lines.amount)"},
	{"apiName":"rate","label":"Rate","type":"formula","formulaReturnType":"percent","formula":"customer.discount"}]}]}`

func pricedForm(t *testing.T, source string) Form {
	t.Helper()
	var definition Definition
	if err := json.Unmarshal([]byte(source), &definition); err != nil {
		t.Fatal(err)
	}
	Normalize(&definition)
	return Form{Name: "Order", Slug: "order", IsActive: true, Definition: definition}
}

var shop = map[string]map[string]any{
	"person/11111111-1111-1111-1111-111111111111":  {"discount": 10.0, "notes": "secret"},
	"product/22222222-2222-2222-2222-22222222222A": {"price": 4.0, "cost": 1.0},
	"product/33333333-3333-3333-3333-33333333333B": {"price": 1.5},
}

func readShop(object, id string) map[string]any { return shop[object+"/"+id] }

func TestFormulasReadTheRecordsPicked(t *testing.T) {
	form := pricedForm(t, priced)
	if err := Validate(form); err != nil {
		t.Fatal(err)
	}
	if got := form.Definition.Sections[0].Fields[1].Fields[0].Lookup.Expose; len(got) != 1 {
		t.Errorf("expose not tidied: %q", got)
	}
	input := map[string]any{"lines": []any{
		map[string]any{"product": "22222222-2222-2222-2222-22222222222a", "mon": 3.0}, map[string]any{"product": "33333333-3333-3333-3333-33333333333B", "mon": 2.0}, map[string]any{"mon": 1.0},
	}}
	data, err := Answers(form.Definition, input, Prefill{"customer": "11111111-1111-1111-1111-111111111111"}, readShop)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(data)
	// Rows read their own product and the form's customer; the total adds
	// the rows up; nothing read through a lookup is saved by its own name.
	want := `{"customer":"11111111-1111-1111-1111-111111111111","lines":[{"amount":10.8,"mon":3,"product":"22222222-2222-2222-2222-22222222222A"},{"amount":2.7,"mon":2,"product":"33333333-3333-3333-3333-33333333333B"},{"amount":0,"mon":1}],"rate":10,"total":13.5}`
	if string(encoded) != want {
		t.Errorf("saved %s", encoded)
	}

	// Nothing picked, or no way to read records, reads as blank.
	data, err = Answers(form.Definition, input, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if data["total"] != 0.0 || data["rate"] != nil {
		t.Errorf("blank: %v", data)
	}
}

func TestFormulasReadOnlyWhatALookupLetsThem(t *testing.T) {
	for source, want := range map[string]string{
		strings.Replace(priced, `product.price *`, `product.cost *`, 1):                          "reads 'product.cost', which it cannot see",
		strings.Replace(priced, `"formula":"customer.discount"`, `"formula":"product.price"`, 1): "reads 'product.price', which it cannot see",
		// A row field named customer hides the form's customer in each row.
		strings.Replace(priced, `{"apiName":"mon"`, `{"apiName":"customer","label":"Who","type":"text"},{"apiName":"mon"`, 1): "reads 'customer.discount', which it cannot see",
	} {
		if err := Validate(pricedForm(t, source)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}

func TestALookupLetsFormulasReadOnlyFieldsItCanSend(t *testing.T) {
	schemas := map[string]meta.ObjectSchema{
		"person": {APIName: "person", Label: "Person", NameField: "name", Fields: []meta.FieldDef{
			{APIName: "name", Label: "Name", Type: meta.TypeText},
			{APIName: "discount", Label: "Discount", Type: meta.TypePercent},
			{APIName: "notes", Label: "Notes", Type: meta.TypeText, Encrypted: true}}},
		"product": {APIName: "product", Label: "Product", NameField: "name", Fields: []meta.FieldDef{
			{APIName: "name", Label: "Name", Type: meta.TypeText},
			{APIName: "price", Label: "Price", Type: meta.TypeCurrency}}},
	}
	if err := CheckLookups(pricedForm(t, priced).Definition, schemas); err != nil {
		t.Fatal(err)
	}
	for expose, want := range map[string]string{
		`"expose":["missing"]`: "which is not a field on Person",
		`"expose":["notes"]`:   "which is sealed",
	} {
		source := strings.Replace(priced, `"expose":["discount"]`, expose, 1)
		if err := CheckLookups(pricedForm(t, source).Definition, schemas); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}
