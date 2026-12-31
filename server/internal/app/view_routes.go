package app

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Views: one saved definition serves an object's list screen, a report and
// a dashboard tile. Running one goes through the same query builder and
// permissions as any other read.
func (a *App) viewRoutes(router *api.Router) {
	router.Handle("GET /api/views", a.listViews)
	router.Handle("POST /api/views", a.createView)
	router.Handle("POST /api/views/preview", a.previewView)
	router.Handle("GET /api/views/{id}", a.showView)
	router.Handle("PATCH /api/views/{id}", a.updateView)
	router.Handle("DELETE /api/views/{id}", a.deleteView)
	router.Handle("GET /api/views/{id}/run", a.runView)
	router.Handle("POST /api/views/{id}/exported", a.viewExported)
	router.Handle("PUT /api/views/{id}/pin", a.pinView)
	router.Handle("DELETE /api/views/{id}/pin", a.unpinView)
}

type viewSummary struct {
	ID                string               `json:"id"`
	Name              string               `json:"name"`
	Description       *string              `json:"description,omitempty"`
	ObjectAPIName     string               `json:"objectApiName"`
	Definition        meta.ViewDef         `json:"definition"`
	Visibility        store.ViewVisibility `json:"visibility"`
	VisibleToProfiles []string             `json:"visibleToProfiles"`
	IsDefault         bool                 `json:"isDefault"`
	CreatedBy         *string              `json:"createdBy,omitempty"`
	CanEdit           bool                 `json:"canEdit"`
	// Pinned is true for the view the caller's list of its object opens on.
	Pinned    bool      `json:"pinned"`
	UpdatedAt *api.Time `json:"updatedAt,omitempty"`
}

func summarizeView(v store.SavedView, caller *auth.Context) viewSummary {
	return viewSummary{ID: v.ID, Name: v.Name, Description: v.Description, ObjectAPIName: v.ObjectAPIName,
		Definition: v.Definition, Visibility: v.Visibility, VisibleToProfiles: v.VisibleToProfiles,
		IsDefault: v.IsDefault, CreatedBy: v.CreatedBy, CanEdit: viewEditable(v, caller), UpdatedAt: api.TimeOf(v.UpdatedAt)}
}

// viewVisible decides who may open a view. Views are metadata, not
// records, so record sharing does not apply.
func viewVisible(v store.SavedView, caller *auth.Context) bool {
	return sharedWith(caller, v.Visibility, v.VisibleToProfiles, v.CreatedBy)
}

// viewEditable is true for the view's maker and for administrators.
func viewEditable(v store.SavedView, caller *auth.Context) bool {
	return madeBy(caller, v.CreatedBy)
}

// sharedWith is whether the caller may open something shared the way views
// and dashboards are: by its maker, with everyone, or with profiles.
func sharedWith(caller *auth.Context, visibility store.ViewVisibility, profiles []string, createdBy *string) bool {
	if madeBy(caller, createdBy) {
		return true
	}
	switch visibility {
	case store.ViewShared:
		return true
	case store.ViewProfiles:
		for _, profile := range profiles {
			if caller.ProfileID != nil && strings.EqualFold(profile, *caller.ProfileID) {
				return true
			}
		}
	}
	return false
}

// madeBy is true for the maker and for administrators.
func madeBy(caller *auth.Context, createdBy *string) bool {
	return caller.IsAdmin || (createdBy != nil && strings.EqualFold(*createdBy, caller.UserID))
}

// listViews is every view the caller may open; ?object= narrows to one
// object, which is what a list screen asks for.
func (a *App) listViews(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	views, err := store.Views(r.Context(), a.DB, r.URL.Query().Get("object"))
	if err != nil {
		return nil, err
	}
	pinned, err := store.PinnedViews(r.Context(), a.DB, caller.UserID)
	if err != nil {
		return nil, err
	}
	out := []viewSummary{}
	for _, v := range views {
		if open, err := a.canOpenView(r.Context(), &v, caller); err != nil {
			return nil, err
		} else if open {
			summary := summarizeView(v, caller)
			summary.Pinned = strings.EqualFold(pinned[v.ObjectAPIName], v.ID)
			out = append(out, summary)
		}
	}
	return out, nil
}

