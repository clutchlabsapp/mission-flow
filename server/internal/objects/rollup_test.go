package objects

import (
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// gift looks up an account, with an amount, a date and a status to filter.
func gift() meta.ObjectSchema {
	return meta.ObjectSchema{APIName: "gift", Label: "Gift", LabelPlural: "Gifts", NameField: "title",
		SharingModel: meta.SharingPublicRead, Fields: []meta.FieldDef{
			{APIName: "title", Label: "Title", Type: meta.TypeText},
			{APIName: "account", Label: "Account", Type: meta.TypeReference, ReferenceTo: ptr("account")},
			{APIName: "amount", Label: "Amount", Type: meta.TypeCurrency},
			{APIName: "given", Label: "Given", Type: meta.TypeDate},
			{APIName: "status", Label: "Status", Type: meta.TypePicklist, PicklistValues: []meta.PicklistValue{{Value: "paid", Active: true}}},
			{APIName: "note", Label: "Note", Type: meta.TypeText},
			{APIName: "double", Label: "Double", Type: meta.TypeFormula, Formula: ptr("amount * 2")},
		}}
}

func rollupField(name string, def meta.RollupDef) meta.FieldDef {
	return meta.FieldDef{APIName: name, Label: name, Type: meta.TypeRollup, Rollup: &def}
}

// withRollups is the account with roll-ups added, their result types
// filled the way the admin fills them.
func withRollups(fields ...meta.FieldDef) meta.ObjectSchema {
	s := account()
	s.LabelPlural = "Accounts"
	s.Fields = append(s.Fields, fields...)
	return FillRollupTypes(s, []meta.ObjectSchema{gift()})
}

func TestRollupsAreAccepted(t *testing.T) {
	s := withRollups(
		rollupField("gifts", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggCount}),
		rollupField("paid", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggSum, Field: ptr("amount"),
			Filters: []meta.ViewFilter{{Field: "status", Op: meta.OpEq, Value: "paid"}, {Field: "given", Op: meta.OpThisYear}}}),
		rollupField("first", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggFirst, Field: ptr("given"), OrderBy: ptr("given")}),
		rollupField("earliest", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggMin, Field: ptr("given")}),
		rollupField("lastStatus", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggLast, Field: ptr("status"), OrderBy: ptr("createdAt")}),
	)
	if err := Validate(s, nil, []meta.ObjectSchema{gift()}); err != nil {
		t.Fatal(err)
	}
	types := map[string]meta.FieldType{}
	for _, field := range s.RollupFields() {
		types[field.APIName] = field.ValueType()
	}
	if types["gifts"] != meta.TypeNumber || types["paid"] != meta.TypeCurrency || types["first"] != meta.TypeDate || types["earliest"] != meta.TypeDate || types["lastStatus"] != meta.TypePicklist {
		t.Errorf("result types = %v", types)
	}
	// The last status shows with the status field's choices.
	if last := s.Fields[len(s.Fields)-1].Rollup; len(last.ResultPicklistValues) != 1 || last.ResultPicklistValues[0].Value != "paid" {
		t.Errorf("last status picklist = %v", last.ResultPicklistValues)
	}
	if !s.Fields[len(s.Fields)-4].Rollup.Dated() || s.Fields[len(s.Fields)-3].Rollup.Dated() {
		t.Error("only the roll-up comparing with today is dated")
	}
}

func TestRollupsAreRefused(t *testing.T) {
	cases := map[string]struct {
		field meta.FieldDef
		want  string
	}{
		"unknown object":       {rollupField("x", meta.RollupDef{Object: "nope", Via: "account", Function: meta.AggCount}), "unknown object"},
		"not a lookup here":    {rollupField("x", meta.RollupDef{Object: "gift", Via: "title", Function: meta.AggCount}), "not a lookup from Gifts to Accounts"},
		"count with a field":   {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggCount, Field: ptr("amount")}), "takes no field"},
		"sum without a field":  {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggSum}), "needs a field"},
		"sum of text":          {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggSum, Field: ptr("note")}), "needs a number"},
		"sum of a date":        {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggAvg, Field: ptr("given")}), "needs a number"},
		"max of text":          {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggMax, Field: ptr("note")}), "date or date-time field"},
		"first without a date": {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggFirst, Field: ptr("note")}), "needs a date field"},
		"first by text":        {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggFirst, Field: ptr("note"), OrderBy: ptr("note")}), "date or date-time field to order by"},
		"first of a formula":   {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggFirst, Field: ptr("double"), OrderBy: ptr("given")}), "formula"},
		"sum with an order":    {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggSum, Field: ptr("amount"), OrderBy: ptr("given")}), "only for first or last"},
		"sum of a formula":     {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggSum, Field: ptr("double")}), "formula"},
		"filter on a formula": {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggCount,
			Filters: []meta.ViewFilter{{Field: "double", Op: meta.OpGt, Value: 1}}}), "formula"},
		"unknown filter field": {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggCount,
			Filters: []meta.ViewFilter{{Field: "nope", Op: meta.OpEq, Value: 1}}}), "unknown field"},
		"today on text": {rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggCount,
			Filters: []meta.ViewFilter{{Field: "note", Op: meta.OpToday}}}), "not a date"},
		"required": {func() meta.FieldDef {
			f := rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggCount})
			f.Required = true
			return f
		}(), "cannot be required"},
	}
	for name, c := range cases {
		err := Validate(withRollups(c.field), nil, []meta.ObjectSchema{gift()})
		if err == nil || !strings.Contains(api.ReasonOf(err), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}

// Removing a field a roll-up on another object uses is refused there.
func TestAChildCannotDropWhatARollupUses(t *testing.T) {
	parent := withRollups(rollupField("paid", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggSum, Field: ptr("amount")}))
	child := gift()
	child.Fields = child.Fields[:2] // drops amount and the rest
	err := Validate(child, ptr(gift()), []meta.ObjectSchema{parent})
	if err == nil || !strings.Contains(api.ReasonOf(err), "'paid' on Accounts counts Gifts") {
		t.Errorf("err = %v", err)
	}
}

// Roll-ups may chain, but not round in a circle.
func TestRollupsCannotLoop(t *testing.T) {
	// A tree of accounts: each totals its children's totals.
	s := account()
	s.LabelPlural = "Accounts"
	s.Fields = append(s.Fields,
		meta.FieldDef{APIName: "parent", Label: "Parent", Type: meta.TypeReference, ReferenceTo: ptr("account")},
		rollupField("total", meta.RollupDef{Object: "account", Via: "parent", Function: meta.AggSum, Field: ptr("total")}))
	s = FillRollupTypes(s, nil)
	if err := Validate(s, nil, nil); err == nil || !strings.Contains(api.ReasonOf(err), "can't work on themselves") {
		t.Errorf("err = %v", err)
	}
	// Counting child accounts reads no roll-up, so it is fine.
	s.Fields[len(s.Fields)-1] = rollupField("children", meta.RollupDef{Object: "account", Via: "parent", Function: meta.AggCount})
	s = FillRollupTypes(s, nil)
	if err := Validate(s, nil, nil); err != nil {
		t.Errorf("count of children: %v", err)
	}
}
