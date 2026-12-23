package forms

import (
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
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

func hasCalculatedColumns(q Question) bool {
	for _, column := range q.Fields {
		if IsCalculated(column.FieldDef) {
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
//
// Formulas also read what lookups let them of the records picked, as
// customer.discount, read with records; the result holds those too, by
// the same names.
func Calculate(definition Definition, answers map[string]any, read Records) map[string]any {
	questions := definition.Questions()
	result := make(map[string]any, len(answers))
	answered := answeredWith(questions, answers, read)
	for _, q := range questions {
		result[q.APIName] = answers[q.APIName]
	}
	reach(result, topReaching(questions), read)
	for _, q := range questions {
		if q.Type == meta.TypeRepeat && hasCalculatedColumns(q) {
			result[q.APIName] = calculateRows(q, answers[q.APIName], answered, read)
		}
	}
	for _, q := range questions {
		if IsCalculated(q.FieldDef) {
			result[q.APIName] = calculate(q.FieldDef, result)
		}
	}
	return result
}

// answeredOnly is the answers to the questions people answer, leaving out
// the calculated ones.
func answeredOnly(questions []Question, answers map[string]any) map[string]any {
	answered := map[string]any{}
	for _, q := range questions {
		if !IsCalculated(q.FieldDef) {
			answered[q.APIName] = answers[q.APIName]
		}
	}
	return answered
}

// answeredWith is answeredOnly with what the lookup questions let formulas
// read of the records picked.
func answeredWith(questions []Question, answers map[string]any, read Records) map[string]any {
	answered := answeredOnly(questions, answers)
	reach(answered, topReaching(questions), read)
	return answered
}

// rowFields is what a row's formulas read: the questions people answer,
// apart from the repeating question itself, with what their lookups let
// formulas read; and the row's own columns, with what its lookups do. A
// row field hides a question of the same name.
func rowFields(q Question, row map[string]any, answered map[string]any, read Records) map[string]any {
	fields := make(map[string]any, len(answered)+len(q.Fields))
	for name, answer := range answered {
		fields[name] = answer
	}
	delete(fields, q.APIName)
	unshadow(fields, q.APIName)
	for _, column := range q.Fields {
		unshadow(fields, column.APIName)
		fields[column.APIName] = row[column.APIName]
	}
	reach(fields, rowReaching(q), read)
	return fields
}

// calculateRows works out a repeating question's calculated columns in each
// row. The rows are copied, not changed.
func calculateRows(q Question, value any, answered map[string]any, read Records) any {
	rows, ok := value.([]any)
	if !ok {
		return value
	}
	out := make([]any, len(rows))
	for i, item := range rows {
		row, _ := item.(map[string]any)
		out[i] = calculateRow(q, row, answered, read)
	}
	return out
}

// calculateRow is one row with its calculated columns worked out in order.
func calculateRow(q Question, row map[string]any, answered map[string]any, read Records) map[string]any {
	fields := rowFields(q, row, answered, read)
	copied := make(map[string]any, len(q.Fields))
	for _, column := range q.Fields {
		if v, ok := row[column.APIName]; ok && v != nil && !IsCalculated(column.FieldDef) {
			copied[column.APIName] = v
		}
	}
	for _, column := range q.Fields {
		if !IsCalculated(column.FieldDef) {
			continue
		}
		v := calculate(column.FieldDef, fields)
		fields[column.APIName] = v
		if v != nil {
			copied[column.APIName] = v
		}
	}
	return copied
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

// checkCalculations: every calculation has a formula and a kind of answer,
// and its formula reads only what it may: a row's calculation reads its
// row's other columns, the ones before it if calculated, and the questions
// people answer; a calculated question reads the answers, the columns of
// repeating questions, and the calculated questions above it.
func checkCalculations(definition Definition) error {
	questions := definition.Questions()
	for _, q := range questions {
		if q.Type != meta.TypeRepeat {
			continue
		}
		readable := rowScope(questions, q)
		later := map[string]string{}
		for _, column := range q.Fields {
			if IsCalculated(column.FieldDef) {
				later[column.APIName] = column.Label
			}
		}
		for _, column := range q.Fields {
			if !IsCalculated(column.FieldDef) {
				continue
			}
			delete(later, column.APIName)
			label := "Calculation '" + column.Label + "' in '" + q.Label + "'"
			if err := checkCalculation(column.FieldDef, label, readable, later); err != nil {
				return err
			}
		}
	}
	readable := topScope(questions)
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
		if err := checkCalculation(q.FieldDef, "Calculation '"+q.Label+"'", readable, later); err != nil {
			return err
		}
	}
	return nil
}

func checkCalculation(field meta.FieldDef, label string, readable scope, later map[string]string) error {
	if field.Formula == nil || strings.TrimSpace(*field.Formula) == "" {
		return api.BadRequest("%s needs a formula", label)
	}
	if field.FormulaReturnType != nil && !CalculatedTypes[*field.FormulaReturnType] {
		return api.BadRequest("%s cannot give a %s answer", label, *field.FormulaReturnType)
	}
	return checkExpr(label, *field.Formula, field.APIName, readable, later)
}