// pinView makes a view the one the caller's list of its object opens on,
// in place of any other they pinned there.
func (a *App) pinView(r *http.Request) (any, error) {
	return a.setPin(r, true)
}

// unpinView takes the caller's pin off a view. The list then opens on the
// view they used last, or the object's default.
func (a *App) unpinView(r *http.Request) (any, error) {
	return a.setPin(r, false)
}

func (a *App) setPin(r *http.Request, on bool) (any, error) {
	v, caller, err := a.findView(r)
	if err != nil {
		return nil, err
	}
	if caller.IsToken() {
		return nil, api.Fail(http.StatusForbidden, "Pinned views belong to people, not API tokens")
	}
	pinned, err := store.PinnedViews(r.Context(), a.DB, caller.UserID)
	if err != nil {
		return nil, err
	}
	switch {
	case on:
		err = store.PinView(r.Context(), a.DB, caller.UserID, v.ObjectAPIName, v.ID)
	case strings.EqualFold(pinned[v.ObjectAPIName], v.ID):
		err = store.PinView(r.Context(), a.DB, caller.UserID, v.ObjectAPIName, "")
	}
	if err != nil {
		return nil, err
	}
	summary := summarizeView(*v, caller)
	summary.Pinned = on
	return summary, nil
}

// findView is a view the caller may open, or a 404 that does not say
// whether it exists.
func (a *App) findView(r *http.Request) (*store.SavedView, *auth.Context, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, nil, err
	}
	v, err := store.ViewByID(r.Context(), a.DB, r.PathValue("id"))
	if err != nil {
		return nil, nil, err
	}
	if open, err := a.canOpenView(r.Context(), v, caller); err != nil {
		return nil, nil, err
	} else if !open {
		return nil, nil, api.Fail(http.StatusNotFound, "View not found")
	}
	return v, caller, nil
}

func (a *App) showView(r *http.Request) (any, error) {
	v, caller, err := a.findView(r)
	if err != nil {
		return nil, err
	}
	return summarizeView(*v, caller), nil
}

type viewInput struct {
	Name              string                `json:"name"`
	Description       *string               `json:"description"`
	Definition        meta.ViewDef          `json:"definition"`
	Visibility        *store.ViewVisibility `json:"visibility"`
	VisibleToProfiles []string              `json:"visibleToProfiles"`
	IsDefault         *bool                 `json:"isDefault"`
}

func (a *App) createView(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	var input viewInput
	if err := api.DecodeRequired(r, &input, "name", "definition"); err != nil {
		return nil, err
	}
	v := store.SavedView{Visibility: store.ViewPrivate, CreatedBy: &caller.UserID}
	if err := a.applyViewInput(r, caller, &v, input); err != nil {
		return nil, err
	}
	if err := store.SaveView(r.Context(), a.DB, &v); err != nil {
		return nil, err
	}
	return summarizeView(v, caller), nil
}

func (a *App) updateView(r *http.Request) (any, error) {
	v, caller, err := a.findView(r)
	if err != nil {
		return nil, err
	}
	if !viewEditable(*v, caller) {
		return nil, api.Fail(http.StatusForbidden, "Only the person who created this view, or an administrator, can change it")
	}
	var input viewInput
	if err := api.DecodeRequired(r, &input, "name", "definition"); err != nil {
		return nil, err
	}
	if err := a.applyViewInput(r, caller, v, input); err != nil {
		return nil, err
	}
	if err := store.SaveView(r.Context(), a.DB, v); err != nil {
		return nil, err
	}
	return summarizeView(*v, caller), nil
}

