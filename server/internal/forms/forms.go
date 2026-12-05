// Package forms is pages anyone with the link can fill in. Each entry
// becomes a record of the form's object, so entries are listed, filtered,
// reported on and acted on like any other record.
package forms

import (
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// Field is one question: a field of the object, worded for the person
// filling the form in.
type Field struct {
	FieldAPIName string `json:"fieldApiName"`
	// Label and HelpText fall back to the field's own.
	Label    *string `json:"label,omitempty"`
	HelpText *string `json:"helpText,omitempty"`
	Required bool    `json:"required"`
	// ShowWhen is a formula over the form's other answers; the question is
	// asked only while it is true.
	ShowWhen *string `json:"showWhen,omitempty"`
}

// Section is a heading and the questions under it.
type Section struct {
	Label  *string `json:"label,omitempty"`
	Fields []Field `json:"fields"`
}

// Definition is what the form asks and says.
type Definition struct {
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	Sections    []Section `json:"sections"`
	// Hidden are values every entry gets without asking, such as a source
	// of "Website".
	Hidden         map[string]any `json:"hidden,omitempty"`
	SubmitLabel    *string        `json:"submitLabel,omitempty"`
	SuccessMessage *string        `json:"successMessage,omitempty"`
}

// Fields is every question, in order.
func (d Definition) Fields() []Field {
	var all []Field
	for _, section := range d.Sections {
		all = append(all, section.Fields...)
	}
	return all
}

// Form is a saved form.
type Form struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Slug          string     `json:"slug"`
	ObjectAPIName string     `json:"objectApiName"`
	Definition    Definition `json:"definition"`
	IsActive      bool       `json:"isActive"`
	// OwnerID owns the entries, so a private object still shows them to
	// someone. Nil once that user is deleted, which stops the form.
	OwnerID   *string    `json:"ownerId,omitempty"`
	CreatedBy *string    `json:"createdBy,omitempty"`
	CreatedAt *time.Time `json:"-"`
	UpdatedAt *time.Time `json:"-"`
}

var slugPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{1,58}[a-z0-9])$`)

// MaxQuestions keeps a form to what one page can sensibly ask.
const MaxQuestions = 200

func fail(format string, args ...any) error {
	return api.Fail(http.StatusBadRequest, fmt.Sprintf(format, args...))
}

// Askable is why a field cannot be a question, or "" if it can. Formulas
// and auto-numbers are worked out, not asked; a lookup would show a
// stranger the records it can point at.
func Askable(field meta.FieldDef) string {
	switch field.Type {
	case meta.TypeFormula:
		return "is calculated"
	case meta.TypeAutoNumber:
		return "is numbered automatically"
	case meta.TypeReference:
		return "is a lookup"
	}
	return ""
}

// Validate checks a form against its object before it is saved.
func Validate(form Form, schema meta.ObjectSchema) error {
	if strings.TrimSpace(form.Name) == "" {
		return fail("A form needs a name")
	}
	if !slugPattern.MatchString(form.Slug) {
		return fail("The link name must be 3-60 lowercase letters, numbers and dashes, not starting or ending with a dash")
	}
	definition := form.Definition
	if strings.TrimSpace(definition.Title) == "" {
		return fail("A form needs a title")
	}
	questions := definition.Fields()
	if len(questions) == 0 {
		return fail("A form needs at least one question")
	}
	if len(questions) > MaxQuestions {
		return fail("A form can ask at most %d questions", MaxQuestions)
	}
	asked := map[string]bool{}
	for _, question := range questions {
		field, ok := schema.Field(question.FieldAPIName)
		if !ok {
			return fail("'%s' is not a field on %s", question.FieldAPIName, schema.Label)
		}
		if why := Askable(field); why != "" {
			return fail("'%s' %s, so a form cannot ask for it", field.Label, why)
		}
		if asked[field.APIName] {
			return fail("'%s' is asked twice", field.Label)
		}
		asked[field.APIName] = true
	}
	for _, question := range questions {
		if err := checkShowWhen(question, schema, asked); err != nil {
			return err
		}
	}
	for name, value := range definition.Hidden {
		field, ok := schema.Field(name)
		if !ok {
			return fail("Hidden value '%s' is not a field on %s", name, schema.Label)
		}
		if why := Askable(field); why != "" {
			return fail("'%s' %s, so a form cannot set it", field.Label, why)
		}
		if asked[name] {
			return fail("'%s' is both asked and hidden", field.Label)
		}
		if _, problem := records.Coerce(value, field); problem != nil {
			return fail("Hidden value for '%s': %s", field.Label, problem.Message)
		}
	}
	// An entry that could never be saved is better refused now than on
	// every submission.
	for _, field := range schema.Fields {
		if !field.Required || Askable(field) != "" || field.DefaultValue != nil {
			continue
		}
		if _, hidden := definition.Hidden[field.APIName]; !hidden && !asked[field.APIName] {
			return fail("%s requires '%s', so the form must ask for it or give it a hidden value", schema.Label, field.Label)
		}
	}
	return nil
}

// checkShowWhen: the condition parses, reads only the form's other
// questions, and a field the object always requires is always asked.
func checkShowWhen(question Field, schema meta.ObjectSchema, asked map[string]bool) error {
	if question.ShowWhen == nil || strings.TrimSpace(*question.ShowWhen) == "" {
		return nil
	}
	field, _ := schema.Field(question.FieldAPIName)
	if field.Required && field.DefaultValue == nil {
		return fail("'%s' is always required, so it cannot be hidden by a condition", field.Label)
	}
	expr, err := formula.Parse(*question.ShowWhen)
	if err != nil {
		return fail("Condition on '%s': %s", field.Label, err.Error())
	}
	names := make([]string, 0)
	for name := range formula.Identifiers(expr) {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if name == question.FieldAPIName {
			return fail("The condition on '%s' cannot depend on its own answer", field.Label)
		}
		if !asked[name] {
			return fail("The condition on '%s' reads '%s', which the form does not ask", field.Label, name)
		}
	}
	answers := map[string]any{}
	for name := range asked {
		answers[name] = nil
	}
	if _, err := formula.EvaluateExpr(expr, formula.Context{Fields: answers}); err != nil {
		return fail("Condition on '%s': %s", field.Label, err.Error())
	}
	return nil
}
