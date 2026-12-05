package forms

import (
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// A calculated question is one the form works out from the other answers,
// such as a total, rather than one the person answers. It is a formula
// field: Formula says how, and FormulaReturnType what kind of answer it
// gives. A repeating question's columns may be calculated too, row by row.

// CalculatedTypes are the kinds of answer a calculation may give.
var CalculatedTypes = map[meta.FieldType]bool{
	meta.TypeText: true, meta.TypeNumber: true, meta.TypeCurrency: true,
	meta.TypePercent: true, meta.TypeCheckbox: true, meta.TypeDate: true,
}

// IsCalculated is true for a question or column the form works out.
func IsCalculated(field meta.FieldDef) bool { return field.Type == meta.TypeFormula }

func hasCalculatedColumns(field meta.FieldDef) bool {
	for _, column := range field.Fields {
		if IsCalculated(column) {
			return true
		}
	}
	return false
}

// Calculate returns the answers with every calculation worked out. answers
// holds each question's answer, blank when it is not asked. Each row's
// calculated columns come first, reading that row and the questions people
// answer; then the calculated questions in order, each reading the answers,
// any column of a repeating question, as in items.total, and the
// calculated questions above it. A calculation that fails is blank.
func Calculate(definition Definition, answers map[string]any) map[string]any {
	questions := definition.Questions()
	result := make(map[string]any, len(answers))
	answered := map[string]any{}
	for _, q := range questions {
		result[q.APIName] = answers[q.APIName]
		if !IsCalculated(q.FieldDef) {
			answered[q.APIName] = answers[q.APIName]
		}
	}
	for _, q := range questions {
		if q.Type == meta.TypeRepeat && hasCalculatedColumns(q.FieldDef) {
			result[q.APIName] = calculateRows(q.FieldDef, answers[q.APIName], answered)
		}
	}
	for _, q := range questions {
		if !IsCalculated(q.FieldDef) {
			continue
		}
		result[q.APIName] = calculate(q.FieldDef, result)
	}
	return result
}

// calculateRows works out a repeating question's calculated columns in each
// row. The rows are copied, not changed.
func calculateRows(field meta.FieldDef, value any, answered map[string]any) any {
	rows, ok := value.([]any)
	if !ok {
		return value
	}
	out := make([]any, len(rows))
	for i, item := range rows {
		row, _ := item.(map[string]any)
		fields := make(map[string]any, len(answered)+len(field.Fields))
		for name, answer := range answered {
			fields[name] = answer
		}
		delete(fields, field.APIName)
		copied := make(map[string]any, len(row)+len(field.Fields))
		for _, column := range field.Fields {
			fields[column.APIName] = row[column.APIName]
			if v, ok := row[column.APIName]; ok && !IsCalculated(column) {
				copied[column.APIName] = v
			}
		}
		for _, column := range field.Fields {
			if !IsCalculated(column) {
				continue
			}
			v := calculate(column, fields)
			fields[column.APIName] = v
			if v != nil {
				copied[column.APIName] = v
			}
		}
		out[i] = copied
	}
	return out
}

// calculate works out one calculation and gives its answer in its kind.
func calculate(field meta.FieldDef, fields map[string]any) any {
	if field.Formula == nil {
		return nil
	}
	value, err := formula.Evaluate(*field.Formula, formula.Context{Fields: fields})
	if err != nil {
		return nil
	}
	as := field
	as.Type = meta.TypeNumber
	if field.FormulaReturnType != nil {
		as.Type = *field.FormulaReturnType
	}
	as.MinValue, as.MaxValue, as.MaxLength = nil, nil, nil
	settled, problem := records.Coerce(value, as)
	if problem != nil {
		return nil
	}
	return settled
}

// checkCalculations: every calculation parses, reads only what it may, and
// works on a blank form.
func checkCalculations(definition Definition) error {
	questions := definition.Questions()
	answered := map[string]bool{}
	for _, q := range questions {
		if !IsCalculated(q.FieldDef) {
			answered[q.APIName] = true
		}
	}
	// Each row reads its own columns and the questions people answer.
	for _, q := range questions {
		if q.Type != meta.TypeRepeat {
			continue
		}
		readable := map[string]string{}
		for name := range answered {
			if name != q.APIName {
				readable[name] = ""
			}
		}
		for _, column := range q.Fields {
			if !IsCalculated(column) {
				readable[column.APIName] = ""
			}
		}
		for _, column := range q.Fields {
			if !IsCalculated(column) {
				continue
			}
			if err := checkCalculation(column, q.Label, readable, laterColumns(q.FieldDef, column.APIName)); err != nil {
				return err
			}
			readable[column.APIName] = ""
		}
	}
	// A calculated question reads the answers, the columns of repeating
	// questions, and the calculated questions above it.
	readable := map[string]string{}
	for name := range answered {
		readable[name] = ""
	}
	for _, q := range questions {
		for _, column := range q.Fields {
			readable[q.APIName+"."+column.APIName] = ""
		}
	}
	later := map[string]string{}
	for _, q := range questions {
		if IsCalculated(q.FieldDef) {
			later[q.APIName] = q.Label
		}
	}
	for _, q := range questions {
		if !IsCalculated(q.FieldDef) {
			continue
		}
		delete(later, q.APIName)
		if err := checkCalculation(q.FieldDef, "", readable, later); err != nil {
			return err
		}
		readable[q.APIName] = ""
	}
	return nil
}

func laterColumns(field meta.FieldDef, after string) map[string]string {
	later := map[string]string{}
	seen := false
	for _, column := range field.Fields {
		if seen && IsCalculated(column) {
			later[column.APIName] = column.Label
		}
		seen = seen || column.APIName == after
	}
	return later
}

// checkCalculation checks one calculation. in names the repeating question
// a column belongs to; later holds the calculations below it, by name, with
// their labels.
func checkCalculation(field meta.FieldDef, in string, readable, later map[string]string) error {
	label := "'" + field.Label + "'"
	if in != "" {
		label += " in '" + in + "'"
	}
	if field.Formula == nil || strings.TrimSpace(*field.Formula) == "" {
		return fail("Calculation %s needs a formula", label)
	}
	if field.FormulaReturnType != nil && !CalculatedTypes[*field.FormulaReturnType] {
		return fail("Calculation %s cannot give a %s answer", label, *field.FormulaReturnType)
	}
	expr, err := formula.Parse(*field.Formula)
	if err != nil {
		return fail("Calculation %s: %s", label, err.Error())
	}
	names := make([]string, 0)
	for name := range formula.Identifiers(expr) {
		names = append(names, name)
	}
	sort.Strings(names)
	fields := map[string]any{}
	for name := range readable {
		if !strings.Contains(name, ".") {
			fields[name] = nil
		}
	}
	for _, name := range names {
		if _, ok := readable[name]; ok {
			continue
		}
		switch {
		case name == field.APIName:
			return fail("Calculation %s cannot read its own answer", label)
		case later[name] != "":
			return fail("Calculation %s reads '%s', which is worked out after it; move '%s' above it", label, later[name], later[name])
		}
		return fail("Calculation %s reads '%s', which it cannot see", label, name)
	}
	if _, err := formula.EvaluateExpr(expr, formula.Context{Fields: fields}); err != nil {
		return fail("Calculation %s: %s", label, err.Error())
	}
	return nil
}
