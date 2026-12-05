// Package forms is pages anyone with the link can fill in, and the entries
// they collect. A form asks its own questions; it is not tied to an object.
// Each entry moves through the form's own statuses, such as New, In review
// and Done.
package forms

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
)

// Question is one thing the form asks: a field of any type a record field
// can be, except lookups and auto-numbers. A formula question is one the
// form works out itself; see Calculate.
type Question struct {
	meta.FieldDef
	// ShowWhen is a formula over the form's other answers; the question is
	// asked only while it is true.
	ShowWhen *string `json:"showWhen,omitempty"`
}

// UnmarshalJSON reads the field and its condition side by side: FieldDef's
// own decoder would otherwise take the whole object and drop showWhen.
func (q *Question) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &q.FieldDef); err != nil {
		return err
	}
	var extra struct {
		ShowWhen *string `json:"showWhen"`
	}
	if err := json.Unmarshal(data, &extra); err != nil {
		return err
	}
	q.ShowWhen = extra.ShowWhen
	return nil
}

// Section is a heading and the questions under it.
type Section struct {
	Label  *string    `json:"label,omitempty"`
	Fields []Question `json:"fields"`
}

// Definition is what the form asks and says, and the statuses its entries
// move through.
type Definition struct {
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	Sections    []Section `json:"sections"`
	// Statuses are in order; a new entry takes the first.
	Statuses       []string `json:"statuses"`
	SubmitLabel    *string  `json:"submitLabel,omitempty"`
	SuccessMessage *string  `json:"successMessage,omitempty"`
}

// Questions is every question, in order.
func (d Definition) Questions() []Question {
	var all []Question
	for _, section := range d.Sections {
		all = append(all, section.Fields...)
	}
	return all
}

// Question finds a question by its API name.
func (d Definition) Question(apiName string) (Question, bool) {
	for _, q := range d.Questions() {
		if q.APIName == apiName {
			return q, true
		}
	}
	return Question{}, false
}

// HasStatus is true when the status is one of the form's.
func (d Definition) HasStatus(status string) bool {
	for _, s := range d.Statuses {
		if s == status {
			return true
		}
	}
	return false
}

// Form is a saved form.
type Form struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Slug       string     `json:"slug"`
	Definition Definition `json:"definition"`
	IsActive   bool       `json:"isActive"`
	CreatedBy  *string    `json:"createdBy,omitempty"`
	CreatedAt  *time.Time `json:"-"`
	UpdatedAt  *time.Time `json:"-"`
}

var slugPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{1,58}[a-z0-9])$`)

// Limits on what one form holds.
const (
	MaxQuestions     = 200
	MaxStatuses      = 20
	MaxStatusLength  = 40
	DefaultStatus    = "New"
	defaultThankYou  = "Thank you. Your entry has been received."
	defaultSubmitBtn = "Submit"
)

func fail(format string, args ...any) error {
	return api.Fail(http.StatusBadRequest, fmt.Sprintf(format, args...))
}

// Normalize tidies a definition before it is checked and saved: statuses
// trimmed, a form with none gets New, and settings that mean nothing
// outside an object are cleared.
func Normalize(d *Definition) {
	statuses := []string{}
	for _, status := range d.Statuses {
		if status = strings.TrimSpace(status); status != "" {
			statuses = append(statuses, status)
		}
	}
	if len(statuses) == 0 {
		statuses = []string{DefaultStatus}
	}
	d.Statuses = statuses
	if d.Sections == nil {
		d.Sections = []Section{}
	}
	for i := range d.Sections {
		if d.Sections[i].Fields == nil {
			d.Sections[i].Fields = []Question{}
		}
		for j := range d.Sections[i].Fields {
			field := &d.Sections[i].Fields[j].FieldDef
			// Entries are never indexed, compared or sealed one by one.
			field.Unique, field.Indexed, field.Encrypted = false, false, false
			field.TrackHistory = nil
			normalizeCalculation(field)
			for k := range field.Fields {
				normalizeCalculation(&field.Fields[k])
			}
		}
	}
}

// normalizeCalculation: nobody answers a calculation, so it is never
// required and has no default, and it gives a number unless told otherwise.
func normalizeCalculation(field *meta.FieldDef) {
	if !IsCalculated(*field) {
		return
	}
	field.Required, field.DefaultValue, field.Fields = false, nil, nil
	if field.FormulaReturnType == nil {
		number := meta.TypeNumber
		field.FormulaReturnType = &number
	}
}

// standIn is the field as the shared field checks see it: they refuse
// formulas outside an object, so a calculation stands in as text and is
// checked by checkCalculations instead.
func standIn(field meta.FieldDef) meta.FieldDef {
	if IsCalculated(field) {
		field.Type = meta.TypeText
	}
	if len(field.Fields) > 0 {
		columns := make([]meta.FieldDef, len(field.Fields))
		for i, column := range field.Fields {
			columns[i] = standIn(column)
		}
		field.Fields = columns
	}
	return field
}

// Validate checks a form before it is saved.
func Validate(form Form) error {
	if strings.TrimSpace(form.Name) == "" {
		return fail("A form needs a name")
	}
	if !slugPattern.MatchString(form.Slug) {
		return fail("The link must be 3-60 lowercase letters, numbers and dashes, not starting or ending with a dash")
	}
	definition := form.Definition
	if strings.TrimSpace(definition.Title) == "" {
		return fail("A form needs a title")
	}
	questions := definition.Questions()
	if len(questions) == 0 {
		return fail("A form needs at least one question")
	}
	if len(questions) > MaxQuestions {
		return fail("A form can ask at most %d questions", MaxQuestions)
	}
	fields := make([]meta.FieldDef, len(questions))
	for i, q := range questions {
		fields[i] = standIn(q.FieldDef)
	}
	if err := objects.ValidateFields(fields); err != nil {
		return err
	}
	if err := checkCalculations(definition); err != nil {
		return err
	}
	// A condition may read any answer, calculations included, and the
	// columns of repeating questions.
	asked := map[string]bool{}
	for _, q := range questions {
		asked[q.APIName] = true
		for _, column := range q.Fields {
			asked[q.APIName+"."+column.APIName] = true
		}
	}
	for _, q := range questions {
		if err := checkShowWhen(q, asked); err != nil {
			return err
		}
	}
	if len(definition.Statuses) > MaxStatuses {
		return fail("A form can have at most %d statuses", MaxStatuses)
	}
	seen := map[string]bool{}
	for _, status := range definition.Statuses {
		if len([]rune(status)) > MaxStatusLength {
			return fail("Status '%s' is longer than %d characters", status, MaxStatusLength)
		}
		if seen[strings.ToLower(status)] {
			return fail("Status '%s' is listed twice", status)
		}
		seen[strings.ToLower(status)] = true
	}
	return nil
}

// checkShowWhen: the condition parses, and reads only the form's other
// questions.
func checkShowWhen(q Question, asked map[string]bool) error {
	if q.ShowWhen == nil || strings.TrimSpace(*q.ShowWhen) == "" {
		return nil
	}
	expr, err := formula.Parse(*q.ShowWhen)
	if err != nil {
		return fail("Condition on '%s': %s", q.Label, err.Error())
	}
	names := make([]string, 0)
	for name := range formula.Identifiers(expr) {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if name == q.APIName || strings.HasPrefix(name, q.APIName+".") {
			return fail("The condition on '%s' cannot depend on its own answer", q.Label)
		}
		if !asked[name] {
			return fail("The condition on '%s' reads '%s', which the form does not ask", q.Label, name)
		}
	}
	answers := map[string]any{}
	for name := range asked {
		if !strings.Contains(name, ".") {
			answers[name] = nil
		}
	}
	if _, err := formula.EvaluateExpr(expr, formula.Context{Fields: answers}); err != nil {
		return fail("Condition on '%s': %s", q.Label, err.Error())
	}
	return nil
}

// SubmitText is the button's wording.
func (d Definition) SubmitText() string {
	if d.SubmitLabel != nil && strings.TrimSpace(*d.SubmitLabel) != "" {
		return *d.SubmitLabel
	}
	return defaultSubmitBtn
}

// ThankYou is what the person sees once their entry is saved.
func (d Definition) ThankYou() string {
	if d.SuccessMessage != nil && strings.TrimSpace(*d.SuccessMessage) != "" {
		return *d.SuccessMessage
	}
	return defaultThankYou
}

// CheckChange refuses a change that would reread answers already saved: a
// question, or a repeating question's row field, taking another kind of
// answer once the form has entries.
func CheckChange(previous, next Definition, entries int) error {
	if entries == 0 {
		return nil
	}
	for _, old := range previous.Questions() {
		q, ok := next.Question(old.APIName)
		if !ok {
			continue
		}
		if q.Type != old.Type {
			return fail("'%s' already has answers, so its kind of answer cannot change; add a new question instead", old.Label)
		}
		for _, oldColumn := range old.Fields {
			for _, column := range q.Fields {
				if column.APIName == oldColumn.APIName && column.Type != oldColumn.Type {
					return fail("'%s' in '%s' already has answers, so its kind of answer cannot change", oldColumn.Label, old.Label)
				}
			}
		}
	}
	return nil
}
