package records

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestRunGivesRowsGroupsOrBoth(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	f.insert(t, "contact", meID, meta.Data{"name": "Cy", "account": f.mine}, 7)
	view := meta.NewViewDef("contact", []string{"name", "account.name"})
	view.Sorts = []meta.ViewSort{{Field: "account", Direction: meta.Asc}, {Field: "name", Direction: meta.Desc}}
	query := ListQuery{Sorts: view.Sorts}

	page, summary, err := s.Run(ctx, f.schemas["contact"], query, view)
	if err != nil || summary != nil {
		t.Fatal(summary, err)
	}
	var names []any
	for _, r := range page.Records {
		if r.Data["account"] == f.mine {
			names = append(names, r.Data["name"])
			if r.Data["account.name"] != "Acme" {
				t.Errorf("related column = %v", r.Data)
			}
		}
	}
	if len(page.Records) != 3 || len(names) != 2 || names[0] != "Cy" || names[1] != "Ann" {
		t.Errorf("rows = %v", names)
	}

	// Totals without grouping: the rows, and one totals row over them all.
	account := "account"
	view.Aggregates = []meta.ViewAggregate{{Function: meta.AggCount, Field: &account}}
	page, summary, err = s.Run(ctx, f.schemas["contact"], query, view)
	if err != nil || len(page.Records) != 3 || summary == nil || len(summary.Groups) != 0 ||
		summary.Total.Count != 3 || *summary.Total.Values["count:account"] != 3 {
		t.Fatalf("totals = %+v %+v %v", page, summary, err)
	}
	view.Aggregates = nil

	view.SummarizeBy = []string{"account"}
	page, summary, err = s.Run(ctx, f.schemas["contact"], query, view)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range summary.Groups {
		if *g.Keys[0] == f.mine && (g.Count != 2 || len(g.Records) != 2) {
			t.Errorf("group = %+v", g)
		}
	}
	if len(summary.Groups) != 2 || summary.Total.Count != 3 {
		t.Errorf("summary = %+v", summary)
	}

	view.ShowRows = false
	page, summary, err = s.Run(ctx, f.schemas["contact"], ListQuery{PageSize: 50}, view)
	if err != nil || len(page.Records) != 0 || page.Total != 3 || len(summary.Groups[0].Records)+len(summary.Groups[1].Records) != 0 {
		t.Errorf("groups only = %+v %+v %v", page, summary, err)
	}
}
