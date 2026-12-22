package app

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// A lookup on a public form offers records to people who are not
// signed in. The form reads them as the system, and only ever sends back a
// record's id, the fields the form says label it, and the fields it lets
// the form's formulas read. A private object's records are for the people
// who may see them: a visitor who is not signed in is offered none, and
// someone signed in only those they own or an access rule shares with them.

// lookupReader reads records for forms, seeing every record and field.
func (a *App) lookupReader() *records.Service {
	return a.newRecordService(&auth.Context{IsAdmin: true, Name: "Forms"})
}

// lookupReaderFor reads records for a form filled in by viewer, nil when
// nobody is signed in: every field, but only the private records the
// viewer may see. Nil when a visitor would see none of the object.
func (a *App) lookupReaderFor(viewer *auth.Context, schema meta.ObjectSchema) *records.Service {
	reader := a.lookupReader()
	if schema.SharingModel != meta.SharingPrivate {
		return reader
	}
	if viewer == nil {
		return nil
	}
	reader.ShareAs = viewer
	return reader
}

// A lookup search sends back at most MaxLookupChoices.
const MaxLookupChoices = 25

type lookupRequest struct {
	Values  map[string]any `json:"values"`
	Prefill forms.Prefill  `json:"prefill"`
	Search  string         `json:"search"`
	// Row is which row a lookup in repeating rows is in, counting from 0.
	Row int `json:"row"`
	// ID asks for one record instead of a search, to name an answer the
	// form was prefilled with. It comes back only if the lookup offers it.
	ID string `json:"id"`
}

type lookupChoice struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// Fields is what the lookup lets the form's formulas read of the record.
	Fields map[string]any `json:"fields,omitempty"`
}

type lookupReply struct {
	Choices []lookupChoice `json:"choices"`
	// More is true when there may be other matches: type more to narrow.
	More bool `json:"more"`
}

// lookupPicker is the open form's lookup named in the path, a question or
// rows.field, and the object it looks up.
func (a *App) lookupPicker(r *http.Request) (*forms.Form, forms.Picker, meta.ObjectSchema, error) {
	f, err := a.openForm(r)
	if err != nil {
		return nil, forms.Picker{}, meta.ObjectSchema{}, err
	}
	p, ok := f.Definition.Picker(r.PathValue("question"))
	if !ok {
		return nil, forms.Picker{}, meta.ObjectSchema{}, api.Fail(http.StatusNotFound, "Question not found")
	}
	schema, err := a.lookupSchema(r.Context(), p)
	return f, p, schema, err
}

func (a *App) lookupSchema(ctx context.Context, p forms.Picker) (meta.ObjectSchema, error) {
	schemas, err := a.lookupReader().Schemas(ctx)
	if err != nil {
		return meta.ObjectSchema{}, err
	}
	schema, ok := schemas[*p.ReferenceTo]
	if !ok {
		return meta.ObjectSchema{}, api.Fail(http.StatusNotFound, "This question's records are no longer available")
	}
	return schema, nil
}

// lookupChoices is the records a lookup offers, given the answers so far
// and what has been typed, in name order.
func (a *App) lookupChoices(r *http.Request) (any, error) {
	if a.LookupLimiter != nil && !a.LookupLimiter.Allow(a.ClientIP(r)) {
		return nil, api.Fail(http.StatusTooManyRequests, "Too many searches from your address. Please try again later.")
	}
	f, p, schema, err := a.lookupPicker(r)
	if err != nil {
		return nil, err
	}
	var input lookupRequest
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	return a.findChoices(r.Context(), auth.From(r), f.Definition, p, schema, input)
}

type previewLookup struct {
	lookupRequest
	Definition forms.Definition `json:"definition"`
	Question   string           `json:"question"`
}

