package forms

import (
	"fmt"
	"reflect"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// An entry is worked through the way the page shows it. Each field is shown
// unless hidden: by its tick box, or by its hidden-when formula, which
// overrides the tick box. A shown field holds what was sent for it, blank
// included, or its default when nothing was; a hidden one holds only its
// default, so a hidden field
// can still tag every entry, and nothing typed into a field that was then
// hidden is kept. Calculations are always worked out, shown or not.
//
// A default can be a formula over the other answers; it follows them until
// something is sent for the field, and what was sent wins.
//
// A link can prefill the form (see Prefill). A prefilled value takes the
// place of its field's default, so a hidden field holds it too; prefilled
// rows are a repeating question's rows until others are sent.
//
// Hiding a field or working out a default can change what other formulas
// see, so it repeats until nothing changes. Rows work the same way inside
// each row, reading that row and the questions people answer.
//
// The web app works this out the same way, so what a person sees is what
// is saved.

// worked is a submission worked through.
type worked struct {
	visible map[string]bool
	// values is each question's value as it would be saved.
	values map[string]any
	// rows is every row sent for each repeating question, in order, blank
	// ones included.
	rows map[string][]workedRow
}

type workedRow struct {
	visible map[string]bool
	values  map[string]any
	// blank is a row nobody typed anything into; it is not kept.
	blank bool
}

// typed is an answer as its field reads it, or blank if it does not fit
// or is empty.
func typed(value any, field meta.FieldDef) any {
	coerced, problem := records.Coerce(value, field)
	if problem != nil || meta.IsBlank(coerced) {
		return nil
	}
	return coerced
}

// defaultOf is the field's default: fixed, or worked out from fields, the
// answers as they stand. One that fails or does not fit is blank.
func defaultOf(field meta.FieldDef, rules Rules, fields map[string]any) any {
	if rules.DefaultFormula == nil {
		return typed(field.DefaultValue, field)
	}
	value, err := formula.Evaluate(*rules.DefaultFormula, formula.Context{Fields: fields})
	if err != nil {
		return nil
	}
	return typed(value, field)
}

// answerOf is what was sent for a field, or its default when nothing was:
// a field sent blank was cleared on purpose, and stays blank.
func answerOf(raw map[string]any, given map[string]any, field meta.FieldDef, rules Rules, fields map[string]any) any {
	if _, sent := raw[field.APIName]; sent {
		return given[field.APIName]
	}
	return defaultOf(field, rules, fields)
}

// Prefill is what a link fills a form in with: answers by question name,
// and for a repeating question a list of rows, each a set of answers by
// row field name. It comes from whoever made the link, so it is no more
// trusted than anything typed.
type Prefill map[string]any

// prefilled is each prefilled answer that fits its question. Calculations
// and repeating questions are left out, and so is anything blank or of the
// wrong kind, so the field keeps its own default.
func (p Prefill) prefilled(questions []Question) map[string]any {
	out := map[string]any{}
	for _, q := range questions {
		if IsCalculated(q.FieldDef) || q.Type == meta.TypeRepeat {
			continue
		}
		if value := typed(p[q.APIName], q.FieldDef); value != nil {
			out[q.APIName] = value
		}
	}
	return out
}

// rows is the prefilled rows of a repeating question, or nil when there
// are none or they are not a list of sets of answers.
func (p Prefill) rows(question string) []any {
	list, ok := p[question].([]any)
	if !ok {
		return nil
	}
	for _, item := range list {
		if _, isRow := item.(map[string]any); !isRow {
			return nil
		}
	}
	return list
}

// rowsOf is the rows sent for a repeating question, or its prefilled ones
// when none were.
func rowsOf(input map[string]any, prefill Prefill, question string) any {
	if value, sent := input[question]; sent {
		return value
	}
	if rows := prefill.rows(question); rows != nil {
		return rows
	}
	return nil
}

// rounds bounds the working through: hiding fields and working out
// defaults can each change what the next round sees.
func rounds(fields int) int { return 2*fields + 2 }

func notBlank(value any) bool { return value != false && !meta.IsBlank(value) }

// work works a submission through, reading what lookups let formulas read
// with records.
func work(definition Definition, input map[string]any, prefill Prefill, read Records) worked {
	read = read.cached()
	questions := definition.Questions()
	prefilled := prefill.prefilled(questions)
	start := func(q Question, fields map[string]any) any {
		if value, ok := prefilled[q.APIName]; ok {
			return value
		}
		return defaultOf(q.FieldDef, q.Rules, fields)
	}
	given := map[string]any{}
	for _, q := range questions {
		if !IsCalculated(q.FieldDef) && q.Type != meta.TypeRepeat {
			given[q.APIName] = typed(input[q.APIName], q.FieldDef)
		}
	}
	visible := map[string]bool{}
	for _, q := range questions {
		visible[q.APIName] = !q.Hidden
	}
	result := worked{visible: visible, rows: map[string][]workedRow{}, values: map[string]any{}}
	for range rounds(len(questions)) {
		before := result.values
		answers := map[string]any{}
		for _, q := range questions {
			if IsCalculated(q.FieldDef) || q.Type == meta.TypeRepeat {
				continue
			}
			if _, sent := input[q.APIName]; sent && visible[q.APIName] {
				answers[q.APIName] = given[q.APIName]
			} else {
				answers[q.APIName] = start(q, before)
			}
		}
		for _, q := range questions {
			if q.Type != meta.TypeRepeat {
				continue
			}
			rows := workRows(q, rowsOf(input, prefill, q.APIName), answeredWith(questions, answers, read), read)
			result.rows[q.APIName] = rows
			var kept []any
			for _, row := range rows {
				if !row.blank {
					kept = append(kept, row.values)
				}
			}
			if visible[q.APIName] && len(kept) > 0 {
				answers[q.APIName] = kept
			} else {
				answers[q.APIName] = nil
			}
		}
		fields := Calculate(definition, answers, read)
		result.values = fields
		changed := !reflect.DeepEqual(before, fields)
		for _, q := range questions {
			shown := !decide(q.Hidden, q.HiddenWhen, fields)
			if shown != visible[q.APIName] {
				visible[q.APIName] = shown
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	return result
}

// workRows works through each row sent for a repeating question.
func workRows(q Question, value any, answered map[string]any, read Records) []workedRow {
	list, _ := value.([]any)
	rows := make([]workedRow, len(list))
	for i, item := range list {
		raw, _ := item.(map[string]any)
		rows[i] = workRow(q, raw, answered, read)
	}
	return rows
}

func workRow(q Question, raw map[string]any, answered map[string]any, read Records) workedRow {
	given := map[string]any{}
	row := workedRow{visible: map[string]bool{}, blank: true}
	for _, column := range q.Fields {
		row.visible[column.APIName] = !column.Hidden
		if IsCalculated(column.FieldDef) {
			continue
		}
		given[column.APIName] = typed(raw[column.APIName], column.FieldDef)
		if notBlank(given[column.APIName]) {
			row.blank = false
		}
	}
	row.values = map[string]any{}
	for range rounds(len(q.Fields)) {
		before := row.values
		seen := rowFields(q, before, answered, read)
		values := map[string]any{}
		for _, column := range q.Fields {
			if IsCalculated(column.FieldDef) {
				continue
			}
			if row.visible[column.APIName] {
				values[column.APIName] = answerOf(raw, given, column.FieldDef, column.Rules, seen)
			} else {
				values[column.APIName] = defaultOf(column.FieldDef, column.Rules, seen)
			}
		}
		row.values = calculateRow(q, values, answered, read)
		fields := rowFields(q, row.values, answered, read)
		changed := !reflect.DeepEqual(before, row.values)
		for _, column := range q.Fields {
			shown := !decide(column.Hidden, column.HiddenWhen, fields)
			if shown != row.visible[column.APIName] {
				row.visible[column.APIName] = shown
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	return row
}

// Visible is which questions are shown, given the answers sent.
func Visible(definition Definition, input map[string]any, prefill Prefill, read Records) map[string]bool {
	return work(definition, input, prefill, read).visible
}

// Answers checks a submission and returns what to save: each shown
// question's answer in its field's form, each hidden question's default, and
// every calculation. Anything else sent is ignored, calculations included.
// Every problem is reported at once. records reads what lookups let
// formulas read of the records picked.
func Answers(definition Definition, input map[string]any, prefill Prefill, read Records) (meta.Data, error) {
	questions := definition.Questions()
	read = read.cached()
	w := work(definition, input, prefill, read)
	var errs []api.FieldError
	problem := func(q Question, format string, args ...any) {
		name := q.APIName
		errs = append(errs, api.FieldError{Field: &name, Message: fmt.Sprintf(format, args...)})
	}
	for _, q := range questions {
		if !w.visible[q.APIName] || IsCalculated(q.FieldDef) {
			continue
		}
		if q.Type == meta.TypeRepeat {
			checkRows(q, rowsOf(input, prefill, q.APIName), w, answeredWith(questions, w.values, read), read, problem)
			continue
		}
		value, given := input[q.APIName]
		if !given {
			value = w.values[q.APIName]
		}
		coerced, wrong := records.Coerce(value, q.FieldDef)
		if wrong != nil {
			problem(q, "%s", wrong.Message)
			continue
		}
		if decide(q.Required, q.RequiredWhen, w.values) && blank(coerced, q.FieldDef) {
			problem(q, "%s is required", q.Label)
		}
	}
	if len(errs) > 0 {
		return nil, api.ValidationFailure{Errors: errs}
	}
	data := meta.Data{}
	for _, q := range questions {
		if value := w.values[q.APIName]; value != nil {
			data[q.APIName] = value
		}
	}
	return data, nil
}

// checkRows checks a shown repeating question's rows: each row's shown
// fields as their own fields would be, required ones answered, and no more
// rows than allowed.
func checkRows(q Question, value any, w worked, answered map[string]any, read Records, problem func(Question, string, ...any)) {
	if value != nil {
		if _, isList := value.([]any); !isList {
			problem(q, "%s must be a list of rows", q.Label)
			return
		}
	}
	list, _ := value.([]any)
	kept := 0
	for i, item := range list {
		raw, isRow := item.(map[string]any)
		if !isRow {
			problem(q, "%s row %d must be a set of values", q.Label, i+1)
			continue
		}
		row := w.rows[q.APIName][i]
		if row.blank {
			continue
		}
		kept++
		fields := rowFields(q, row.values, answered, read)
		for _, column := range q.Fields {
			if !row.visible[column.APIName] || IsCalculated(column.FieldDef) {
				continue
			}
			v, given := raw[column.APIName]
			if !given {
				v = row.values[column.APIName]
			}
			coerced, wrong := records.Coerce(v, column.FieldDef)
			if wrong != nil {
				problem(q, "%s row %d: %s", q.Label, i+1, wrong.Message)
				continue
			}
			if decide(column.Required, column.RequiredWhen, fields) && blank(coerced, column.FieldDef) {
				problem(q, "%s row %d: %s is required", q.Label, i+1, column.Label)
			}
		}
	}
	limit := meta.MaxRepeatRows
	if q.MaxRows != nil && *q.MaxRows < limit {
		limit = *q.MaxRows
	}
	if kept > limit {
		problem(q, "%s can have at most %d rows", q.Label, limit)
	}
	if kept == 0 && decide(q.Required, q.RequiredWhen, w.values) {
		problem(q, "%s is required", q.Label)
	}
}

// blank is an unanswered question. A required checkbox must be ticked, as
// in "I agree".
func blank(value any, field meta.FieldDef) bool {
	if field.Type == meta.TypeCheckbox {
		yes, _ := meta.BoolValue(value)
		return !yes
	}
	return meta.IsBlank(value)
}
