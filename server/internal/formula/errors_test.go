package formula

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// calls is a working call of every function, one argument to a slot, and
// which arguments it may leave unread.
var calls = map[string]struct {
	args   []string
	unread []int
}{
	"IF": {[]string{"TRUE", "1", "2"}, []int{2}}, "AND": {[]string{"TRUE", "TRUE"}, nil}, "OR": {[]string{"FALSE", "FALSE"}, nil},
	"NOT": {[]string{"TRUE"}, nil}, "ISBLANK": {[]string{"1"}, nil}, "ISNULL": {[]string{"1"}, nil}, "NOTBLANK": {[]string{"1"}, nil},
	"LEN": {[]string{"'a'"}, nil}, "UPPER": {[]string{"'a'"}, nil}, "LOWER": {[]string{"'a'"}, nil}, "TRIM": {[]string{"'a'"}, nil},
	"TEXT": {[]string{"'a'"}, nil}, "VALUE": {[]string{"'1'"}, nil},
	"CONTAINS": {[]string{"'ab'", "'a'"}, nil}, "STARTSWITH": {[]string{"'ab'", "'a'"}, nil}, "ENDSWITH": {[]string{"'ab'", "'a'"}, nil},
	"INCLUDES": {[]string{"'a;b'", "'a'"}, nil},
	"ABS":      {[]string{"1"}, nil}, "FLOOR": {[]string{"1"}, nil}, "CEILING": {[]string{"1"}, nil}, "ROUND": {[]string{"1", "2"}, nil},
	"COUNT": {[]string{"1"}, nil}, "SUM": {[]string{"1", "2"}, nil}, "AVG": {[]string{"1", "2"}, nil},
	"MIN": {[]string{"1", "2"}, nil}, "MAX": {[]string{"1", "2"}, nil}, "TODAY": {nil, nil}, "NOW": {nil, nil},
	"YEAR": {[]string{"'2026-01-02'"}, nil}, "MONTH": {[]string{"'2026-01-02'"}, nil}, "DAY": {[]string{"'2026-01-02'"}, nil},
	"DAYSBETWEEN": {[]string{"'2026-01-02'", "'2026-01-03'"}, nil}, "BLANKVALUE": {[]string{"''", "1"}, nil},
}

// An error inside a formula always comes out as an error, never as a blank
// or a wrong number, wherever it is.
func TestErrorsInsideAFormulaAreNeverLost(t *testing.T) {
	const broken = "(1/0)"
	fails := func(source string) {
		t.Helper()
		if got, err := Evaluate(source, Context{}); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("%s = %v, %v", source, got, err)
		}
	}
	for name, c := range calls {
		if got, err := Evaluate(name+"("+strings.Join(c.args, ", ")+")", Context{}); err != nil {
			t.Errorf("%s doesn't work: %v %v", name, got, err)
		}
		for i := range c.args {
			if slices.Contains(c.unread, i) {
				continue
			}
			args := slices.Clone(c.args)
			args[i] = broken
			fails(name + "(" + strings.Join(args, ", ") + ")")
		}
		tooMany := name + "(" + strings.Join(append(slices.Clone(c.args), "1", "1", "1"), ", ") + ")"
		if !slices.Contains([]string{"AND", "OR", "SUM", "AVG", "MIN", "MAX"}, name) {
			if _, err := Evaluate(tooMany, Context{}); err == nil {
				t.Errorf("%s ran", tooMany)
			}
		}
	}
	for _, op := range []string{"+", "-", "*", "/", "&", "==", "!=", "<", "<=", ">", ">="} {
		fails(broken + " " + op + " 1")
		fails("1 " + op + " " + broken)
	}
	fails(broken + " AND TRUE")
	fails("TRUE AND " + broken)
	fails("FALSE OR " + broken)
	fails("NOT " + broken)
	fails("-" + broken)
	for _, source := range []string{"'a' - 1", "1 - 'a'", "1 * 'a'", "ABS('a')", "SUM('a')", "SUM()", "-'a'"} {
		if got, err := Evaluate(source, Context{}); err == nil {
			t.Errorf("%s = %v", source, got)
		}
	}
}

// Every function the language knows is in the table above.
func TestEveryFunctionIsCheckedForErrors(t *testing.T) {
	source, err := os.ReadFile("evaluate.go")
	if err != nil {
		t.Fatal(err)
	}
	_, functions, _ := strings.Cut(string(source), "func callFunction(")
	functions, _, _ = strings.Cut(functions, "\n}\n")
	found := 0
	for _, line := range regexp.MustCompile(`(?m)^\tcase (.*):$`).FindAllStringSubmatch(functions, -1) {
		for _, name := range strings.Split(line[1], ", ") {
			found++
			if _, ok := calls[strings.Trim(name, `"`)]; !ok {
				t.Errorf("%s has no entry in calls", name)
			}
		}
	}
	if found < 20 {
		t.Errorf("found only %d functions", found)
	}
}

// A formula cut off or garbled anywhere is refused.
func TestUnfinishedFormulasAreRefused(t *testing.T) {
	for _, source := range []string{"", "NOT", "-", "(", "(1", "1 +", "1 <", "IF(", "IF(1,", "IF(1 2)", "1 AND", "NOT (", "- (", "1 2", "'a", "#", "(1 +)"} {
		if _, err := Parse(source); err == nil {
			t.Errorf("%q was accepted", source)
		}
		if _, err := Evaluate(source, Context{}); err == nil {
			t.Errorf("%q was worked out", source)
		}
	}
}

// A formula field that can't be worked out shows as blank rather than
// stopping the record from opening.
func TestABrokenFormulaFieldIsBlank(t *testing.T) {
	source := "1/0"
	schema := meta.ObjectSchema{APIName: "gift", Fields: []meta.FieldDef{
		{APIName: "share", Label: "Share", Type: meta.TypeFormula, Formula: &source}}}
	if got, ok := Computed(schema, nil, User{}, nil)["share"]; !ok || got != nil {
		t.Errorf("share = %v", got)
	}
	if paths := SourceRelationshipPaths("(a.b"); paths != nil {
		t.Errorf("read %v from text that isn't a formula", paths)
	}
}

func TestOddFormulasSayWhatIsWrong(t *testing.T) {
	for source, want := range map[string]string{"* 2": "unexpected operator", ", 2": "unexpected ','", "(1": "expected ')'"} {
		if _, err := Parse(source); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", source, err, want)
		}
	}
	if _, err := EvaluateExpr(nil, Context{}); err == nil {
		t.Error("worked out nothing")
	}
	if _, err := applyBinary("%", 1.0, 2.0); err == nil {
		t.Error("worked out an operator that doesn't exist")
	}
	gone := "gone"
	person := meta.ObjectSchema{APIName: "person", Label: "Person", Fields: []meta.FieldDef{{APIName: "team", Type: meta.TypeReference, ReferenceTo: &gone}}}
	for path, want := range map[string]string{"name": "not a relationship path", "team.name": "unknown object"} {
		if _, err := Resolve(path, person, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", path, err, want)
		}
	}
}
