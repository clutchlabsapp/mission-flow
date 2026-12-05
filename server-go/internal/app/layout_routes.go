package app

import (
	"net/http"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/api"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/store"
)

// Page layouts, for administrators.
func (a *App) layoutRoutes(router *api.Router) {
	router.Handle("GET /api/admin/layouts", a.adminLayouts)
	router.Handle("GET /api/admin/layouts/{object}", a.adminLayout)
	router.Handle("PUT /api/admin/layouts/{object}", a.saveLayout)
}

func (a *App) adminLayouts(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	return store.Layouts(r.Context(), a.DB)
}

// adminLayout is the object's saved layout, or the one it has until one is.
func (a *App) adminLayout(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	schema, err := a.schema(r.Context(), r.PathValue("object"))
	if err != nil {
		return nil, err
	}
	layout, err := store.DefaultLayout(r.Context(), a.DB, schema.APIName)
	if err != nil || layout != nil {
		return layout, err
	}
	return meta.GeneratedLayout(*schema), nil
}

func (a *App) saveLayout(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	schema, err := a.schema(r.Context(), r.PathValue("object"))
	if err != nil {
		return nil, err
	}
	var layout meta.LayoutDef
	if err := api.Decode(r, &layout); err != nil {
		return nil, err
	}
	all, err := store.Schemas(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	schemas := map[string]meta.ObjectSchema{}
	for _, s := range all {
		schemas[s.APIName] = s
	}
	if err := objects.ValidateLayout(layout, *schema, schemas); err != nil {
		return nil, err
	}
	if err := store.SaveLayout(r.Context(), a.DB, schema.APIName, schema.Label+" Layout", layout); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditLayoutSaved, AuditOptions{Target: "object", TargetID: schema.APIName})
	return layout, nil
}
