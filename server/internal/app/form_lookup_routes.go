package app

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// A lookup question on a public form offers records to people who are not
// signed in. The form reads them as the system, and only ever sends back a
// record's id and the fields the form says label it.

// lookupReader reads records for forms, seeing every record and field.
func (a *App) lookupReader() *records.Service {
	return a.newRecordService(&auth.Context{IsAdmin: true, Name: "Forms"})
}

// Lookup searches read at most this many records looking for matches, and
// send back at most MaxLookupChoices.
const (
	MaxLookupChoices = 25
	lookupPageSize   = 200
	lookupMaxPages   = 10
)

type lookupRequest struct {
	Values map[string]any `json:"values"`
	Search string         `json:"search"`
}

type lookupChoice struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type lookupReply struct {
	Choices []lookupChoice `json:"choices"`
	// More is true when there may be other matches: type more to narrow.
	More bool `json:"more"`
}

// lookupQuestion is the open form's lookup question named in the path, and
// the object it looks up.
func (a *App) lookupQuestion(r *http.Request) (*forms.Form, forms.Question, meta.ObjectSchema, error) {
	f, err := a.openForm(r)
	if err != nil {
		return nil, forms.Question{}, meta.ObjectSchema{}, err
	}
	q, ok := f.Definition.Question(r.PathValue("question"))
	if !ok || !q.IsLookup() {
		return nil, forms.Question{}, meta.ObjectSchema{}, api.Fail(http.StatusNotFound, "Question not found")
	}
	schema, err := a.lookupSchema(r.Context(), q)
	return f, q, schema, err
}

func (a *App) lookupSchema(ctx context.Context, q forms.Question) (meta.ObjectSchema, error) {
	schemas, err := a.lookupReader().Schemas(ctx)
	if err != nil {
		return meta.ObjectSchema{}, err
	}
	schema, ok := schemas[*q.ReferenceTo]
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
	f, q, schema, err := a.lookupQuestion(r)
	if err != nil {
		return nil, err
	}
	var input lookupRequest
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	return a.findChoices(r.Context(), f.Definition, q, schema, input)
}

type previewLookup struct {
	lookupRequest
	Definition forms.Definition `json:"definition"`
	Question   string           `json:"question"`
}

// previewChoices is lookupChoices for a form as it stands in the builder,
// saved or not, so the preview offers what the form will.
func (a *App) previewChoices(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	var input previewLookup
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	forms.Normalize(&input.Definition)
	q, ok := input.Definition.Question(input.Question)
	if !ok || !q.IsLookup() || q.ReferenceTo == nil {
		return nil, api.Fail(http.StatusNotFound, "Question not found")
	}
	schemas, err := a.lookupReader().Schemas(r.Context())
	if err != nil {
		return nil, err
	}
	if err := forms.CheckLookups(input.Definition, schemas); err != nil {
		return nil, err
	}
	schema, err := a.lookupSchema(r.Context(), q)
	if err != nil {
		return nil, err
	}
	return a.findChoices(r.Context(), input.Definition, q, schema, input.lookupRequest)
}

// findChoices reads the object's records in name order, matching what was
// typed, until it has enough that pass the filter.
func (a *App) findChoices(ctx context.Context, definition forms.Definition, q forms.Question, schema meta.ObjectSchema, input lookupRequest) (lookupReply, error) {
	values := forms.Values(definition, input.Values)
	reader := a.lookupReader()
	reply := lookupReply{Choices: []lookupChoice{}}
	for page := 1; page <= lookupMaxPages; page++ {
		found, err := reader.List(ctx, schema, records.ListQuery{
			Page: page, PageSize: lookupPageSize, Search: strings.TrimSpace(input.Search),
			SortField: schema.NameField, SortDirection: meta.Asc,
		})
		if err != nil {
			return lookupReply{}, err
		}
		for _, record := range found.Records {
			if !forms.Matches(q, schema, record.Data, values) {
				continue
			}
			if len(reply.Choices) == MaxLookupChoices {
				reply.More = true
				return reply, nil
			}
			reply.Choices = append(reply.Choices, lookupChoice{ID: record.ID, Label: choiceLabel(q, schema, record)})
		}
		if page*lookupPageSize >= found.Total {
			return reply, nil
		}
	}
	reply.More = true
	return reply, nil
}

// choiceLabel is the record as the form shows it: its chosen fields, as
// text, joined.
func choiceLabel(q forms.Question, schema meta.ObjectSchema, record records.Record) string {
	var parts []string
	for _, name := range forms.ShownFields(q, schema) {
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

// checkLookups refuses a lookup answer the form would not have offered: a
// record that is gone, or one its filter leaves out given the other answers.
func (a *App) checkLookups(ctx context.Context, f forms.Form, data meta.Data) error {
	var errs []api.FieldError
	for _, q := range f.Definition.Questions() {
		id, ok := data[q.APIName].(string)
		if !q.IsLookup() || !ok {
			continue
		}
		schema, err := a.lookupSchema(ctx, q)
		if err != nil {
			return err
		}
		record, err := a.lookupReader().Get(ctx, schema, id)
		if err != nil {
			var failure api.Abort
			if !errors.As(err, &failure) || failure.Status != http.StatusNotFound {
				return err
			}
		}
		if err != nil || !forms.Matches(q, schema, record.Data, data) {
			name := q.APIName
			errs = append(errs, api.FieldError{Field: &name, Message: "That choice for " + q.Label + " is not available; please choose again"})
		}
	}
	if len(errs) > 0 {
		return api.ValidationFailure{Errors: errs}
	}
	return nil
}

// lookupLabels names every record the entries' lookup answers point at, by
// id, as the admin sees them. A record since deleted keeps its id.
func (a *App) lookupLabels(ctx context.Context, caller *auth.Context, f forms.Form, entries []forms.Entry) (map[string]string, error) {
	labels := map[string]string{}
	service := a.newRecordService(caller)
	for _, q := range f.Definition.Questions() {
		if !q.IsLookup() {
			continue
		}
		schema, err := a.lookupSchema(ctx, q)
		if err != nil {
			continue
		}
		for _, e := range entries {
			id, ok := e.Data[q.APIName].(string)
			if !ok || labels[id] != "" {
				continue
			}
			record, err := service.Get(ctx, schema, id)
			if err != nil {
				continue
			}
			labels[id] = meta.DisplayString(record.Data[schema.NameField])
		}
	}
	return labels, nil
}
