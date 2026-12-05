package forms

import (
	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// Visible is which questions are asked, given the answers so far. A hidden
// question's answer counts as blank, so a condition that reads it sees a
// blank too; that can hide further questions, so it repeats until nothing
// changes. Conditions see calculations worked out from what is asked; a
// calculation is worked out whether or not it is shown itself. A
// condition that fails to evaluate hides its question.
//
// The web app works this out the same way, so what a person sees is what
// is saved.
func Visible(definition Definition, input map[string]any) map[string]bool {
	questions := definition.Questions()
	answers := map[string]any{}
	for _, q := range questions {
		if value, problem := records.Coerce(input[q.APIName], q.FieldDef); problem == nil {
			answers[q.APIName] = value
		}
	}
	visible := map[string]bool{}
	for _, q := range questions {
		visible[q.APIName] = true
	}
	for range len(questions) + 1 {
		fields := map[string]any{}
		for _, q := range questions {
			if visible[q.APIName] {
				fields[q.APIName] = answers[q.APIName]
			} else {
				fields[q.APIName] = nil
			}
		}
		fields = Calculate(definition, fields)
		changed := false
		for _, q := range questions {
			shown := true
			if q.ShowWhen != nil && *q.ShowWhen != "" {
				value, err := formula.Evaluate(*q.ShowWhen, formula.Context{Fields: fields})
				shown = err == nil && formula.Truthy(value)
			}
			if shown != visible[q.APIName] {
				visible[q.APIName] = shown
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	return visible
}

// Answers checks a submission and returns what to save: the answer to each
// question asked, in its field's form, and the calculations worked out from
// them. Anything else sent is ignored, calculations included, and a question
// not asked is not saved. Every problem is reported at once.
func Answers(definition Definition, input map[string]any) (meta.Data, error) {
	visible := Visible(definition, input)
	data := meta.Data{}
	var errs []api.FieldError
	for _, q := range definition.Questions() {
		if !visible[q.APIName] || IsCalculated(q.FieldDef) {
			continue
		}
		value, given := input[q.APIName]
		if !given || meta.IsBlank(value) {
			value = q.DefaultValue
		}
		coerced, problem := records.Coerce(value, q.FieldDef)
		if problem != nil {
			errs = append(errs, *problem)
			continue
		}
		if q.Required && blank(coerced, q.FieldDef) {
			name := q.APIName
			errs = append(errs, api.FieldError{Field: &name, Message: q.Label + " is required"})
			continue
		}
		if coerced != nil {
			data[q.APIName] = coerced
		}
	}
	if len(errs) > 0 {
		return nil, api.ValidationFailure{Errors: errs}
	}
	answers := map[string]any{}
	for _, q := range definition.Questions() {
		answers[q.APIName] = data[q.APIName]
	}
	worked := Calculate(definition, answers)
	for _, q := range definition.Questions() {
		if !visible[q.APIName] || (q.Type != meta.TypeRepeat && !IsCalculated(q.FieldDef)) {
			continue
		}
		if value := worked[q.APIName]; value != nil {
			data[q.APIName] = value
		}
	}
	return data, nil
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
