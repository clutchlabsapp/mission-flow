package app

import (
	"errors"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Dashboards hold no data of their own: every tile names a view, and each
// view runs as whoever is looking.
func (a *App) dashboardRoutes(router *api.Router) {
	router.Handle("GET /api/dashboards", a.listDashboards)
	router.Handle("POST /api/dashboards", a.createDashboard)
	router.Handle("GET /api/dashboards/{id}", a.showDashboard)
	router.Handle("PATCH /api/dashboards/{id}", a.updateDashboard)
	router.Handle("DELETE /api/dashboards/{id}", a.deleteDashboard)
	router.Handle("GET /api/dashboards/{id}/run", a.runDashboard)
}

type dashboardSummary struct {
	ID                string               `json:"id"`
	Name              string               `json:"name"`
	Description       *string              `json:"description,omitempty"`
	Tiles             []store.Tile         `json:"tiles"`
	Visibility        store.ViewVisibility `json:"visibility"`
	VisibleToProfiles []string             `json:"visibleToProfiles"`
	CreatedBy         *string              `json:"createdBy,omitempty"`
	CanEdit           bool                 `json:"canEdit"`
	UpdatedAt         *api.Time            `json:"updatedAt,omitempty"`
}

func summarizeDashboard(b store.Dashboard, caller *auth.Context) dashboardSummary {
	return dashboardSummary{ID: b.ID, Name: b.Name, Description: b.Description, Tiles: b.Tiles, Visibility: b.Visibility,
		VisibleToProfiles: b.VisibleToProfiles, CreatedBy: b.CreatedBy, CanEdit: madeBy(caller, b.CreatedBy),
		UpdatedAt: api.TimeOf(b.UpdatedAt)}
}

func (a *App) listDashboards(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	all, err := store.Dashboards(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	out := []dashboardSummary{}
	for _, b := range all {
		if sharedWith(caller, b.Visibility, b.VisibleToProfiles, b.CreatedBy) {
			out = append(out, summarizeDashboard(b, caller))
		}
	}
	return out, nil
}

func (a *App) findDashboard(r *http.Request) (*store.Dashboard, *auth.Context, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, nil, err
	}
	b, err := store.DashboardByID(r.Context(), a.DB, r.PathValue("id"))
	if err != nil {
		return nil, nil, err
	}
	if b == nil || !sharedWith(caller, b.Visibility, b.VisibleToProfiles, b.CreatedBy) {
		return nil, nil, api.Fail(http.StatusNotFound, "Dashboard not found")
	}
	return b, caller, nil
}

func (a *App) showDashboard(r *http.Request) (any, error) {
	b, caller, err := a.findDashboard(r)
	if err != nil {
		return nil, err
	}
	return summarizeDashboard(*b, caller), nil
}

type dashboardInput struct {
	Name              string                `json:"name"`
	Description       *string               `json:"description"`
	Tiles             []store.Tile          `json:"tiles"`
	Visibility        *store.ViewVisibility `json:"visibility"`
	VisibleToProfiles []string              `json:"visibleToProfiles"`
}

func (a *App) createDashboard(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	b := store.Dashboard{Visibility: store.ViewPrivate, CreatedBy: &caller.UserID}
	if err := a.applyDashboardInput(r, caller, &b); err != nil {
		return nil, err
	}
	if err := store.SaveDashboard(r.Context(), a.DB, &b); err != nil {
		return nil, err
	}
	return summarizeDashboard(b, caller), nil
}

func (a *App) updateDashboard(r *http.Request) (any, error) {
	b, caller, err := a.findDashboard(r)
	if err != nil {
		return nil, err
	}
	if !madeBy(caller, b.CreatedBy) {
		return nil, api.Fail(http.StatusForbidden, "Only the person who created this dashboard, or an administrator, can change it")
	}
	if err := a.applyDashboardInput(r, caller, b); err != nil {
		return nil, err
	}
	if err := store.SaveDashboard(r.Context(), a.DB, b); err != nil {
		return nil, err
	}
	return summarizeDashboard(*b, caller), nil
}

// applyDashboardInput reads and checks the input onto the dashboard. Each
// tile must name a view its author can see; what each viewer may see is
// decided again whenever the dashboard runs.
func (a *App) applyDashboardInput(r *http.Request, caller *auth.Context, b *store.Dashboard) error {
	var input dashboardInput
	if err := api.DecodeRequired(r, &input, "name", "tiles"); err != nil {
		return err
	}
	if strings.TrimSpace(input.Name) == "" {
		return api.Fail(http.StatusBadRequest, "A dashboard needs a name")
	}
	for _, tile := range input.Tiles {
		v, err := store.ViewByID(r.Context(), a.DB, tile.ViewID)
		if err != nil {
			return err
		}
		if v == nil || !viewVisible(*v, caller) {
			return api.Fail(http.StatusBadRequest, "A tile names a view that does not exist")
		}
		if tile.Kind == store.TileGauge && tile.Target == nil {
			return api.Fail(http.StatusBadRequest, "A gauge needs a target to measure against")
		}
		if tile.Kind.Charts() && !v.Definition.IsSummarized() {
			return api.Fail(http.StatusBadRequest, "'"+v.Name+"' is not summarized, so it has no groups to chart")
		}
	}
	b.Name, b.Description, b.Tiles = input.Name, input.Description, input.Tiles
	if input.Visibility != nil {
		b.Visibility = *input.Visibility
	}
	if input.VisibleToProfiles != nil {
		b.VisibleToProfiles = input.VisibleToProfiles
	}
	return nil
}

func (a *App) deleteDashboard(r *http.Request) (any, error) {
	b, caller, err := a.findDashboard(r)
	if err != nil {
		return nil, err
	}
	if !madeBy(caller, b.CreatedBy) {
		return nil, api.Fail(http.StatusForbidden, "Only the person who created this dashboard, or an administrator, can delete it")
	}
	return nil, store.DeleteDashboard(r.Context(), a.DB, b.ID)
}

// tileResult is what one tile drew, or why it could not: one deleted view
// does not take the page down with it.
type tileResult struct {
	TileID        string            `json:"tileId"`
	ViewName      *string           `json:"viewName,omitempty"`
	ObjectAPIName *string           `json:"objectApiName,omitempty"`
	Definition    *meta.ViewDef     `json:"definition,omitempty"`
	Columns       []meta.FieldDef   `json:"columns,omitempty"`
	Fields        []meta.FieldDef   `json:"fields,omitempty"`
	Labels        map[string]string `json:"labels,omitempty"`
	Page          *records.Page     `json:"page,omitempty"`
	Summary       *records.Summary  `json:"summary,omitempty"`
	Error         *string           `json:"error,omitempty"`
}

func (a *App) runDashboard(r *http.Request) (any, error) {
	b, caller, err := a.findDashboard(r)
	if err != nil {
		return nil, err
	}
	results := []tileResult{}
	for _, tile := range b.Tiles {
		result, err := a.runTile(r, caller, tile)
		if err != nil {
			var abort api.Abort
			if !errors.As(err, &abort) {
				return nil, err // the database failing is not one tile's problem
			}
			reason := abort.Reason
			result = tileResult{TileID: tile.ID, Error: &reason}
		}
		results = append(results, result)
	}
	return results, nil
}

func (a *App) runTile(r *http.Request, caller *auth.Context, tile store.Tile) (tileResult, error) {
	v, err := store.ViewByID(r.Context(), a.DB, tile.ViewID)
	if err != nil {
		return tileResult{}, err
	}
	if open, err := a.canOpenView(r.Context(), v, caller); err != nil {
		return tileResult{}, err
	} else if !open {
		return tileResult{}, api.Fail(http.StatusNotFound, "This tile's view is gone, or is not shared with you")
	}
	if v.Definition.Form != nil {
		result, err := a.formViewResult(r.Context(), caller, v.Definition, "", nil, 1)
		if err != nil {
			return tileResult{}, err
		}
		return tileResult{TileID: tile.ID, ViewName: &v.Name, Definition: &v.Definition, Columns: result.Columns,
			Fields: result.Fields, Labels: result.Labels, Page: &result.Page, Summary: result.Summary}, nil
	}
	service, schema, err := a.viewService(r, caller, v.ObjectAPIName)
	if err != nil {
		return tileResult{}, err
	}
	definition := service.Readable(schema, v.Definition)
	if !measures(definition, tile.Measure) {
		return tileResult{}, api.Fail(http.StatusForbidden, "This tile totals a field you cannot see")
	}
	query := records.ListQuery{Page: 1, PageSize: definition.RowLimit, Filters: definition.Filters, Sorts: definition.Sorts}
	if definition.FilterLogic != nil {
		query.FilterLogic = *definition.FilterLogic
	}
	page, summary, err := service.Run(r.Context(), schema, query, definition)
	if err != nil {
		return tileResult{}, err
	}
	schemas, err := service.Schemas(r.Context())
	if err != nil {
		return tileResult{}, err
	}
	labels, err := service.GroupLabels(r.Context(), schema, definition.SummarizeBy, summary)
	if err != nil {
		return tileResult{}, err
	}
	return tileResult{TileID: tile.ID, ViewName: &v.Name, ObjectAPIName: &v.ObjectAPIName, Definition: &definition,
		Columns: records.ColumnFields(definition.Columns, schema, schemas, caller), Labels: labels, Page: &page, Summary: summary}, nil
}

// measures is true when the view works out what the tile draws.
func measures(definition meta.ViewDef, measure string) bool {
	if measure == "" || measure == "count" {
		return true
	}
	for _, aggregate := range definition.Aggregates {
		if aggregate.Key() == measure {
			return true
		}
	}
	return false
}
