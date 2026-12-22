package app

import (
	"net/http"
	"strconv"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Reading the administrative and security audit trail.
func (a *App) auditRoutes(router *api.Router) {
	router.Handle("GET /api/admin/audit", a.auditLog)
	router.Handle("GET /api/admin/audit/actions", a.auditActions)
}

func (a *App) auditLog(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminOversight); err != nil {
		return nil, err
	}
	values := r.URL.Query()
	page, _ := strconv.Atoi(values.Get("page"))
	size, _ := strconv.Atoi(values.Get("pageSize"))
	return store.ReadAudit(r.Context(), a.DB, store.AuditQuery{
		Action: values.Get("action"), ActorID: values.Get("actorId"), Search: values.Get("search"),
		Page: page, PageSize: size,
	})
}

func (a *App) auditActions(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminOversight); err != nil {
		return nil, err
	}
	return store.AuditActions(r.Context(), a.DB)
}