// previewChoices is lookupChoices for a form as it stands in the builder,
// saved or not, so the preview offers what the form will.
func (a *App) previewChoices(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminForms); err != nil {
		return nil, err
	}
	var input previewLookup
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	forms.Normalize(&input.Definition)
	p, ok := input.Definition.Picker(input.Question)
	if !ok || p.ReferenceTo == nil {
		return nil, api.Fail(http.StatusNotFound, "Question not found")
	}
	schemas, err := a.lookupReader().Schemas(r.Context())
	if err != nil {
		return nil, err
	}
	if err := forms.CheckLookups(input.Definition, schemas); err != nil {
		return nil, err
	}
	// CheckLookups has seen that every object looked up is there.
	return a.findChoices(r.Context(), auth.From(r), input.Definition, p, schemas[*p.ReferenceTo], input.lookupRequest)
}

// findChoices is the records that match what was typed and pass the
// lookup's filters, in name order. A lookup in rows reads the row it is in.
func (a *App) findChoices(ctx context.Context, viewer *auth.Context, definition forms.Definition, p forms.Picker, schema meta.ObjectSchema, input lookupRequest) (lookupReply, error) {
	reader := a.lookupReaderFor(viewer, schema)
	if reader == nil {
		return lookupReply{Choices: []lookupChoice{}}, nil
	}
	read, readFailed := a.formRecords(ctx, viewer)
	values := forms.Values(definition, input.Values, input.Prefill, read)
	var row map[string]any
	if p.In != nil {
		row = forms.RowValues(definition, input.Values, input.Prefill, read, p.In.APIName, input.Row)
	}
	filters, logic := p.Query(values, row)
	if failed := readFailed(); failed != nil {
		return lookupReply{}, failed
	}
	if input.ID != "" {
		if _, err := uuid.Parse(input.ID); err != nil {
			return lookupReply{Choices: []lookupChoice{}}, nil
		}
		filters, logic = withID(filters, logic, input.ID)
	}
	found, err := reader.List(ctx, schema, records.ListQuery{
		PageSize: MaxLookupChoices + 1, Search: strings.TrimSpace(input.Search), SearchFields: p.Searched(schema),
		SortField: schema.NameField, SortDirection: meta.Asc, Filters: filters, FilterLogic: logic,
	})
	if err != nil {
		return lookupReply{}, err
	}
	reply := lookupReply{Choices: []lookupChoice{}}
	for i, record := range found.Records {
		if i == MaxLookupChoices {
			reply.More = true
			break
		}
		choice := lookupChoice{ID: record.ID, Label: choiceLabel(p, schema, record)}
		if p.Lookup != nil && len(p.Lookup.Expose) > 0 {
			choice.Fields = map[string]any{}
			for _, name := range p.Lookup.Expose {
				choice.Fields[name] = record.Data[name]
			}
		}
		reply.Choices = append(reply.Choices, choice)
	}
	return reply, nil
}

// formRecords reads, as the system, the records a form's lookups picked,
// for what they let its formulas read. A record that cannot be read, or
// that viewer may not see, reads as none; a submission naming it is
// refused by checkLookups anyway. The second function says whether reading
// any of them went wrong, which must not pass for a blank answer.
func (a *App) formRecords(ctx context.Context, viewer *auth.Context) (forms.Records, func() error) {
	all := a.lookupReader()
	var failed error
	var schemas map[string]meta.ObjectSchema
	return func(object, id string) map[string]any {
		if _, err := uuid.Parse(id); err != nil {
			return nil
		}
		if schemas == nil {
			found, err := all.Schemas(ctx)
			if err != nil {
				failed = err
				return nil
			}
			schemas = found
		}
		schema, ok := schemas[object]
		if !ok {
			return nil
		}
		reader := a.lookupReaderFor(viewer, schema)
		if reader == nil {
			return nil
		}
		record, err := reader.Get(ctx, schema, id)
		if err != nil {
			if !api.IsAbort(err) {
				failed = err
			}
			return nil
		}
		return record.Data
	}, func() error { return failed }
}

// choiceLabel is the record as the form shows it: its chosen fields, as
// text, joined.
func choiceLabel(p forms.Picker, schema meta.ObjectSchema, record records.Record) string {
	var parts []string
	for _, name := range p.Shown(schema) {
		text := meta.DisplayString(record.Data[name])
		if ref, ok := record.References[name]; ok {
			text = ref.Label
		}
		if field, ok := schema.Field(name); ok && field.Type == meta.TypePicklist {
			for _, option := range field.PicklistValues {
				if option.Value == text {
					text = option.Label
				}
			}
		}
		if strings.TrimSpace(text) != "" {
			parts = append(parts, text)
		}
	}
	if len(parts) == 0 {
		return record.ID
	}
	return strings.Join(parts, " · ")
}

