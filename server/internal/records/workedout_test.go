package records

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// pledgeNames is the names of a page's records, in order.
func pledgeNames(page Page) string {
	var names []string
	for _, r := range page.Records {
		names = append(names, meta.DisplayString(r.Data["name"]))
	}
	return strings.Join(names, ",")
}

func TestViewsWorkOutFormulaFields(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	raw := `{"apiName":"pledge","label":"Pledge","labelPlural":"Pledges","nameField":"name","sharingModel":"publicReadWrite","fields":[
		{"apiName":"name","label":"Name","type":"text"},
		{"apiName":"amount","label":"Amount","type":"number"},
		{"apiName":"account","label":"Account","type":"reference","referenceTo":"account"},
		{"apiName":"net","label":"Net","type":"formula","formula":"amount - 5","formulaReturnType":"number"},
		{"apiName":"big","label":"Big","type":"formula","formula":"amount >= 100"},
		{"apiName":"due","label":"Due","type":"formula","formula":"TODAY()","formulaReturnType":"date"},
		{"apiName":"accountName","label":"Account name","type":"formula","formula":"account.name","formulaReturnType":"text"}]}`
	var schema meta.ObjectSchema
	if err := json.Unmarshal([]byte(raw), &schema); err != nil {
		t.Fatal(err)
	}
	f.schemas["pledge"] = schema
	exec(t, f.d, `INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, $2, $3, $4)`, db.NewID(), "pledge", raw, true)
	for i, p := range []meta.Data{
		{"name": "Ada", "amount": 300.0, "account": f.mine},
		{"name": "Bea", "amount": 40.0, "account": f.theirs},
		{"name": "Cal", "amount": 120.0, "account": f.theirs},
		{"name": "Dee", "amount": 8.0},
		{"name": "Eve", "amount": 100.0, "account": f.mine},
	} {
		f.insert(t, "pledge", meID, p, 10+i)
	}
	full := meta.ObjectPermission{Create: true, Read: true, Edit: true, Delete: true}
	s := f.as(meID, map[string]meta.ObjectPermission{"account": full, "pledge": full})
	run := func(query ListQuery, view meta.ViewDef) (Page, *Summary) {
		t.Helper()
		page, summary, err := s.Run(ctx, schema, query, view)
		if err != nil {
			t.Fatal(err)
		}
		return page, summary
	}
	view := meta.NewViewDef("pledge", []string{"name", "net"})

	// A formula filter, beside a stored one the database applies.
	page, _ := run(ListQuery{SortField: "name", Filters: []meta.ViewFilter{
		{Field: "net", Op: meta.OpGt, Value: 50.0}, {Field: "name", Op: meta.OpNe, Value: "Cal"}}}, view)
	if got := pledgeNames(page); got != "Ada,Eve" || page.Total != 2 || page.CheckedOnly != 0 {
		t.Errorf("net > 50 and not Cal = %s (%d)", got, page.Total)
	}
	// Under other logic the stored filter's result is read beside each record.
	page, _ = run(ListQuery{SortField: "name", FilterLogic: "1 OR 2", Filters: []meta.ViewFilter{
		{Field: "big", Op: meta.OpEq, Value: true}, {Field: "name", Op: meta.OpEq, Value: "Dee"}}}, view)
	if got := pledgeNames(page); got != "Ada,Cal,Dee,Eve" {
		t.Errorf("big or Dee = %s", got)
	}
	// Dates a formula gives compare with today.
	page, _ = run(ListQuery{Filters: []meta.ViewFilter{{Field: "due", Op: meta.OpToday}}}, view)
	if page.Total != 5 {
		t.Errorf("due today = %d", page.Total)
	}
	// A formula reading a record the caller cannot see reads blank, so it
	// cannot be found by that record's values.
	page, _ = run(ListQuery{Filters: []meta.ViewFilter{{Field: "accountName", Op: meta.OpEq, Value: "Globex"}}}, view)
	if page.Total != 0 {
		t.Errorf("found by a hidden account's name: %s", pledgeNames(page))
	}

	// Sorting by a formula, a page at a time.
	page, _ = run(ListQuery{Page: 2, PageSize: 2, Sorts: []meta.ViewSort{{Field: "net", Direction: meta.Desc}}}, view)
	if got := pledgeNames(page); got != "Eve,Bea" || page.Total != 5 {
		t.Errorf("page 2 by net = %s", got)
	}

	// Grouping by a formula and totalling one.
	net := "net"
	grouped := view
	grouped.SummarizeBy = []string{"big"}
	grouped.Aggregates = []meta.ViewAggregate{{Function: meta.AggSum, Field: &net}}
	page, summary := run(ListQuery{}, grouped)
	if summary == nil || len(summary.Groups) != 2 || *summary.Total.Values["sum:net"] != 543 {
		t.Fatalf("summary = %+v", summary)
	}
	for _, g := range summary.Groups {
		want := map[string]float64{"false": 38, "true": 505}[*g.Keys[0]]
		if *g.Values["sum:net"] != want || len(g.Records) != g.Count {
			t.Errorf("group %s = %v, %d rows of %d", *g.Keys[0], *g.Values["sum:net"], len(g.Records), g.Count)
		}
	}
	if count, err := s.Count(ctx, schema, ListQuery{Filters: []meta.ViewFilter{{Field: "big", Op: meta.OpEq, Value: false}}}); err != nil || count != 2 {
		t.Errorf("count of small = %d %v", count, err)
	}

	// Past the limit the answer comes from the first records in the view's
	// order, and says so.
	workedOutLimit = 3
	defer func() { workedOutLimit = MaxWorkedOut }()
	page, _ = run(ListQuery{SortField: "name", Filters: []meta.ViewFilter{{Field: "net", Op: meta.OpGt, Value: 0.0}}}, view)
	if got := pledgeNames(page); got != "Ada,Bea,Cal" || page.CheckedOnly != 3 {
		t.Errorf("limited = %s, checked only %d", got, page.CheckedOnly)
	}
}
