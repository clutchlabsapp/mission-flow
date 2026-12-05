package app

import (
	"net/http"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/api"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/store"
)

// Defining objects, for administrators.
func (a *App) objectRoutes(router *api.Router) {
	router.Handle("GET /api/admin/objects", a.adminObjects)
	router.Handle("POST /api/admin/objects", a.createObject)
	router.Handle("GET /api/admin/objects/{object}", a.adminObject)
	router.Handle("PUT /api/admin/objects/{object}", a.updateObject)
	router.Handle("DELETE /api/admin/objects/{object}", a.deactivateObject)
	router.Handle("POST /api/admin/objects/validate-formula", a.validateFormula)
	router.Handle("POST /api/admin/objects/{object}/reindex", a.reindexObject)
	router.Handle("GET /api/admin/encryption", a.encryptionStatus)
}

func (a *App) objectAdmin(r *http.Request) (objects.Admin, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return objects.Admin{}, err
	}
	return objects.Admin{DB: a.DB, Cipher: a.Cipher, Log: a.Log}, nil
}

func (a *App) adminObjects(r *http.Request) (any, error) {
	admin, err := a.objectAdmin(r)
	if err != nil {
		return nil, err
	}
	return admin.List(r.Context())
}

func (a *App) adminObject(r *http.Request) (any, error) {
	admin, err := a.objectAdmin(r)
	if err != nil {
		return nil, err
	}
	found, err := admin.Find(r.Context(), r.PathValue("object"))
	return found.Schema, err
}

func (a *App) createObject(r *http.Request) (any, error) {
	admin, err := a.objectAdmin(r)
	if err != nil {
		return nil, err
	}
	var schema meta.ObjectSchema
	if err := api.Decode(r, &schema); err != nil {
		return nil, err
	}
	if err := admin.Create(r.Context(), schema); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditObjectCreated, AuditOptions{Target: "object", TargetID: schema.APIName,
		Detail: map[string]any{"label": schema.Label}})
	return schema, nil
}

func (a *App) updateObject(r *http.Request) (any, error) {
	admin, err := a.objectAdmin(r)
	if err != nil {
		return nil, err
	}
	var schema meta.ObjectSchema
	if err := api.Decode(r, &schema); err != nil {
		return nil, err
	}
	if schema.APIName != r.PathValue("object") {
		return nil, api.Fail(http.StatusBadRequest, "An object's API name cannot be changed")
	}
	detail, err := admin.Update(r.Context(), schema)
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditObjectUpdated, AuditOptions{Target: "object", TargetID: schema.APIName, Detail: detail})
	return schema, nil
}

func (a *App) deactivateObject(r *http.Request) (any, error) {
	admin, err := a.objectAdmin(r)
	if err != nil {
		return nil, err
	}
	if err := admin.Deactivate(r.Context(), r.PathValue("object")); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditObjectDeleted, AuditOptions{Target: "object", TargetID: r.PathValue("object")})
	return nil, nil
}

func (a *App) reindexObject(r *http.Request) (any, error) {
	admin, err := a.objectAdmin(r)
	if err != nil {
		return nil, err
	}
	return admin.Reindex(r.Context(), r.PathValue("object"))
}

// formulaCheck is an expression to try against a saved object's fields.
type formulaCheck struct {
	Expression    string `json:"expression"`
	ObjectAPIName string `json:"objectApiName"`
	// AllowRelationships is true for formula fields; rules may not read
	// through lookups.
	AllowRelationships bool `json:"allowRelationships"`
	// FieldAPIName is the formula field being checked, which may not read
	// itself.
	FieldAPIName string `json:"fieldApiName"`
}

type formulaResult struct {
	Valid  bool    `json:"valid"`
	Error  *string `json:"error,omitempty"`
	Sample any     `json:"sample,omitempty"`
}

// validateFormula lets the admin screen show a mistake before saving.
func (a *App) validateFormula(r *http.Request) (any, error) {
	caller, err := auth.RequireAdmin(r)
	if err != nil {
		return nil, err
	}
	var check formulaCheck
	if err := api.DecodeRequired(r, &check, "expression", "objectApiName"); err != nil {
		return nil, err
	}
	schema, err := a.schema(r.Context(), check.ObjectAPIName)
	if err != nil {
		return nil, err
	}
	all, err := store.Schemas(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	graph := map[string]meta.ObjectSchema{}
	for _, s := range all {
		graph[s.APIName] = s
	}
	user := formula.User{ID: caller.UserID, Name: caller.Name, Email: caller.Email, IsAdmin: caller.IsAdmin}
	sample, err := formula.Check(check.Expression, *schema, graph, check.AllowRelationships, check.FieldAPIName,
		formula.UserVariables(user))
	if err != nil {
		reason := err.Error()
		return formulaResult{Error: &reason}, nil
	}
	return formulaResult{Valid: true, Sample: sample}, nil
}

// encryptionStatus lets the field editor say a key is missing before an
// administrator ticks the box, not after they save.
func (a *App) encryptionStatus(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	return map[string]any{"configured": a.Cipher.IsConfigured(), "minimumKeyLength": cipher.MinimumKeyLength}, nil
}