// applyViewInput checks the input and copies it onto the view. Only an
// administrator sets an object's default view, and a private view cannot
// be one, since nobody else could open it.
func (a *App) applyViewInput(r *http.Request, caller *auth.Context, v *store.SavedView, input viewInput) error {
	if strings.TrimSpace(input.Name) == "" {
		return api.Fail(http.StatusBadRequest, "A view needs a name")
	}
	if err := a.validateViewDef(r, caller, input.Definition); err != nil {
		return err
	}
	v.Name, v.Description, v.Definition = input.Name, input.Description, input.Definition
	if input.Visibility != nil {
		v.Visibility = *input.Visibility
	}
	if input.VisibleToProfiles != nil {
		v.VisibleToProfiles = input.VisibleToProfiles
	}
	if input.IsDefault != nil {
		v.IsDefault = *input.IsDefault
		if v.IsDefault && !caller.IsAdmin {
			return api.Fail(http.StatusForbidden, "Only an administrator can set the default view for an object")
		}
	}
	if v.IsDefault && v.Definition.Form != nil {
		return api.Fail(http.StatusBadRequest, "A view of form entries has no list screen to open first")
	}
	if v.IsDefault && v.Visibility == store.ViewPrivate {
		return api.Fail(http.StatusBadRequest, "A private view cannot be the default for everyone")
	}
	return nil
}

func (a *App) deleteView(r *http.Request) (any, error) {
	v, caller, err := a.findView(r)
	if err != nil {
		return nil, err
	}
	if !viewEditable(*v, caller) {
		return nil, api.Fail(http.StatusForbidden, "Only the person who created this view, or an administrator, can delete it")
	}
	return nil, store.DeleteView(r.Context(), a.DB, v.ID)
}

// validateViewDef refuses a definition that cannot run: unknown columns
// and filters, filters or sorts on encrypted fields, and summaries that
// cannot be grouped.
func (a *App) validateViewDef(r *http.Request, caller *auth.Context, definition meta.ViewDef) error {
	if definition.Form != nil {
		if err := definition.LayoutError(meta.ObjectSchema{}); err != nil {
			return api.Fail(http.StatusBadRequest, err.Error())
		}
		return a.validateFormView(r, caller, definition)
	}
	service, schema, err := a.viewService(r, caller, definition.ObjectAPIName)
	if err != nil {
		return err
	}
	if !caller.Object(schema.APIName).Read {
		return api.Fail(http.StatusForbidden, "You do not have access to "+schema.LabelPlural)
	}
	schemas, err := service.Schemas(r.Context())
	if err != nil {
		return err
	}
	for _, column := range definition.Columns {
		if records.IsPath(column) {
			if _, err := records.ValidateColumn(column, schema, schemas); err != nil {
				return err
			}
		} else if _, ok := schema.Field(column); !ok && !records.IsSystemField(column) {
			return api.BadRequest("Unknown column '%s'", column)
		}
	}
	for _, filter := range definition.Filters {
		field, ok := schema.Field(filter.Field)
		if !ok && !records.IsSystemField(filter.Field) {
			return api.BadRequest("Unknown filter field '%s'", filter.Field)
		}
		if filter.Op.IsRelativeDate() {
			if err := records.CheckDateFilter(filter, field, !ok); err != nil {
				return err
			}
		}
	}
	// An encrypted value is different every time it is stored, so the
	// database has nothing to compare or order by.
	names := []string{}
	for _, filter := range definition.Filters {
		names = append(names, filter.Field)
	}
	for _, sort := range definition.Sorts {
		names = append(names, sort.Field)
	}
	if err := definition.LayoutError(schema); err != nil {
		return api.Fail(http.StatusBadRequest, err.Error())
	}
	// A kanban column or a calendar day shows the field's value, and a
	// calendar narrows by it, so the layout field is treated as a filter.
	names = append(names, definition.LayoutFields()...)
	for _, name := range names {
		// Filtering or sorting on a hidden field reveals its values, so a
		// view cannot do either; running one that does is refused too.
		if field, ok := schema.Field(name); ok && caller.FieldAccess(schema.APIName, name) == meta.FieldHidden {
			return api.Fail(http.StatusForbidden, fmt.Sprintf("You cannot filter or sort on '%s'", field.Label))
		}
		if field, ok := schema.Field(name); ok && field.Incomparable() != "" {
			return api.BadRequest("'%s' is %s, so it cannot be filtered or sorted on", field.Label, field.Incomparable())
		}
	}
	return service.Summarizer(schema).Validate(definition)
}

// viewService is the record service for a view's object, as the caller.
func (a *App) viewService(r *http.Request, caller *auth.Context, object string) (*records.Service, meta.ObjectSchema, error) {
	schema, err := a.schema(r.Context(), object)
	if err != nil {
		return nil, meta.ObjectSchema{}, err
	}
	return a.newRecordService(caller), *schema, nil
}

