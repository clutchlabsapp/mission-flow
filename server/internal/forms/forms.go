// Package forms is pages anyone with the link can fill in, and the entries
// they collect. A form asks its own questions; it is not tied to an object.
// Each entry moves through the form's own statuses, such as New, In review
// and Done.
package forms

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
)

// Rules are what a form adds to a field: whether it is shown and required,
// each a tick box a formula can override, and where it sits on the page.
type Rules struct {
	// Hidden keeps the field off the page. A hidden field still saves its
	// default value or calculation, never anything typed into it.
	Hidden bool `json:"hidden,omitempty"`
	// HiddenWhen, when set, decides instead of Hidden: the field is hidden
	// while it is true.
	HiddenWhen *string `json:"hiddenWhen,omitempty"`
	// RequiredWhen, when set, decides instead of the field's Required.
	RequiredWhen *string `json:"requiredWhen,omitempty"`
	// DefaultFormula, when set, works out the field's default from the other
	// answers instead of DefaultValue. It follows them while the field is
	// left blank; anything typed in wins.
	DefaultFormula *string `json:"defaultFormula,omitempty"`
	// Width is how much of a row the field takes, in twelfths; 0 is all of it.
	Width int `json:"width,omitempty"`
	// NewRow starts a row with this field, even if the one before has room.
	NewRow bool `json:"newRow,omitempty"`
}

// Widths a field may take, in twelfths: a quarter, a third, a half, two
// thirds, three quarters, or the whole row.
var Widths = map[int]bool{0: true, 3: true, 4: true, 6: true, 8: true, 9: true, 12: true}

// Column is one field of a repeating question's rows. Its rules work row by
// row, reading that row.
type Column struct {
	meta.FieldDef
	Rules
	// Lookup is how a lookup row field finds and shows its records.
	Lookup *Lookup `json:"lookup,omitempty"`
}

// UnmarshalJSON reads the field and its rules side by side: FieldDef's own
// decoder would otherwise take the whole object and drop the rules.
func (c *Column) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &c.FieldDef); err != nil {
		return err
	}
	if err := json.Unmarshal(data, &c.Rules); err != nil {
		return err
	}
	var extra struct {
		Lookup *Lookup `json:"lookup"`
	}
	if err := json.Unmarshal(data, &extra); err != nil {
		return err
	}
	c.Lookup = extra.Lookup
	return nil
}

// Question is one thing the form asks: a field of any type a record field
// can be, except auto-numbers. A formula question is one the form works out
// itself; see Calculate. A repeating question's row fields are Columns, not
// the FieldDef's own Fields, so each carries its rules.
type Question struct {
	meta.FieldDef
	Rules
	Fields []Column `json:"fields,omitempty"`
	// Lookup is how a lookup question finds and shows its records.
	Lookup *Lookup `json:"lookup,omitempty"`
}

// UnmarshalJSON reads the field, its rules and its columns side by side.
func (q *Question) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &q.FieldDef); err != nil {
		return err
	}
	q.FieldDef.Fields = nil
	if err := json.Unmarshal(data, &q.Rules); err != nil {
		return err
	}
	var extra struct {
		Fields []Column `json:"fields"`
		Lookup *Lookup  `json:"lookup"`
	}
	if err := json.Unmarshal(data, &extra); err != nil {
		return err
	}
	q.Fields, q.Lookup = extra.Fields, extra.Lookup
	return nil
}

// Def is the question as a plain field, its columns included.
func (q Question) Def() meta.FieldDef {
	field := q.FieldDef
	field.Fields = nil
	for _, column := range q.Fields {
		field.Fields = append(field.Fields, column.FieldDef)
	}
	return field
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
	// ConfirmationEmail, when set, emails the person who filled the form in.
	ConfirmationEmail *ConfirmationEmail `json:"confirmationEmail,omitempty"`
	// Payment, when set, asks each person to pay once their entry is saved.
	// Their confirmation email then waits until the payment completes.
	Payment *Payment `json:"payment,omitempty"`
}

// ConfirmationEmail is the message a form sends each person who fills it
// in, to the address they gave. It is the same for everyone: plain text,
// with no answers merged in, though it can carry a PDF of their answers.
type ConfirmationEmail struct {
	// AccountID is the email account it is sent from.
	AccountID string `json:"accountId"`
	// ToQuestion is the email question whose answer it goes to.
	ToQuestion string `json:"toQuestion"`
	Subject    string `json:"subject"`
	Body       string `json:"body"`
	// AttachPDF sends the person a PDF of what they filled in.
	AttachPDF bool `json:"attachPdf,omitempty"`
}

