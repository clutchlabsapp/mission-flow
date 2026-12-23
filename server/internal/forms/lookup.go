package forms

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// A lookup picks a record of an object, such as a site or a program, and
// saves its id. It can be a question, or a field of a repeating question's
// rows. It is the one place a form reaches records, so what it shows is
// narrow: only records its filter lets through, and only the fields chosen
// to label them.

// Lookup is how a lookup finds and shows records. The object is the
// field's ReferenceTo.
type Lookup struct {
	// Filters are tests on the record's fields; a record is offered while
	// they hold. Each compares a field with a fixed value or with one of the
	// form's answers, so the list can follow other answers.
	Filters []Condition `json:"filters,omitempty"`
	// Logic combines the filters by number, as in "(1 OR 2) AND 3"; blank
	// means all of them.
	Logic string `json:"logic,omitempty"`
	// Show is the fields that label each choice, in order; none means the
	// record's name.
	Show []string `json:"show,omitempty"`
	// Expose is the fields of the picked record the form's formulas may
	// read, as lookup.field. They are sent to the page with each choice.
	Expose []string `json:"expose,omitempty"`
}

// Condition is one of a lookup's filters.
type Condition struct {
	Field string              `json:"field"`
	Op    meta.FilterOperator `json:"op"`
	// Value is a fixed value to compare with.
	Value any `json:"value,omitempty"`
	// Answer, when set, compares with an answer instead: $Form.name is the
	// form's answer to name, and in rows $Row.name is the row's.
	Answer string `json:"answer,omitempty"`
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
func Values(definition Definition, input map[string]any, prefill Prefill, read Records) map[string]any {
	return work(definition, input, prefill, read).values
}

// RowValues is one row's values as they would be saved, worked out from the
// answers so far; nil when there is no such row.
func RowValues(definition Definition, input map[string]any, prefill Prefill, read Records, question string, index int) map[string]any {
	rows := work(definition, input, prefill, read).rows[question]
	if index < 0 || index >= len(rows) {
		return nil
	}
	return rows[index].values
}

// Shown is the fields that label the lookup's choices.
func (p Picker) Shown(schema meta.ObjectSchema) []string {
	if p.Lookup != nil && len(p.Lookup.Show) > 0 {
		return p.Lookup.Show
	}
	return []string{schema.NameField}
}

// Searched is the fields a visitor's search for a choice may match: those
// the choices show, and for a shown formula the fields it reads. Matching
// any other field would let an anonymous visitor probe values the form never
// shows them.
func (p Picker) Searched(schema meta.ObjectSchema) []string {
	searched := []string{}
	seen := map[string]bool{}
	add := func(name string) {
		if field, ok := schema.Field(name); ok && field.Searchable() && !seen[name] {
			seen[name] = true
			searched = append(searched, name)
		}
	}
	for _, name := range p.Shown(schema) {
		field, ok := schema.Field(name)
		if !ok {
			continue
		}
		if !field.IsComputed() || field.Formula == nil {
			add(name)
			continue
		}
		expr, err := formula.Parse(*field.Formula)
		if err != nil {
			continue
		}
		for read := range formula.Identifiers(expr) {
			add(read) // a path such as group.name is no field here, so is skipped
		}
	}
	return searched
}

// Query is the lookup's filters with each answer filled in, given the
// form's values and, for a row field, its row's, and the logic that joins
// them. A blank answer compares as blank.
func (p Picker) Query(values, row map[string]any) ([]meta.ViewFilter, string) {
	if p.Lookup == nil {
		return nil, ""
	}
	filters := make([]meta.ViewFilter, len(p.Lookup.Filters))
	for i, c := range p.Lookup.Filters {
		value := c.Value
		switch {
		case strings.HasPrefix(c.Answer, FormPrefix):
			value = values[strings.TrimPrefix(c.Answer, FormPrefix)]
		case strings.HasPrefix(c.Answer, RowPrefix):
			value = row[strings.TrimPrefix(c.Answer, RowPrefix)]
		}
		filters[i] = meta.ViewFilter{Field: c.Field, Op: c.Op, Value: value}
	}
	return filters, p.Lookup.Logic
}

// Operators is how a filter may compare a field of each kind.
func Operators(field meta.FieldDef) []meta.FilterOperator {
	blank := []meta.FilterOperator{meta.OpIsNull, meta.OpNotNull}
	switch field.Type {
	case meta.TypeText, meta.TypeTextarea, meta.TypeEmail, meta.TypePhone, meta.TypeURL:
		return append([]meta.FilterOperator{meta.OpEq, meta.OpNe, meta.OpContains, meta.OpStartsWith}, blank...)
	case meta.TypeNumber, meta.TypeCurrency, meta.TypePercent, meta.TypeDate, meta.TypeDatetime:
		return append([]meta.FilterOperator{meta.OpEq, meta.OpNe, meta.OpLt, meta.OpLte, meta.OpGt, meta.OpGte}, blank...)
	case meta.TypeCheckbox:
		return []meta.FilterOperator{meta.OpEq}
	case meta.TypeMultipicklist:
		return append([]meta.FilterOperator{meta.OpIncludes}, blank...)
	}
	return append([]meta.FilterOperator{meta.OpEq, meta.OpNe}, blank...)
}

// opWords names an operator in messages.
var opWords = map[meta.FilterOperator]string{
	meta.OpEq: "equals", meta.OpNe: "does not equal", meta.OpLt: "is less than", meta.OpLte: "is at most",
	meta.OpGt: "is more than", meta.OpGte: "is at least", meta.OpContains: "contains",
	meta.OpStartsWith: "starts with", meta.OpIncludes: "includes", meta.OpIsNull: "is blank", meta.OpNotNull: "is not blank",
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
			return api.BadRequest("%s looks up '%s', which is not an object", p.What(), *p.ReferenceTo)
		}
		for _, name := range p.Shown(schema) {
			field, ok := schema.Field(name)
			if !ok {
				return api.BadRequest("%s shows '%s', which is not a field on %s", p.What(), name, schema.Label)
			}
			if field.Encrypted {
				return api.BadRequest("%s shows '%s', which is sealed, so it is never shown on a public form", p.What(), field.Label)
			}
		}
		if p.Lookup == nil {
			continue
		}
		for _, name := range p.Lookup.Expose {
			field, ok := schema.Field(name)
			switch {
			case !ok:
				return api.BadRequest("%s lets formulas read '%s', which is not a field on %s", p.What(), name, schema.Label)
			case field.Encrypted:
				return api.BadRequest("%s lets formulas read '%s', which is sealed, so it is never sent to a public form", p.What(), field.Label)
			case field.Type == meta.TypeRepeat:
				return api.BadRequest("%s lets formulas read '%s', which is repeating rows; formulas cannot read those through a lookup", p.What(), field.Label)
			}
		}
		if err := checkFilters(p, schema, asked); err != nil {
			return err
		}
	}
	return nil
}

