package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Records of any object: list, read, create, change and delete, plus the
// related lists on a record's page and the typeahead behind lookup fields.
func (a *App) recordRoutes(router *api.Router) {
	router.Handle("GET /api/records/{object}", a.listRecords)
	router.Handle("POST /api/records/{object}", a.createRecord)
	router.Handle("GET /api/records/{object}/{id}", a.getRecord)
	router.Handle("PATCH /api/records/{object}/{id}", a.updateRecord)
	router.Handle("DELETE /api/records/{object}/{id}", a.deleteRecord)
	router.Handle("GET /api/records/{object}/{id}/related", a.relatedRecords)
	router.Handle("GET /api/lookup/{object}", a.lookup)
	router.Handle("GET /api/search", a.searchAll)
}

// recordService is the record service acting as the caller, for the
// object named in the path.
func (a *App) recordService(r *http.Request) (*records.Service, meta.ObjectSchema, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, meta.ObjectSchema{}, err
	}
	schema, err := a.schema(r.Context(), r.PathValue("object"))
	if err != nil {
		return nil, meta.ObjectSchema{}, err
	}
	return a.newRecordService(caller), *schema, nil
}

// newRecordService is the record service acting as the caller, with
// installed plugins' checks before each save.
func (a *App) newRecordService(caller *auth.Context) *records.Service {
	if a.Plugins != nil {
		service := a.Plugins.Service(caller)
		// The runner has the server's database; this app's may be a
		// transaction (see together).
		service.DB = a.DB
		return service
	}
	return &records.Service{
		DB: a.DB, Cipher: a.Cipher, Caller: caller, Log: a.Log,
		Lag:   time.Duration(a.Config.EventLagSeconds * float64(time.Second)),
		Files: a.Files,
	}
}

// SystemRecordService is the record service acting as the server itself,
// for background work such as recounting roll-ups, with plugins' checks.
func (a *App) SystemRecordService() *records.Service {
	return a.newRecordService(&auth.Context{Name: "MissionFlow", IsAdmin: true})
}

// recordInput is a create or update: the values, and optionally an owner.
type recordInput struct {
	Data    meta.Data `json:"data"`
	OwnerID *string   `json:"ownerId"`
}

func (a *App) listRecords(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	query, err := listQuery(r.URL.Query())
	if err != nil {
		return nil, err
	}
	return service.List(r.Context(), schema, query)
}

// listQuery reads page, pageSize, search, sortField, sortDirection and
// filterLogic, and filters as a JSON list.
func listQuery(values url.Values) (records.ListQuery, error) {
	query := records.ListQuery{
		Search: values.Get("search"), SortField: values.Get("sortField"), FilterLogic: values.Get("filterLogic"),
	}
	for name, target := range map[string]*int{"page": &query.Page, "pageSize": &query.PageSize} {
		if text := values.Get(name); text != "" {
			n, err := strconv.Atoi(text)
			if err != nil {
				return query, api.Fail(http.StatusBadRequest, "'"+name+"' must be a whole number")
			}
			*target = n
		}
	}
	switch direction := meta.SortDirection(values.Get("sortDirection")); direction {
	case "", meta.Asc, meta.Desc:
		query.SortDirection = direction
	default:
		return query, api.Fail(http.StatusBadRequest, "'sortDirection' must be asc or desc")
	}
	if text := values.Get("filters"); text != "" {
		if err := json.Unmarshal([]byte(text), &query.Filters); err != nil {
			return query, api.Fail(http.StatusBadRequest, "'filters' must be a JSON list of filters, each {field, op, value}")
		}
	}
	return query, nil
}

func (a *App) getRecord(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	return service.Get(r.Context(), schema, r.PathValue("id"))
}

func (a *App) createRecord(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	var input recordInput
	if err := api.DecodeRequired(r, &input, "data"); err != nil {
		return nil, err
	}
	return service.Create(r.Context(), schema, input.Data, input.OwnerID)
}

