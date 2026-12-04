package meta

import (
	"encoding/json"
	"testing"
)

func TestViewsTakeSwiftsDefaults(t *testing.T) {
	var view ViewDef
	if err := json.Unmarshal([]byte(`{"objectApiName":"person","columns":["name"],"sorts":[{"field":"name"}]}`), &view); err != nil {
		t.Fatal(err)
	}
	if view.RowLimit != 500 || !view.ShowRows || view.Sorts[0].Direction != Asc || view.Filters == nil {
		t.Errorf("defaults: %+v", view)
	}
	encoded, _ := json.Marshal(NewViewDef("person", []string{"name"}))
	want := `{"objectApiName":"person","columns":["name"],"filters":[],"sorts":[],"rowLimit":500,"summarizeBy":[],"aggregates":[],"showRows":true}`
	if string(encoded) != want {
		t.Errorf("got  %s\nwant %s", encoded, want)
	}
}

func TestAggregateKeys(t *testing.T) {
	amount := "amount"
	if got := (ViewAggregate{Function: AggSum, Field: &amount}).Key(); got != "sum:amount" {
		t.Error(got)
	}
	if got := (ViewAggregate{Function: AggCount}).Key(); got != "count" {
		t.Error(got)
	}
}