// ConfirmationTo is the address an entry's confirmation goes to, or empty
// when the form sends none or the person left the question blank.
func (d Definition) ConfirmationTo(data meta.Data) string {
	if d.ConfirmationEmail == nil {
		return ""
	}
	to, _ := data[d.ConfirmationEmail.ToQuestion].(string)
	return strings.TrimSpace(to)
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
	// AccessRules let groups see the form's entries, all of them or those
	// passing a rule's filters, read only or able to change their status.
	// Without one, only administrators see them.
	AccessRules []meta.AccessRule `json:"accessRules"`
	CreatedAt   *time.Time        `json:"-"`
	UpdatedAt   *time.Time        `json:"-"`
}

var slugPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{1,58}[a-z0-9])$`)

// Limits on what one form holds.
const (
	MaxQuestions    = 200
	MaxStatuses     = 20
	MaxStatusLength = 40
	DefaultStatus   = "New"
)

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
			q := &d.Sections[i].Fields[j]
			normalizeField(&q.FieldDef, &q.Rules)
			normalizeLookup(&q.FieldDef, &q.Lookup)
			for k := range q.Fields {
				normalizeField(&q.Fields[k].FieldDef, &q.Fields[k].Rules)
				normalizeLookup(&q.Fields[k].FieldDef, &q.Fields[k].Lookup)
			}
		}
	}
}

// normalizeField: entries are never indexed, compared or sealed one by one;
// blank formulas are no formulas; and nobody answers a calculation, so it is
// never required and has no default, and it gives a number unless told
// otherwise.
func normalizeField(field *meta.FieldDef, rules *Rules) {
	field.Unique, field.Indexed = false, false
	field.TrackHistory = nil
	field.Fields = nil
	rules.HiddenWhen = trimmed(rules.HiddenWhen)
	rules.RequiredWhen = trimmed(rules.RequiredWhen)
	rules.DefaultFormula = trimmed(rules.DefaultFormula)
	if rules.DefaultFormula != nil {
		field.DefaultValue = nil
	}
	if rules.Width == 12 {
		rules.Width = 0
	}
	if field.Type == meta.TypeRepeat {
		field.DefaultValue, rules.DefaultFormula = nil, nil
	}
	if !IsCalculated(*field) {
		return
	}
	field.Required, field.DefaultValue, rules.RequiredWhen, rules.DefaultFormula = false, nil, nil, nil
	if field.FormulaReturnType == nil {
		number := meta.TypeNumber
		field.FormulaReturnType = &number
	}
}

// normalizeLookup keeps lookup settings on lookups only, and drops what
// means nothing outside an object.
func normalizeLookup(field *meta.FieldDef, lookup **Lookup) {
	field.RelationshipName, field.DeleteConstraint = nil, nil
	if field.Type != meta.TypeReference {
		*lookup, field.ReferenceTo = nil, nil
		return
	}
	if *lookup == nil {
		return
	}
	l := *lookup
	l.Logic = strings.TrimSpace(l.Logic)
	for i := range l.Filters {
		c := &l.Filters[i]
		c.Field, c.Answer = strings.TrimSpace(c.Field), strings.TrimSpace(c.Answer)
		if c.Op == meta.OpIsNull || c.Op == meta.OpNotNull {
			c.Value, c.Answer = nil, ""
		}
		if c.Answer != "" {
			c.Value = nil
		}
	}
	if len(l.Filters) == 0 {
		l.Filters, l.Logic = nil, ""
	}
	l.Show = names(l.Show)
	if l.Expose = names(l.Expose); len(l.Expose) == 0 {
		l.Expose = nil
	}
}

// names is a list of field names trimmed, without blanks or repeats.
func names(list []string) []string {
	out := []string{}
	for _, name := range list {
		if name = strings.TrimSpace(name); name != "" && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

func trimmed(text *string) *string {
	if text == nil || strings.TrimSpace(*text) == "" {
		return nil
	}
	value := strings.TrimSpace(*text)
	return &value
}

// standIn is the field as the shared field checks see it: they refuse
// formulas and lookups outside an object, so these stand in as text and are
// checked by checkCalculations and CheckLookups instead.
func standIn(field meta.FieldDef) meta.FieldDef {
	if IsCalculated(field) || field.Type == meta.TypeReference {
		field.Type = meta.TypeText
	}
	// Encryption is checked by checkEncrypted; objects refuse it in rows.
	field.Encrypted = false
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
		return api.BadRequest("A form needs a name")
	}
	if !slugPattern.MatchString(form.Slug) {
		return api.BadRequest("The link must be 3-60 lowercase letters, numbers and dashes, not starting or ending with a dash")
	}
	definition := form.Definition
	if strings.TrimSpace(definition.Title) == "" {
		return api.BadRequest("A form needs a title")
	}
	questions := definition.Questions()
	if len(questions) == 0 {
		return api.BadRequest("A form needs at least one question")
	}
	if len(questions) > MaxQuestions {
		return api.BadRequest("A form can ask at most %d questions", MaxQuestions)
	}
	if err := checkEncrypted(questions); err != nil {
		return err
	}
	fields := make([]meta.FieldDef, len(questions))
	for i, q := range questions {
		fields[i] = standIn(q.Def())
	}
	for _, p := range definition.Pickers() {
		if p.ReferenceTo == nil || strings.TrimSpace(*p.ReferenceTo) == "" {
			return api.BadRequest("%s needs an object to look up", p.What())
		}
	}
	if err := objects.ValidateFields(fields); err != nil {
		return err
	}
	if err := checkLayout(questions); err != nil {
		return err
	}
	if err := checkCalculations(definition); err != nil {
		return err
	}
	if err := checkRules(definition); err != nil {
		return err
	}
	if len(definition.Statuses) > MaxStatuses {
		return api.BadRequest("A form can have at most %d statuses", MaxStatuses)
	}
	seen := map[string]bool{}
	for _, status := range definition.Statuses {
		if len([]rune(status)) > MaxStatusLength {
			return api.BadRequest("Status '%s' is longer than %d characters", status, MaxStatusLength)
		}
		if seen[strings.ToLower(status)] {
			return api.BadRequest("Status '%s' is listed twice", status)
		}
		seen[strings.ToLower(status)] = true
	}
	if err := checkConfirmation(definition); err != nil {
		return err
	}
	return checkPayment(definition)
}

// checkConfirmation: a confirmation goes to an email question, and says
// something.
func checkConfirmation(d Definition) error {
	c := d.ConfirmationEmail
	if c == nil {
		return nil
	}
	if strings.TrimSpace(c.AccountID) == "" {
		return api.BadRequest("Choose the email account the confirmation is sent from")
	}
	q, ok := d.Question(c.ToQuestion)
	if !ok || q.Type != meta.TypeEmail {
		return api.BadRequest("Choose the email question the confirmation goes to")
	}
	if strings.TrimSpace(c.Subject) == "" || strings.ContainsAny(c.Subject, "\r\n") {
		return api.BadRequest("Give the confirmation email a one-line subject")
	}
	if strings.TrimSpace(c.Body) == "" {
		return api.BadRequest("Write the confirmation email's message")
	}
	return nil
}

// checkLayout: every width is one the page can draw.
func checkLayout(questions []Question) error {
	for _, q := range questions {
		if !Widths[q.Width] {
			return api.BadRequest("'%s' must take a quarter, a third, a half, two thirds, three quarters or all of a row", q.Label)
		}
		for _, column := range q.Fields {
			if !Widths[column.Width] {
				return api.BadRequest("'%s' in '%s' must take a quarter, a third, a half, two thirds, three quarters or all of a row", column.Label, q.Label)
			}
		}
	}
	return nil
}

// SubmitText is the button's wording, or nothing when the form has none of
// its own: the page then says it in the visitor's language.
func (d Definition) SubmitText() string {
	if d.SubmitLabel != nil && strings.TrimSpace(*d.SubmitLabel) != "" {
		return *d.SubmitLabel
	}
	return ""
}

// ThankYou is what the person sees once their entry is saved, or nothing
// when the form leaves it to the page.
func (d Definition) ThankYou() string {
	if d.SuccessMessage != nil && strings.TrimSpace(*d.SuccessMessage) != "" {
		return *d.SuccessMessage
	}
	return ""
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
			return api.BadRequest("'%s' already has answers, so its kind of answer cannot change; add a new question instead", old.Label)
		}
		for _, oldColumn := range old.Fields {
			for _, column := range q.Fields {
				if column.APIName == oldColumn.APIName && column.Type != oldColumn.Type {
					return api.BadRequest("'%s' in '%s' already has answers, so its kind of answer cannot change", oldColumn.Label, old.Label)
				}
			}
		}
	}
	for _, old := range previous.Pickers() {
		p, ok := next.Picker(old.Name())
		if ok && p.ReferenceTo != nil && old.ReferenceTo != nil && *p.ReferenceTo != *old.ReferenceTo {
			return api.BadRequest("%s already has answers, so it cannot look up another object; add a new one instead", old.What())
		}
	}
	return nil
}
