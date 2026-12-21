package app

import (
	"context"
	"net/http"
	"strconv"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// A view can read a form's entries instead of an object's records; see
// forms.Report. Only those who may see the form's entries (administrators
// and the profiles it names) may run one, whoever else it is shared with.

func (a *App) formViewRoutes(router *api.Router) {
	router.Handle("GET /api/views/form-fields", a.formViewFields)
}

// viewReadable is whether the caller may run a view's definition: read its
// object, or see its form's entries.
func (a *App) viewReadable(ctx context.Context, definition meta.ViewDef, caller *auth.Context) bool {
	if definition.Form == nil {
		return caller.Object(definition.ObjectAPIName).Read
	}
	if caller.IsAdmin {
		return true
	}
	f, err := forms.ByID(ctx, a.DB, definition.Form.ID)
	return err == nil && f != nil && f.EntriesOpenTo(caller)
}

// viewForm is the form a view reads, and every field its view can use.
func (a *App) viewForm(ctx context.Context, caller *auth.Context, source meta.ViewForm) (*forms.Form, []meta.FieldDef, error) {
	f, err := forms.ByID(ctx, a.DB, source.ID)
	if err != nil {
		return nil, nil, err
	}
	if f == nil {
		return nil, nil, api.Fail(http.StatusNotFound, "This view's form is gone")
	}
	if !f.EntriesOpenTo(caller) {
		return nil, nil, api.Fail(http.StatusForbidden, "You can't see this form's entries")
	}
	fields, err := f.Definition.ReportFields(source.Rows)
	return f, fields, err
}

// formViewFields is the fields a view of ?form= can use, with ?rows= a
// repeating question to have a line per row of.
func (a *App) formViewFields(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	params := r.URL.Query()
	_, fields, err := a.viewForm(r.Context(), caller, meta.ViewForm{ID: params.Get("form"), Rows: params.Get("rows")})
	return fields, err
}

// validateFormView refuses a view of a form's entries that cannot run.
func (a *App) validateFormView(r *http.Request, caller *auth.Context, definition meta.ViewDef) error {
	if definition.ObjectAPIName != "" {
		return api.Fail(http.StatusBadRequest, "A view reads an object or a form, not both")
	}
	_, fields, err := a.viewForm(r.Context(), caller, *definition.Form)
	if err != nil {
		return err
	}
	return forms.CheckReport(definition, meta.ObjectSchema{Fields: fields})
}

// formViewResult runs a view of a form's entries: page and sort as a list
// screen asks, its lookups labelled.
func (a *App) formViewResult(ctx context.Context, caller *auth.Context, definition meta.ViewDef, search string, sort *meta.ViewSort, page int) (viewResult, error) {
	f, fields, err := a.viewForm(ctx, caller, *definition.Form)
	if err != nil {
		return viewResult{}, err
	}
	entries, err := forms.AllEntries(ctx, a.DB, f.ID)
	if err != nil {
		return viewResult{}, err
	}
	for i := range entries {
		entries[i].Data = forms.OpenAnswers(a.Cipher, *f, entries[i].Data)
	}
	entries = f.Visible(caller, entries)
	schema := meta.ObjectSchema{Fields: fields}
	if sort != nil {
		if field, ok := schema.Field(sort.Field); !ok || field.Type == meta.TypeRepeat {
			sort = nil
		}
	}
	result, summary, err := forms.Report(f.Definition, entries, definition, search, sort, page)
	if err != nil {
		return viewResult{}, err
	}
	labels := a.labelLines(ctx, caller, schema, definition.SummarizeBy, result.Records, summary)
	columns := make([]meta.FieldDef, 0, len(definition.Columns))
	for _, name := range definition.Columns {
		if field, ok := schema.Field(name); ok {
			columns = append(columns, field)
		}
	}
	return viewResult{Definition: definition, Columns: columns, Fields: fields, Labels: labels, Page: result, Summary: summary}, nil
}

// labelLines names the records the lines' lookup answers point at, and
// the groups' when grouped by a lookup, as the caller sees them; by id. One
// that is gone keeps its id.
func (a *App) labelLines(ctx context.Context, caller *auth.Context, schema meta.ObjectSchema, groupedBy []string,
	lines []records.Record, summary *records.Summary) map[string]string {
	all := append([]records.Record{}, lines...)
	if summary != nil {
		for _, g := range summary.Groups {
			all = append(all, g.Records...)
		}
	}
	service := a.newRecordService(caller)
	labels := map[string]string{}
	name := func(object, id string) string {
		if label, seen := labels[id]; seen {
			return label
		}
		labels[id] = id
		if target, err := a.schema(ctx, object); err == nil {
			if record, err := service.Get(ctx, *target, id); err == nil {
				labels[id] = meta.DisplayString(record.Data[target.NameField])
			}
		}
		return labels[id]
	}
	for _, field := range schema.Fields {
		if field.Type != meta.TypeReference || field.ReferenceTo == nil {
			continue
		}
		for _, line := range all {
			if id, ok := line.Data[field.APIName].(string); ok && id != "" {
				line.References[field.APIName] = records.Ref{ID: id, Label: name(*field.ReferenceTo, id)}
			}
		}
		if summary == nil {
			continue
		}
		for level, grouped := range groupedBy {
			if grouped != field.APIName {
				continue
			}
			for _, g := range summary.Groups {
				if key := g.Keys[level]; key != nil {
					name(*field.ReferenceTo, *key)
				}
			}
		}
	}
	return labels
}

// formViewQuery is the page and the clicked sort a list screen asks for.
func formViewQuery(r *http.Request) (string, *meta.ViewSort, int) {
	params := r.URL.Query()
	page, _ := strconv.Atoi(params.Get("page"))
	var sort *meta.ViewSort
	if field := params.Get("sortField"); field != "" {
		sort = &meta.ViewSort{Field: field, Direction: meta.Asc}
		if params.Get("sortDirection") == string(meta.Desc) {
			sort.Direction = meta.Desc
		}
	}
	return params.Get("search"), sort, page
}