type viewResult struct {
	Definition meta.ViewDef    `json:"definition"`
	Columns    []meta.FieldDef `json:"columns"`
	// Fields is every field a view of a form's entries can use, which has
	// no object to look them up on.
	Fields []meta.FieldDef `json:"fields,omitempty"`
	// Labels names the records that lookup groups point at, by group key,
	// for the group headings.
	Labels  map[string]string `json:"labels,omitempty"`
	Page    records.Page      `json:"page"`
	Summary *records.Summary  `json:"summary,omitempty"`
}

func (a *App) runView(r *http.Request) (any, error) {
	v, caller, err := a.findView(r)
	if err != nil {
		return nil, err
	}
	return a.executeView(r, caller, v.Definition)
}

// previewView runs a definition that is not saved, for the view builder.
func (a *App) previewView(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	var definition meta.ViewDef
	if err := api.Decode(r, &definition); err != nil {
		return nil, err
	}
	return a.executeView(r, caller, definition)
}

// executeView runs a definition. ?search= narrows it and ?sortField= with
// ?sortDirection= reorders it, as typed or clicked on a list screen,
// without changing it. A click on a column that has no order, such as an
// encrypted one, is ignored.
func (a *App) executeView(r *http.Request, caller *auth.Context, definition meta.ViewDef) (any, error) {
	if definition.Form != nil {
		search, sort, page := formViewQuery(r)
		return a.formViewResult(r.Context(), caller, definition, search, sort, page)
	}
	service, schema, err := a.viewService(r, caller, definition.ObjectAPIName)
	if err != nil {
		return nil, err
	}
	definition = service.Readable(schema, definition)
	params := r.URL.Query()
	page, _ := strconv.Atoi(params.Get("page"))
	query := records.ListQuery{Page: page, PageSize: definition.RowLimit, Search: params.Get("search"),
		Filters: definition.Filters, Sorts: definition.Sorts}
	if definition.FilterLogic != nil {
		query.FilterLogic = *definition.FilterLogic
	}
	if field := params.Get("sortField"); field != "" {
		stored, ok := schema.Field(field)
		sortable := ok && stored.Incomparable() == "" &&
			caller.FieldAccess(schema.APIName, field) != meta.FieldHidden
		if records.IsSystemField(field) || sortable {
			query.SortField, query.SortDirection = field, meta.Asc
			if params.Get("sortDirection") == string(meta.Desc) {
				query.SortDirection = meta.Desc
			}
		}
	}
	// A calendar asks for the days it shows: ?from= and ?to=, the first
	// shown and the one after the last.
	if from, to := params.Get("from"), params.Get("to"); from != "" || to != "" {
		if query, err = records.CalendarRange(definition, schema, query, from, to); err != nil {
			return nil, err
		}
	}
	result, summary, err := service.Run(r.Context(), schema, query, definition)
	if err != nil {
		return nil, err
	}
	schemas, err := service.Schemas(r.Context())
	if err != nil {
		return nil, err
	}
	labels, err := service.GroupLabels(r.Context(), schema, definition.SummarizeBy, summary)
	if err != nil {
		return nil, err
	}
	return viewResult{Definition: definition, Columns: records.ColumnFields(definition.Columns, schema, schemas, caller),
		Labels: labels, Page: result, Summary: summary}, nil
}

// viewExported records that someone took a view's rows away as a file.
// Runs are not audited: a view backs every list screen, so they happen on
// ordinary browsing. The export is the deliberate act, and the browser
// reports it because that is where the file is made.
func (a *App) viewExported(r *http.Request) (any, error) {
	v, _, err := a.findView(r)
	if err != nil {
		return nil, err
	}
	var report struct {
		Rows int `json:"rows"`
	}
	_ = api.Decode(r, &report)
	detail := map[string]any{"name": v.Name, "object": v.ObjectAPIName, "rows": report.Rows}
	if v.Definition.Form != nil {
		detail["form"] = v.Definition.Form.ID
	}
	a.Audit(r, store.AuditViewExported, AuditOptions{Target: "view", TargetID: v.ID, Detail: detail})
	return nil, nil
}
