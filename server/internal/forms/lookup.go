package forms

import (
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// A lookup question picks a record of an object, such as a site or a
// program, and saves its id. It is the one place a form reaches records, so
// what it shows is narrow: only records its filter lets through, and only
// the fields chosen to label them.

// Lookup is how a lookup question finds and shows records. The object is
// the field's ReferenceTo.
type Lookup struct {
	// Filter is a formula over the record's fields; a record is offered while
	// it is true. $Form.name reads the form's answer to name, so the list can
	// follow other answers.
	Filter *string `json:"filter,omitempty"`
	// Show is the fields that label each choice, in order; none means the
	// record's name.
	Show []string `json:"show,omitempty"`
}

// FormPrefix is how a lookup's filter reads the form's answers.
const FormPrefix = "$Form."

// IsLookup is true for a question that picks a record.
func (q Question) IsLookup() bool { return q.Type == meta.TypeReference }

// Values is each question's value as it would be saved, worked out from the
// answers so far, for a lookup's filter.
func Values(definition Definition, input map[string]any) map[string]any {
	return work(definition, input).values
}

// FormVariables are the form's answers as a filter reads them.
func FormVariables(values map[string]any) map[string]any {
	variables := make(map[string]any, len(values))
	for name, value := range values {
		variables[FormPrefix+name] = value
	}
	return variables
}

// ShownFields is the fields that label a lookup's choices.
func ShownFields(q Question, schema meta.ObjectSchema) []string {
	if q.Lookup != nil && len(q.Lookup.Show) > 0 {
		return q.Lookup.Show
	}
	return []string{schema.NameField}
}

// Matches is true when the record is one the lookup offers. A filter that
// fails offers nothing, so a mistake never shows records it should not.
func Matches(q Question, schema meta.ObjectSchema, data map[string]any, values map[string]any) bool {
	if q.Lookup == nil || q.Lookup.Filter == nil {
		return true
	}
	fields := formula.FieldContext(schema, data)
	value, err := formula.Evaluate(*q.Lookup.Filter, formula.Context{Fields: fields, Variables: FormVariables(values)})
	return err == nil && formula.Truthy(value)
}

// CheckLookups checks each lookup against the objects: it looks up an
// object that exists, labels its choices with fields the object has, and
// filters on the record's own fields and the form's other answers.
func CheckLookups(definition Definition, schemas map[string]meta.ObjectSchema) error {
	questions := definition.Questions()
	asked := map[string]bool{}
	for _, q := range questions {
		asked[q.APIName] = true
	}
	for _, q := range questions {
		if !q.IsLookup() {
			continue
		}
		schema, ok := schemas[*q.ReferenceTo]
		if !ok {
			return fail("'%s' looks up '%s', which is not an object", q.Label, *q.ReferenceTo)
		}
		for _, name := range ShownFields(q, schema) {
			field, ok := schema.Field(name)
			if !ok {
				return fail("'%s' shows '%s', which is not a field on %s", q.Label, name, schema.Label)
			}
			if field.Encrypted {
				return fail("'%s' shows '%s', which is sealed, so it is never shown on a public form", q.Label, field.Label)
			}
		}
		if q.Lookup == nil || q.Lookup.Filter == nil {
			continue
		}
		if err := checkFilter(q, *q.Lookup.Filter, schema, asked); err != nil {
			return err
		}
	}
	return nil
}

func checkFilter(q Question, source string, schema meta.ObjectSchema, asked map[string]bool) error {
	what := "The filter on '" + q.Label + "'"
	expr, err := formula.Parse(source)
	if err != nil {
		return fail("%s: %s", what, err.Error())
	}
	names := make([]string, 0)
	for name := range formula.Identifiers(expr) {
		names = append(names, name)
	}
	sort.Strings(names)
	variables := map[string]any{}
	for name := range asked {
		variables[FormPrefix+name] = nil
	}
	for _, name := range names {
		switch {
		case strings.HasPrefix(name, FormPrefix):
			answer := strings.TrimPrefix(name, FormPrefix)
			if answer == q.APIName {
				return fail("%s cannot read its own answer", what)
			}
			if !asked[answer] {
				return fail("%s reads '%s', which the form does not ask", what, name)
			}
		case strings.HasPrefix(name, "$"):
			return fail("%s reads '%s'; it can read the record's fields and the form's answers, as %sname", what, name, FormPrefix)
		case strings.Contains(name, "."):
			return fail("%s reads '%s' through a lookup; it can read only %s's own fields", what, name, schema.Label)
		default:
			if _, ok := schema.Field(name); !ok {
				return fail("%s reads '%s', which is not a field on %s", what, name, schema.Label)
			}
		}
	}
	context := formula.Context{Fields: formula.FieldContext(schema, nil), Variables: variables}
	if _, err := formula.EvaluateExpr(expr, context); err != nil {
		return fail("%s: %s", what, err.Error())
	}
	return nil
}
