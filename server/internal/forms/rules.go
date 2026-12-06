package forms

import (
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// topScope is every name a question's formulas may read: every question,
// calculations included, and each column of a repeating question as
// rows.column.
func topScope(questions []Question) map[string]bool {
	readable := map[string]bool{}
	for _, q := range questions {
		readable[q.APIName] = true
		for _, column := range q.Fields {
			readable[q.APIName+"."+column.APIName] = true
		}
	}
	return readable
}

// rowScope is every name a row's formulas may read: the questions people
// answer, apart from the repeating question itself, and the row's columns.
func rowScope(questions []Question, q Question) map[string]bool {
	readable := map[string]bool{}
	for _, other := range questions {
		if other.APIName != q.APIName && !IsCalculated(other.FieldDef) {
			readable[other.APIName] = true
		}
	}
	for _, column := range q.Fields {
		readable[column.APIName] = true
	}
	return readable
}

// checkExpr checks one formula: it parses, reads only names in readable and
// not self, and works on a blank form. later holds the calculations below
// it, by name, with their labels, for a clearer refusal. what names the
// formula in messages, as "Calculation 'Total'".
func checkExpr(what, source, self string, readable map[string]bool, later map[string]string) error {
	expr, err := formula.Parse(source)
	if err != nil {
		return fail("%s: %s", what, err.Error())
	}
	names := make([]string, 0)
	for name := range formula.Identifiers(expr) {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		switch {
		case name == self || strings.HasPrefix(name, self+"."):
			return fail("%s cannot read its own answer", what)
		case later[name] != "":
			return fail("%s reads '%s', which is worked out after it; move '%s' above it", what, later[name], later[name])
		case !readable[name]:
			return fail("%s reads '%s', which it cannot see", what, name)
		}
	}
	fields := map[string]any{}
	for name := range readable {
		if !strings.Contains(name, ".") {
			fields[name] = nil
		}
	}
	if _, err := formula.EvaluateExpr(expr, formula.Context{Fields: fields}); err != nil {
		return fail("%s: %s", what, err.Error())
	}
	return nil
}

// checkRules checks every hidden-when and required-when formula. A
// question's may read any question but itself, and the columns of
// repeating questions; a column's reads what that row's calculations read.
func checkRules(definition Definition) error {
	questions := definition.Questions()
	top := topScope(questions)
	for _, q := range questions {
		if err := checkRuleFormulas(q.Rules, "'"+q.Label+"'", q.APIName, top); err != nil {
			return err
		}
		if q.Type != meta.TypeRepeat {
			continue
		}
		row := rowScope(questions, q)
		for _, column := range q.Fields {
			if err := checkRuleFormulas(column.Rules, "'"+column.Label+"' in '"+q.Label+"'", column.APIName, row); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkRuleFormulas(rules Rules, label, self string, readable map[string]bool) error {
	if rules.HiddenWhen != nil {
		if err := checkExpr("Hidden when on "+label, *rules.HiddenWhen, self, readable, nil); err != nil {
			return err
		}
	}
	if rules.RequiredWhen != nil {
		if err := checkExpr("Required when on "+label, *rules.RequiredWhen, self, readable, nil); err != nil {
			return err
		}
	}
	if rules.DefaultFormula != nil {
		if err := checkExpr("The default on "+label, *rules.DefaultFormula, self, readable, nil); err != nil {
			return err
		}
	}
	return nil
}

// decide is a tick box a formula can override: with no formula, or one
// that fails, the tick box stands.
func decide(ticked bool, when *string, fields map[string]any) bool {
	if when == nil {
		return ticked
	}
	value, err := formula.Evaluate(*when, formula.Context{Fields: fields})
	if err != nil {
		return ticked
	}
	return formula.Truthy(value)
}
