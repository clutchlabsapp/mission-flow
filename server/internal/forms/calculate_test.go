package forms

import (
	"encoding/json"
	"strings"
	"testing"
)

// order is a form with line items: each row works out its own amount, the
// form totals the rows, and a question is asked only for large orders.
func order(t *testing.T) Form {
	t.Helper()
	var definition Definition
	err := json.Unmarshal([]byte(`{"title":"Order","sections":[{"fields":[
		{"apiName":"discount","label":"Discount","type":"percent"},
		{"apiName":"items","label":"Items","type":"repeat","fields":[
			{"apiName":"qty","label":"Qty","type":"number"},
			{"apiName":"price","label":"Price","type":"currency"},
			{"apiName":"amount","label":"Amount","type":"formula","formula":"qty * price","formulaReturnType":"currency","scale":2}]},
		{"apiName":"count","label":"Lines","type":"formula","formula":"COUNT(items)"},
		{"apiName":"total","label":"Total","type":"formula","formula":"SUM(items.amount) * (1 - discount / 100)","formulaReturnType":"currency","scale":2},
		{"apiName":"bulk","label":"Bulk","type":"formula","formula":"total >= 100","formulaReturnType":"checkbox"},
		{"apiName":"delivery","label":"Delivery date","type":"date","hiddenWhen":"NOT(bulk)"}]}]}`), &definition)
	if err != nil {
		t.Fatal(err)
	}
	form := Form{Name: "Order", Slug: "order", IsActive: true, Definition: definition}
	Normalize(&form.Definition)
	return form
}

func TestOrderFormIsValid(t *testing.T) {
	if err := Validate(order(t)); err != nil {
		t.Fatal(err)
	}
}

func TestAnswersWorkOutCalculations(t *testing.T) {
	definition := order(t).Definition
	input := map[string]any{
		"discount": 10.0, "total": 1.0, "count": 99.0, "delivery": "2027-01-02",
		"items": []any{
			map[string]any{"qty": 3.0, "price": 40.0, "amount": 1.0},
			map[string]any{"qty": "1", "price": 0.333},
		},
	}
	data, err := Answers(definition, input, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(data)
	// What was sent for the calculations is ignored; the total is over 100,
	// so the delivery date is asked and kept.
	want := `{"bulk":true,"count":2,"delivery":"2027-01-02","discount":10,"items":[{"amount":120,"price":40,"qty":3},{"amount":0.33,"price":0.333,"qty":1}],"total":108.3}`
	if string(encoded) != want {
		t.Errorf("got  %s\nwant %s", encoded, want)
	}

	input["items"] = []any{map[string]any{"qty": 1.0, "price": 5.0}}
	data, _ = Answers(definition, input, nil, nil)
	if _, kept := data["delivery"]; kept || data["bulk"] != false || data["total"] != 4.5 {
		t.Errorf("small order: %v", data)
	}
}

func TestValidateRefusesCalculationsThatCannotWork(t *testing.T) {
	question := func(f *Form, i int) *Question { return &f.Definition.Sections[0].Fields[i] }
	column := func(f *Form, i int) *string { return question(f, 1).Fields[i].Formula }
	set := func(p *string, v string) { *p = v }
	cases := map[string]struct {
		change func(*Form)
		want   string
	}{
		"no formula":  {func(f *Form) { set(question(f, 2).Formula, " ") }, "Calculation 'Lines' needs a formula"},
		"bad syntax":  {func(f *Form) { set(question(f, 2).Formula, "COUNT(") }, "Calculation 'Lines': Syntax error"},
		"later":       {func(f *Form) { set(question(f, 3).Formula, "bulk") }, "reads 'Bulk', which is worked out after it"},
		"itself":      {func(f *Form) { set(question(f, 3).Formula, "total + 1") }, "cannot read its own answer"},
		"unknown":     {func(f *Form) { set(question(f, 3).Formula, "tax") }, "reads 'tax', which it cannot see"},
		"bad column":  {func(f *Form) { set(question(f, 3).Formula, "SUM(items.cost)") }, "reads 'items.cost'"},
		"row reads":   {func(f *Form) { set(column(f, 2), "total") }, "'Amount' in 'Items' reads 'total'"},
		"row answers": {func(f *Form) { set(column(f, 2), "qty * price * (1 - discount / 100)") }, ""},
		"kind": {func(f *Form) {
			kind := question(f, 1).Type
			question(f, 2).FormulaReturnType = &kind
		}, "cannot give a repeat answer"},
	}
	for name, c := range cases {
		form := order(t)
		c.change(&form)
		got := reason(Validate(form))
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestNormalizeTidiesCalculations(t *testing.T) {
	var definition Definition
	json.Unmarshal([]byte(`{"title":"T","sections":[{"fields":[
		{"apiName":"total","label":"Total","type":"formula","formula":"1","required":true,"defaultValue":"2"}]}]}`), &definition)
	Normalize(&definition)
	q := definition.Sections[0].Fields[0]
	if q.Required || q.DefaultValue != nil || q.FormulaReturnType == nil || *q.FormulaReturnType != "number" {
		t.Errorf("got %+v", q.FieldDef)
	}
}
