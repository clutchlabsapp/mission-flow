package forms

import (
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// A lookup picks a record of an object, such as a site or a program, and
// saves its id. It can be a question, or a field of a repeating question's
// rows. It is the one place a form reaches records, so what it shows is
// narrow: only records its filter lets through, and only the fields chosen
// to label them.

// Lookup is how a lookup finds and shows records. The object is the
// field's ReferenceTo.
type Lookup struct {
	// Filter is a formula over the record's fields; a record is offered while
	// it is true. $Form.name reads the form's answer to name, and in a row,
	// $Row.name reads that row's, so the list can follow other answers.
	Filter *string `json:"filter,omitempty"`
	// Show is the fields that label each choice, in order; none means the
	// record's name.
	Show []string `json:"show,omitempty"`
}

// How a lookup's filter reads the form's answers, and its row's.
const (
	FormPrefix = "$Form."
	RowPrefix  = "$Row."
)

// IsLookup is true for a question that picks a record.
func (q Question) IsLookup() bool { return q.Type == meta.TypeReference }

// Picker is one lookup on a form: a lookup question, or a lookup field of a
// repeating question's rows.
type Picker struct {
	meta.FieldDef
	Lookup *Lookup
	// In is the repeating question a row field belongs to; nil for a
	// question.
	In *Question
}

// Name is the question's name, or rows.field for a row field.
func (p Picker) Name() string {
	if p.In != nil {
		return p.In.APIName + "." + p.APIName
	}
	return p.APIName
}

// What names the lookup in messages.
func (p Picker) What() string {
	if p.In != nil {
		return "'" + p.Label + "' in '" + p.In.Label + "'"
	}
	return "'" + p.Label + "'"
}

// Pickers is every lookup on the form, in order.
func (d Definition) Pickers() []Picker {
	var all []Picker
	for _, q := range d.Questions() {
		if q.IsLookup() {
			all = append(all, Picker{FieldDef: q.FieldDef, Lookup: q.Lookup})
		}
		for _, column := range q.Fields {
			if column.Type == meta.TypeReference {
				in := q
				all = append(all, Picker{FieldDef: column.FieldDef, Lookup: column.Lookup, In: &in})
			}
		}
	}
	return all
}

// Picker finds a lookup by its Name.
func (d Definition) Picker(name string) (Picker, bool) {
	for _, p := range d.Pickers() {
		if p.Name() == name {
			return p, true
		}
	}
	return Picker{}, false
}

// Values is each question's value as it would be saved, worked out from the
// answers so far, for a lookup's filter.
func Values(definition Definition, input map[string]any) map[string]any {
	return work(definition, input).values
}

// RowValues is one row's values as they would be saved, worked out from the
// answers so far; nil when there is no such row.
func RowValues(definition Definition, input map[string]any, question string, index int) map[string]any {
	rows := work(definition, input).rows[question]
	if index < 0 || index >= len(rows) {
		return nil
	}
	return rows[index].values
}

// variables are the form's answers, and its row's, as a filter reads them.
func variables(values, row map[string]any) map[string]any {
	out := make(map[string]any, len(values)+len(row))
	for name, value := range values {
		out[FormPrefix+name] = value
	}
	for name, value := range row {
		out[RowPrefix+name] = value
	}
	return out
}

// Shown is the fields that label the lookup's choices.
func (p Picker) Shown(schema meta.ObjectSchema) []string {
	if p.Lookup != nil && len(p.Lookup.Show) > 0 {
		return p.Lookup.Show
	}
	return []string{schema.NameField}
}

// Matches is true when the record is one the lookup offers, given the form's
// values and, for a row field, its row's. A filter that fails offers
// nothing, so a mistake never shows records it should not.
func (p Picker) Matches(schema meta.ObjectSchema, data, values, row map[string]any) bool {
	if p.Lookup == nil || p.Lookup.Filter == nil {
		return true
	}
	if p.In != nil {
		// A row's fields that were left blank still read as blank.
		filled := map[string]any{}
		for _, column := range p.In.Fields {
			filled[column.APIName] = row[column.APIName]
		}
		row = filled
	}
	fields := formula.FieldContext(schema, data)
	value, err := formula.Evaluate(*p.Lookup.Filter, formula.Context{Fields: fields, Variables: variables(values, row)})
	return err == nil && formula.Truthy(value)
}

// CheckLookups checks each lookup against the objects: it looks up an
// object that exists, labels its choices with fields the object has, and
// filters on the record's own fields and the form's other answers.
func CheckLookups(definition Definition, schemas map[string]meta.ObjectSchema) error {
	asked := map[string]bool{}
	for _, q := range definition.Questions() {
		asked[q.APIName] = true
	}
	for _, p := range definition.Pickers() {
		schema, ok := schemas[*p.ReferenceTo]
		if !ok {
			return fail("%s looks up '%s', which is not an object", p.What(), *p.ReferenceTo)
		}
		for _, name := range p.Shown(schema) {
			field, ok := schema.Field(name)
			if !ok {
				return fail("%s shows '%s', which is not a field on %s", p.What(), name, schema.Label)
			}
			if field.Encrypted {
				return fail("%s shows '%s', which is sealed, so it is never shown on a public form", p.What(), field.Label)
			}
		}
		if p.Lookup == nil || p.Lookup.Filter == nil {
			continue
		}
		if err := checkFilter(p, *p.Lookup.Filter, schema, asked); err != nil {
			return err
		}
	}
	return nil
}

func checkFilter(p Picker, source string, schema meta.ObjectSchema, asked map[string]bool) error {
	what := "The filter on " + p.What()
	expr, err := formula.Parse(source)
	if err != nil {
		return fail("%s: %s", what, err.Error())
	}
	names := make([]string, 0)
	for name := range formula.Identifiers(expr) {
		names = append(names, name)
	}
	sort.Strings(names)
	inRow := map[string]bool{}
	if p.In != nil {
		for _, column := range p.In.Fields {
			inRow[column.APIName] = true
		}
	}
	values, row := map[string]any{}, map[string]any{}
	for name := range asked {
		values[name] = nil
	}
	for name := range inRow {
		row[name] = nil
	}
	for _, name := range names {
		switch {
		case strings.HasPrefix(name, FormPrefix):
			answer := strings.TrimPrefix(name, FormPrefix)
			if p.In == nil && answer == p.APIName {
				return fail("%s cannot read its own answer", what)
			}
			if !asked[answer] {
				return fail("%s reads '%s', which the form does not ask", what, name)
			}
		case strings.HasPrefix(name, RowPrefix):
			field := strings.TrimPrefix(name, RowPrefix)
			if p.In == nil {
				return fail("%s reads '%s', but only a lookup in repeating rows has a row", what, name)
			}
			if field == p.APIName {
				return fail("%s cannot read its own answer", what)
			}
			if !inRow[field] {
				return fail("%s reads '%s', which '%s' rows do not ask", what, name, p.In.Label)
			}
		case strings.HasPrefix(name, "$"):
			return fail("%s reads '%s'; it can read the record's fields, the form's answers as %sname, and in rows the row's as %sname",
				what, name, FormPrefix, RowPrefix)
		case strings.Contains(name, "."):
			return fail("%s reads '%s' through a lookup; it can read only %s's own fields", what, name, schema.Label)
		default:
			if _, ok := schema.Field(name); !ok {
				return fail("%s reads '%s', which is not a field on %s", what, name, schema.Label)
			}
		}
	}
	context := formula.Context{Fields: formula.FieldContext(schema, nil), Variables: variables(values, row)}
	if _, err := formula.EvaluateExpr(expr, context); err != nil {
		return fail("%s: %s", what, err.Error())
	}
	return nil
}