func (a *App) updateRecord(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	// updatedAt is when the record was last saved as the caller saw it, so a
	// save from a copy someone has changed since is refused, not merged.
	var input struct {
		recordInput
		UpdatedAt api.Stamp `json:"updatedAt"`
	}
	if err := api.DecodeRequired(r, &input, "data", "updatedAt"); err != nil {
		return nil, err
	}
	return service.UpdateSince(r.Context(), schema, r.PathValue("id"), input.UpdatedAt.Time, input.Data, input.OwnerID)
}

func (a *App) deleteRecord(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	return nil, service.Delete(r.Context(), schema, r.PathValue("id"))
}

type relatedResult struct {
	List    meta.RelatedList `json:"list"`
	Columns []meta.FieldDef  `json:"columns"`
	Page    records.Page     `json:"page"`
}

// relatedRecords is the first rows of each related list on the record's
// layout that the caller may read.
func (a *App) relatedRecords(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	id := r.PathValue("id")
	if _, err := service.Get(ctx, schema, id); err != nil {
		return nil, err
	}
	layout, err := store.DefaultLayout(ctx, a.DB, schema.APIName)
	if err != nil {
		return nil, err
	}
	if layout == nil {
		generated, err := a.generatedLayout(ctx, schema)
		if err != nil {
			return nil, err
		}
		layout = &generated
	}
	schemas, err := service.Schemas(ctx)
	if err != nil {
		return nil, err
	}
	results := []relatedResult{}
	for _, list := range layout.RelatedLists {
		// A list left behind by a deleted object or field is skipped, not
		// allowed to break the page.
		child, known := schemas[list.ChildObject]
		if _, linked := child.Field(list.ViaField); !known || !linked || !service.Caller.Object(list.ChildObject).Read {
			continue
		}
		page, err := service.List(ctx, child, records.ListQuery{
			PageSize: list.RowLimit,
			Filters:  []meta.ViewFilter{{Field: list.ViaField, Op: meta.OpEq, Value: id}},
		})
		if err != nil {
			return nil, err
		}
		columns := []meta.FieldDef{}
		for _, name := range list.Columns {
			if field, ok := child.Field(name); ok && service.Caller.FieldAccess(child.APIName, name) != meta.FieldHidden {
				columns = append(columns, field)
			}
		}
		results = append(results, relatedResult{List: list, Columns: columns, Page: page})
	}
	return results, nil
}

// lookup is the typeahead for lookup fields: ?q= searches by name, and
// ?id= labels one record, for showing a value already chosen.
func (a *App) lookup(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	label := func(record records.Record) records.Ref {
		return records.Ref{ID: record.ID, Label: meta.DisplayString(record.Data[schema.NameField])}
	}
	if id := r.URL.Query().Get("id"); id != "" {
		record, err := service.Get(ctx, schema, id)
		if err != nil {
			return nil, err
		}
		return []records.Ref{label(record)}, nil
	}
	page, err := service.List(ctx, schema, records.ListQuery{
		PageSize: 20, Search: r.URL.Query().Get("q"), SortField: schema.NameField, SortDirection: meta.Asc,
	})
	if err != nil {
		return nil, err
	}
	results := make([]records.Ref, len(page.Records))
	for i, record := range page.Records {
		results[i] = label(record)
	}
	return results, nil
}

// searchAll is app-wide search: ?q= across every object the caller may
// read, a few best matches per object.
func (a *App) searchAll(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	if a.SearchLimiter != nil && !a.SearchLimiter.Allow(caller.UserID) {
		return nil, api.Fail(http.StatusTooManyRequests, "Too many searches. Please wait a minute and try again.")
	}
	ctx, cancel := context.WithTimeout(r.Context(), SearchTimeout)
	defer cancel()
	results, err := a.newRecordService(caller).SearchAll(ctx, r.URL.Query().Get("q"))
	if errors.Is(err, context.DeadlineExceeded) {
		return nil, api.Fail(http.StatusServiceUnavailable, "The search took too long. Try more specific words.")
	}
	return results, err
}
