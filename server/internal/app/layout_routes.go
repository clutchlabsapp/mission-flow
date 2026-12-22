package app

import (
	"context"
	"net/http"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Page layouts, for administrators.
func (a *App) layoutRoutes(router *api.Router) {
	router.Handle("GET /api/admin/layouts", a.adminLayouts)
	router.Handle("GET /api/admin/layouts/{object}", a.adminLayout)
	router.Handle("PUT /api/admin/layouts/{object}", a.together((*App).saveLayout))
}

func (a *App) adminLayouts(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminData); err != nil {
		return nil, err
	}
	return store.Layouts(r.Context(), a.DB)
}

// adminLayout is the object's saved layout, or the one it has until one is.
func (a *App) adminLayout(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminData); err != nil {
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
	return a.generatedLayout(r.Context(), *schema)
}

// generatedLayout is the layout an object has until one is saved: every
// field, and a related list for each lookup that points at it.
func (a *App) generatedLayout(ctx context.Context, schema meta.ObjectSchema) (meta.LayoutDef, error) {
	layout := meta.GeneratedLayout(schema)
	all, err := store.Schemas(ctx, a.DB)
	if err != nil {
		return layout, err
	}
	layout.RelatedLists = meta.RelatedListsTo(schema.APIName, all)
	return layout, nil
}

func (a *App) saveLayout(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminData); err != nil {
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
