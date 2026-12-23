package forms

import (
	"slices"
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// A scope is every name a formula may read. Each is true when a blank
// form holds it as a name of its own, and false for a column of a repeating
// question, rows.column, which is read through its rows.
type scope map[string]bool

// reachable adds what lookups let formulas read, as lookup.field.
func (s scope) reachable(lookups []reaching) {
	for _, l := range lookups {
		for _, name := range l.fields {
			s[l.name+"."+name] = true
		}
	}
}

// topScope is every name a question's formulas may read: every question,
// calculations included, each column of a repeating question as
// rows.column, and what lookup questions let formulas read.
func topScope(questions []Question) scope {
	readable := scope{}
	for _, q := range questions {
		readable[q.APIName] = true
		for _, column := range q.Fields {
			readable[q.APIName+"."+column.APIName] = false
		}
	}
	readable.reachable(topReaching(questions))
	return readable
}

// rowScope is every name a row's formulas may read: the questions people
// answer, apart from the repeating question itself, and the row's columns,
// each with what its lookups let formulas read. A row field hides a
// question of the same name.
func rowScope(questions []Question, q Question) scope {
	readable := scope{}
	var lookups []reaching
	for _, other := range questions {
		if other.APIName != q.APIName && !IsCalculated(other.FieldDef) {
			readable[other.APIName] = true
		}
	}
	for _, l := range topReaching(questions) {
		if l.name != q.APIName && !slices.ContainsFunc(q.Fields, func(c Column) bool { return c.APIName == l.name }) {
			lookups = append(lookups, l)
		}
	}
	for _, column := range q.Fields {
		readable[column.APIName] = true
	}
	readable.reachable(append(lookups, rowReaching(q)...))
	return readable
}

// checkExpr checks one formula: it parses, reads only names in readable and
// not self, and works on a blank form. later holds the calculations below
// it, by name, with their labels, for a clearer refusal. what names the
// formula in messages, as "Calculation 'Total'".
func checkExpr(what, source, self string, readable scope, later map[string]string) error {
	expr, err := formula.Parse(source)
	if err != nil {
		return api.BadRequest("%s: %s", what, err.Error())
	}
	names := make([]string, 0)
	for name := range formula.Identifiers(expr) {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		switch {
		case name == self || strings.HasPrefix(name, self+"."):
			return api.BadRequest("%s cannot read its own answer", what)
		case later[name] != "":
			return api.BadRequest("%s reads '%s', which is worked out after it; move '%s' above it", what, later[name], later[name])
		default:
			if _, ok := readable[name]; !ok {
				return api.BadRequest("%s reads '%s', which it cannot see", what, name)
			}
		}
	}
	fields := map[string]any{}
	for name, own := range readable {
		if own {
			fields[name] = nil
		}
	}
	if _, err := formula.EvaluateExpr(expr, formula.Context{Fields: fields}); err != nil {
		return api.BadRequest("%s: %s", what, err.Error())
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

func checkRuleFormulas(rules Rules, label, self string, readable scope) error {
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
