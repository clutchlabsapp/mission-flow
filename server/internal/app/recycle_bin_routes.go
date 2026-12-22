package app

import (
	"net/http"
	"strconv"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// The recycle bin, for administrators only: a deleted record is visible to
// nobody else, and this screen shows every object at once.
func (a *App) recycleBinRoutes(router *api.Router) {
	router.Handle("GET /api/admin/recycle-bin", a.recycleBin)
	router.Handle("POST /api/admin/recycle-bin/{id}/restore", a.restoreDeleted)
	router.Handle("DELETE /api/admin/recycle-bin/{id}", a.purgeDeleted)
}

func (a *App) recycleBin(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminData)
	if err != nil {
		return nil, err
	}
	query := r.URL.Query()
	number := func(name string, fallback int) int {
		if n, err := strconv.Atoi(query.Get(name)); err == nil {
			return n
		}
		return fallback
	}
	return a.newRecordService(caller).RecycleBin(r.Context(), query.Get("object"), number("page", 1), number("pageSize", 50))
}

// binResult is how many records an action touched.
type binResult struct {
	Records int `json:"records"`
}

func (a *App) restoreDeleted(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminData)
	if err != nil {
		return nil, err
	}
	count, err := a.newRecordService(caller).Restore(r.Context(), r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditRecordRestored, AuditOptions{Target: "record", TargetID: r.PathValue("id"),
		Detail: map[string]any{"records": count}})
	return binResult{Records: count}, nil
}

// purgeDeleted is audited with care: it is the one delete nothing undoes.
func (a *App) purgeDeleted(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminData)
	if err != nil {
		return nil, err
	}
	count, err := a.newRecordService(caller).Purge(r.Context(), r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditRecordPurged, AuditOptions{Target: "record", TargetID: r.PathValue("id"),
		Detail: map[string]any{"records": count}})
	return binResult{Records: count}, nil
}