// pick is one lookup answer in saved data: the record's id, and the row it
// is in, if any.
type pick struct {
	id    string
	row   map[string]any
	index int
}

// picks is every answer to the lookup in the saved data.
func picks(p forms.Picker, data map[string]any) []pick {
	if p.In == nil {
		if id, ok := data[p.APIName].(string); ok {
			return []pick{{id: id}}
		}
		return nil
	}
	rows, _ := data[p.In.APIName].([]any)
	var all []pick
	for i, item := range rows {
		row, _ := item.(map[string]any)
		if id, ok := row[p.APIName].(string); ok {
			all = append(all, pick{id: id, row: row, index: i})
		}
	}
	return all
}

// checkLookups refuses a lookup answer the form would not have offered: a
// record that is gone, or one its filter leaves out given the other answers
// and, in rows, its row's.
func (a *App) checkLookups(ctx context.Context, viewer *auth.Context, f forms.Form, data meta.Data) error {
	var errs []api.FieldError
	for _, p := range f.Definition.Pickers() {
		chosen := picks(p, data)
		if len(chosen) == 0 {
			continue
		}
		schema, err := a.lookupSchema(ctx, p)
		if err != nil {
			return err
		}
		for _, c := range chosen {
			offered, err := a.offers(ctx, viewer, p, schema, c.id, data, c.row)
			if err != nil {
				return err
			}
			if offered {
				continue
			}
			name, what := p.APIName, p.Label
			if p.In != nil {
				name = p.In.APIName
				what = fmt.Sprintf("%s in %s row %d", p.Label, p.In.Label, c.index+1)
			}
			errs = append(errs, api.FieldError{Field: &name, Message: "That choice for " + what + " is not available; please choose again"})
		}
	}
	if len(errs) > 0 {
		return api.ValidationFailure{Errors: errs}
	}
	return nil
}

// offers is whether the lookup would offer the record, given the answers:
// it still exists and passes the filters.
func (a *App) offers(ctx context.Context, viewer *auth.Context, p forms.Picker, schema meta.ObjectSchema, id string, values, row map[string]any) (bool, error) {
	reader := a.lookupReaderFor(viewer, schema)
	if _, err := uuid.Parse(id); err != nil || reader == nil {
		return false, nil
	}
	filters, logic := p.Query(values, row)
	filters, logic = withID(filters, logic, id)
	found, err := reader.List(ctx, schema, records.ListQuery{PageSize: 1, Filters: filters, FilterLogic: logic})
	if err != nil {
		return false, err
	}
	return len(found.Records) > 0, nil
}

// lookupLabels names every record the entries' lookup answers point at, in
// questions and rows, by id, as the admin sees them. A record since deleted
// keeps its id.
func (a *App) lookupLabels(ctx context.Context, caller *auth.Context, f forms.Form, entries []forms.Entry) (map[string]string, error) {
	labels := map[string]string{}
	service := a.newRecordService(caller)
	for _, p := range f.Definition.Pickers() {
		schema, err := a.lookupSchema(ctx, p)
		if api.IsAbort(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			for _, c := range picks(p, e.Data) {
				if labels[c.id] != "" {
					continue
				}
				record, err := service.Get(ctx, schema, c.id)
				if api.IsAbort(err) {
					continue
				}
				if err != nil {
					return nil, err
				}
				labels[c.id] = meta.DisplayString(record.Data[schema.NameField])
			}
		}
	}
	return labels, nil
}

// withID narrows a lookup's filters to one record.
func withID(filters []meta.ViewFilter, logic, id string) ([]meta.ViewFilter, string) {
	filters = append(filters, meta.ViewFilter{Field: "id", Op: meta.OpEq, Value: id})
	if logic != "" {
		logic = fmt.Sprintf("(%s) AND %d", logic, len(filters))
	}
	return filters, logic
}
