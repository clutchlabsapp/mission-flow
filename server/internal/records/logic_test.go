package records

import (
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

func TestCombineFilters(t *testing.T) {
	clauses := []sqlq.Frag{sqlq.Text("a = ?", 1), sqlq.Text("b = ?", 2), sqlq.Text("c = ?", 3)}
	cases := []struct{ logic, want string }{
		{"", "(a = $1) AND (b = $2) AND (c = $3)"},
		{"1 AND (2 OR 3)", "(a = $1) AND ((b = $2) OR (c = $3))"},
		{"not 1 or 2", "(NOT (a = $1)) OR (b = $2)"},
		{"1 && 2 || 3", "((a = $1) AND (b = $2)) OR (c = $3)"},
	}
	for _, c := range cases {
		got, err := CombineFilters(clauses, c.logic)
		if err != nil {
			t.Errorf("%q: %v", c.logic, err)
			continue
		}
		if sql, _ := got.Build(); sql != c.want {
			t.Errorf("%q = %q, want %q", c.logic, sql, c.want)
		}
	}
	for logic, reason := range map[string]string{
		"4":       "Filter logic references filter 4, which does not exist",
		"0":       "Filter logic references filter 0, which does not exist",
		"(1 OR 2": "Invalid filter logic: expected ')'",
		"1 2":     "Invalid filter logic",
		"1 AND":   "Invalid filter logic",
		"1; DROP": "Invalid filter logic",
	} {
		if _, err := CombineFilters(clauses, logic); err == nil || err.Error() != reason {
			t.Errorf("%q: %v, want %q", logic, err, reason)
		}
	}
	if got, _ := CombineFilters(nil, "1"); !got.IsEmpty() {
		t.Error("no clauses should combine to nothing")
	}
}

func TestMatchFiltersReadsLogicAsTheDatabaseDoes(t *testing.T) {
	results := []bool{true, false, true}
	for logic, want := range map[string]bool{
		"":                  false,
		"1 AND 3":           true,
		"1 AND (2 OR 3)":    true,
		"2 OR NOT 1":        false,
		"NOT 2 && (1 || 2)": true,
	} {
		if got, err := MatchFilters(results, logic); err != nil || got != want {
			t.Errorf("%q: got %v, %v", logic, got, err)
		}
	}
	if ok, err := MatchFilters(nil, ""); !ok || err != nil {
		t.Errorf("no filters: %v %v", ok, err)
	}
	for _, bad := range []string{"1 AND 4", "1 AND (2", "1 2"} {
		if err := CheckLogic(3, bad); err == nil {
			t.Errorf("%q passed", bad)
		}
	}
}
