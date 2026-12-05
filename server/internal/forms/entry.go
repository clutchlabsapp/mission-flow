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
// changes. A condition that fails to evaluate hides its question.
//
// The web app works this out the same way, so what a person sees is what
// is saved.
func Visible(definition Definition, schema meta.ObjectSchema, input map[string]any) map[string]bool {
	questions := definition.Fields()
	answers := map[string]any{}
	for _, question := range questions {
		if field, ok := schema.Field(question.FieldAPIName); ok {
			if value, problem := records.Coerce(input[field.APIName], field); problem == nil {
				answers[field.APIName] = value
			}
		}
	}
	visible := map[string]bool{}
	for _, question := range questions {
		visible[question.FieldAPIName] = true
	}
	for range len(questions) + 1 {
		fields := map[string]any{}
		for _, question := range questions {
			if visible[question.FieldAPIName] {
				fields[question.FieldAPIName] = answers[question.FieldAPIName]
			} else {
				fields[question.FieldAPIName] = nil
			}
		}
		changed := false
		for _, question := range questions {
			shown := true
			if question.ShowWhen != nil && *question.ShowWhen != "" {
				value, err := formula.Evaluate(*question.ShowWhen, formula.Context{Fields: fields})
				shown = err == nil && formula.Truthy(value)
			}
			if shown != visible[question.FieldAPIName] {
				visible[question.FieldAPIName] = shown
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	return visible
}

// Entry is the record a submission makes: the answers to the questions
// asked, and the form's hidden values. Anything else sent is ignored, so a
// form can only ever set the fields it shows. Every unanswered required
// question is reported at once; the object's other rules are checked when
// the record is saved.
func Entry(definition Definition, schema meta.ObjectSchema, input map[string]any) (meta.Data, error) {
	visible := Visible(definition, schema, input)
	data := meta.Data{}
	var errs []api.FieldError
	for _, question := range definition.Fields() {
		if !visible[question.FieldAPIName] {
			continue
		}
		field, ok := schema.Field(question.FieldAPIName)
		if !ok {
			continue
		}
		value, given := input[field.APIName]
		coerced, problem := records.Coerce(value, field)
		if problem != nil {
			// Wrong rather than missing: saving the record says so.
			data[field.APIName] = value
			continue
		}
		empty := meta.IsBlank(coerced)
		// A blank answer leaves the field's default to apply.
		if given && !(empty && field.DefaultValue != nil) {
			data[field.APIName] = value
		}
		missing := question.Required && blank(coerced, field) ||
			field.Required && empty && field.DefaultValue == nil
		if missing {
			name := field.APIName
			label := field.Label
			if question.Label != nil && *question.Label != "" {
				label = *question.Label
			}
			errs = append(errs, api.FieldError{Field: &name, Message: label + " is required"})
		}
	}
	if len(errs) > 0 {
		return nil, api.ValidationFailure{Errors: errs}
	}
	for name, value := range definition.Hidden {
		data[name] = value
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