// checkFilters checks each filter compares a field the object has, in a
// way its kind allows, with a value it could hold or an answer the form
// asks; and that the logic joins them all.
func checkFilters(p Picker, schema meta.ObjectSchema, asked map[string]bool) error {
	for i, c := range p.Lookup.Filters {
		what := fmt.Sprintf("Rule %d on %s", i+1, p.What())
		field, ok := schema.Field(c.Field)
		if !ok {
			return api.BadRequest("%s compares '%s', which is not a field on %s", what, c.Field, schema.Label)
		}
		if why := field.Incomparable(); why != "" || field.IsComputed() {
			if why == "" {
				why = "calculated"
			}
			return api.BadRequest("%s compares '%s', which is %s, so it cannot be filtered on", what, field.Label, why)
		}
		if !slices.Contains(Operators(field), c.Op) {
			return api.BadRequest("%s: '%s' cannot be compared with \"%s\"", what, field.Label, opWords[c.Op])
		}
		if c.Op == meta.OpIsNull || c.Op == meta.OpNotNull {
			continue
		}
		if c.Answer != "" {
			if err := checkAnswer(p, what, c.Answer, asked); err != nil {
				return err
			}
			continue
		}
		if meta.IsBlank(c.Value) {
			return api.BadRequest("%s needs a value or an answer to compare '%s' with", what, field.Label)
		}
		as := field
		as.MinValue, as.MaxValue, as.MaxLength, as.Required = nil, nil, nil, false
		if _, wrong := records.Coerce(c.Value, as); wrong != nil {
			return api.BadRequest("%s: %s", what, wrong.Message)
		}
	}
	return checkLogic(p)
}

// checkAnswer checks a filter reads an answer the form or row asks, and not
// the lookup's own.
func checkAnswer(p Picker, what, name string, asked map[string]bool) error {
	switch {
	case strings.HasPrefix(name, FormPrefix):
		answer := strings.TrimPrefix(name, FormPrefix)
		if p.In == nil && answer == p.APIName {
			return api.BadRequest("%s cannot read its own answer", what)
		}
		if !asked[answer] {
			return api.BadRequest("%s reads '%s', which the form does not ask", what, name)
		}
	case strings.HasPrefix(name, RowPrefix):
		field := strings.TrimPrefix(name, RowPrefix)
		if p.In == nil {
			return api.BadRequest("%s reads '%s', but only a lookup in repeating rows has a row", what, name)
		}
		if field == p.APIName {
			return api.BadRequest("%s cannot read its own answer", what)
		}
		if !slices.ContainsFunc(p.In.Fields, func(c Column) bool { return c.APIName == field }) {
			return api.BadRequest("%s reads '%s', which '%s' rows do not ask", what, name, p.In.Label)
		}
	default:
		return api.BadRequest("%s reads '%s'; it can read the form's answers as %sname, and in rows the row's as %sname",
			what, name, FormPrefix, RowPrefix)
	}
	return nil
}

var logicNumber = regexp.MustCompile(`\d+`)

// checkLogic checks the logic reads, and names each rule and no others.
func checkLogic(p Picker) error {
	logic, count := p.Lookup.Logic, len(p.Lookup.Filters)
	if logic == "" {
		return nil
	}
	what := "The rule logic on " + p.What()
	used := map[int]bool{}
	for _, text := range logicNumber.FindAllString(logic, -1) {
		n, _ := strconv.Atoi(text)
		if n < 1 || n > count {
			return api.BadRequest("%s mentions rule %d, but there are only %d", what, n, count)
		}
		used[n] = true
	}
	clauses := make([]sqlq.Frag, count)
	for i := range clauses {
		clauses[i] = sqlq.Text("TRUE")
	}
	if _, err := records.CombineFilters(clauses, logic); err != nil {
		return api.BadRequest("%s does not read; join rule numbers with AND, OR and NOT, as in (1 OR 2) AND 3", what)
	}
	for n := 1; n <= count; n++ {
		if !used[n] {
			return api.BadRequest("%s leaves out rule %d; add it, or remove the rule", what, n)
		}
	}
	return nil
}
