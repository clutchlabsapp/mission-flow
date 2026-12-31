package records

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

func describeGroups(groups []Group) string {
	var parts []string
	for _, g := range groups {
		var keys []string
		for _, k := range g.Keys {
			if k == nil {
				keys = append(keys, "-")
			} else {
				keys = append(keys, *k)
			}
		}
		part := strings.Join(keys, "/") + fmt.Sprintf(":%d", g.Count)
		if sum, ok := g.Values["sum:amount"]; ok {
			if sum == nil {
				part += " sum=null"
			} else {
				part += " sum=" + groupNumber(*sum)
			}
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ", ")
}

func TestSummariesGroupAndTotalInSQL(t *testing.T) {
	d := testDB(t)
	seedDeals(t, d)
	amount := "amount"
	s := Summarizer{Schema: deals, Caller: &auth.Context{IsAdmin: true}, Query: Query{Schema: deals, Dialect: Dialect{Flavor: d.Flavor}}}
	where := sqlq.Text("object_api_name = 'deal'")
	view := meta.NewViewDef("deal", nil)
	view.SummarizeBy = []string{"stage"}
	view.Aggregates = []meta.ViewAggregate{{Function: meta.AggCount}, {Function: meta.AggSum, Field: &amount}, {Function: meta.AggAvg, Field: &amount}}
	summary, err := s.Run(context.Background(), d.Read, view, where)
	if err != nil {
		t.Fatal(err)
	}
	if got := describeGroups(summary.Groups); got != "-:1 sum=null, lost:1 sum=5, new:2 sum=1100, won:1 sum=250.5" {
		t.Errorf("groups = %s", got)
	}
	if got := describeGroups([]Group{summary.Total}); got != ":5 sum=1355.5" || *summary.Total.Values["avg:amount"] != 338.875 {
		t.Errorf("total = %s %v", got, summary.Total.Values)
	}

	view.SummarizeBy = []string{"won", "stage"}
	summary, err = s.Run(context.Background(), d.Read, view, where)
	if err != nil {
		t.Fatal(err)
	}
	if got := describeGroups(summary.Groups); got != "false/-:1 sum=null, false/lost:1 sum=5, false/won:1 sum=250.5, true/new:2 sum=1100" {
		t.Errorf("two levels = %s", got)
	}

	page := []Record{
		{ID: "c", Data: meta.Data{"won": nil, "stage": "lost"}},
		{ID: "e", Data: meta.Data{"won": true, "stage": "new"}},
	}
	bucketed := Bucket(page, summary.Groups, view, deals)
	if len(bucketed[1].Records) != 1 || bucketed[1].Records[0].ID != "c" || len(bucketed[3].Records) != 1 || len(bucketed[0].Records) != 0 {
		t.Errorf("bucketed = %+v", bucketed)
	}

	// Grouped by owner, each record goes under its own owner, which the
	// record carries beside its fields.
	ana, ben := "ANA", "BEN"
	view.SummarizeBy = []string{"ownerId"}
	byOwner := Bucket([]Record{{ID: "a", OwnerID: &ana}, {ID: "b", OwnerID: &ben}, {ID: "c", OwnerID: &ana}},
		[]Group{{Keys: []*string{&ana}}, {Keys: []*string{&ben}}}, view, deals)
	if len(byOwner[0].Records) != 2 || len(byOwner[1].Records) != 1 || byOwner[1].Records[0].ID != "b" {
		t.Errorf("by owner = %+v", byOwner)
	}
}

func TestSummariesRefuseWhatCannotBeGrouped(t *testing.T) {
	name, secret, stage := "score", "secret", "stage"
	hiddenFrom := &auth.Context{Permissions: meta.PermissionSet{Fields: map[string]meta.FieldAccess{"deal.amount": meta.FieldHidden}}}
	s := Summarizer{Schema: deals, Caller: hiddenFrom, Query: Query{Schema: deals}}
	cases := []struct {
		by   []string
		agg  []meta.ViewAggregate
		want string
		code int
	}{
		{[]string{"a", "b", "c"}, nil, "A view can be summarized by at most 2 fields", http.StatusBadRequest},
		{[]string{"tags"}, nil, "'Tags' holds several values, so it cannot be used to summarize by", http.StatusBadRequest},
		{[]string{"amount"}, nil, "You cannot see 'Amount'", http.StatusForbidden},
		{nil, []meta.ViewAggregate{{Function: meta.AggSum}}, "SUM needs a field", http.StatusBadRequest},
		{nil, []meta.ViewAggregate{{Function: meta.AggSum, Field: &stage}}, "SUM needs a number field, and 'stage' is not one", http.StatusBadRequest},
		{nil, []meta.ViewAggregate{{Function: meta.AggCount, Field: &secret}}, "'Secret' is encrypted, so it cannot be used to total", http.StatusBadRequest},
	}
	for _, c := range cases {
		view := meta.NewViewDef("deal", nil)
		view.SummarizeBy, view.Aggregates = c.by, c.agg
		if view.SummarizeBy == nil {
			view.SummarizeBy = []string{}
		}
		err := s.Validate(view)
		if err == nil || err.Error() != c.want || status(err) != c.code {
			t.Errorf("%v %v: %v", c.by, c.agg, err)
		}
	}
	ok := meta.NewViewDef("deal", nil)
	ok.SummarizeBy = []string{"createdAt"}
	if err := s.Validate(ok); err != nil {
		t.Errorf("system column: %v", err)
	}
	// A formula is worked out rather than refused.
	ok.SummarizeBy = []string{"score"}
	ok.Aggregates = []meta.ViewAggregate{{Function: meta.AggMax, Field: &name}}
	if err := s.Validate(ok); err != nil {
		t.Errorf("formula: %v", err)
	}
}
