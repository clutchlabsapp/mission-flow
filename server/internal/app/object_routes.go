package app

import (
	"net/http"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Defining objects, for administrators.
func (a *App) objectRoutes(router *api.Router) {
	router.Handle("GET /api/admin/objects", a.adminObjects)
	router.Handle("POST /api/admin/objects", a.together((*App).createObject))
	router.Handle("GET /api/admin/objects/{object}", a.adminObject)
	router.Handle("PUT /api/admin/objects/{object}", a.together((*App).updateObject))
	router.Handle("DELETE /api/admin/objects/{object}", a.together((*App).deactivateObject))
	router.Handle("GET /api/admin/objects/{object}/plugin", a.objectPlugin)
	router.Handle("DELETE /api/admin/objects/{object}/fields/{field}", a.together((*App).deleteField))
	router.Handle("POST /api/admin/objects/{object}/fields/{field}/rename", a.together((*App).renameField))
	router.Handle("POST /api/admin/objects/validate-formula", a.validateFormula)
	router.Handle("POST /api/admin/objects/{object}/reindex", a.reindexObject)
	router.Handle("POST /api/admin/objects/{object}/fields/{field}/recount", a.together((*App).recountRollup))
	router.Handle("GET /api/admin/encryption", a.encryptionStatus)
}

func (a *App) objectAdmin(r *http.Request) (objects.Admin, error) {
	return a.objectAdminFor(r, meta.AdminData)
}

// objectReader is for the pages that need to know the objects without
// changing them: profiles set access to them, and forms look them up.
func (a *App) objectReader(r *http.Request) (objects.Admin, error) {
	return a.objectAdminFor(r, meta.AdminData, meta.AdminProfiles, meta.AdminForms)
}

func (a *App) objectAdminFor(r *http.Request, types ...meta.AdminType) (objects.Admin, error) {
	if _, err := auth.RequireType(r, types...); err != nil {
		return objects.Admin{}, err
	}
	return objects.Admin{DB: a.DB, Cipher: a.Cipher, Log: a.Log, Files: a.Files}, nil
}

func (a *App) adminObjects(r *http.Request) (any, error) {
	admin, err := a.objectReader(r)
	if err != nil {
		return nil, err
	}
	return admin.List(r.Context())
}

func (a *App) adminObject(r *http.Request) (any, error) {
	admin, err := a.objectReader(r)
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
	if err := refusePluginName(schema); err != nil {
		return nil, err
	}
	if err := admin.Create(r.Context(), schema); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditObjectCreated, AuditOptions{Target: "object", TargetID: schema.APIName,
		Detail: map[string]any{"label": schema.Label}})
	// As saved, with what the server filled in, such as roll-ups' types.
	found, err := admin.Find(r.Context(), schema.APIName)
	return found.Schema, err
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
	current, err := admin.Find(r.Context(), schema.APIName)
	if err != nil {
		return nil, err
	}
	owner, err := a.pluginInstaller().Owner(r.Context(), schema.APIName)
	if err != nil {
		return nil, err
	}
	if err := owner.CheckChange(current.Schema, schema); err != nil {
		return nil, err
	}
	if err := confirmDeletes(r, objects.Deletes(current.Schema, schema)); err != nil {
		return nil, err
	}
	detail, err := admin.Update(r.Context(), schema)
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditObjectUpdated, AuditOptions{Target: "object", TargetID: schema.APIName, Detail: detail})
	found, err := admin.Find(r.Context(), schema.APIName)
	return found.Schema, err
}

// confirmDeletes refuses to save a definition that leaves fields out unless
// ?deleteFields= names each one. Saving deletes their values for good, and
// a page opened before someone added a field leaves it out without knowing.
func confirmDeletes(r *http.Request, names []string) error {
	named := strings.Split(r.URL.Query().Get("deleteFields"), ",")
	for _, name := range names {
		if !slices.Contains(named, name) {
			return api.Fail(http.StatusConflict, "Saving this would delete the field '"+name+"' and its values in every record. "+
				"If that is what you want, name it in deleteFields; if not, reload and make your changes again")
		}
	}
	return nil
}

// fieldChange is what deleting and renaming a field share: the caller may,
// and the field is not a plugin's.
func (a *App) fieldChange(r *http.Request) (admin objects.Admin, object, field string, err error) {
	if admin, err = a.objectAdmin(r); err != nil {
		return
	}
	object, field = r.PathValue("object"), r.PathValue("field")
	owner, err := a.pluginInstaller().Owner(r.Context(), object)
	if err == nil {
		err = owner.CheckField(field)
	}
	return
}

// deleteField takes one field and its values away for good.
func (a *App) deleteField(r *http.Request) (any, error) {
	admin, object, field, err := a.fieldChange(r)
	if err != nil {
		return nil, err
	}
	detail, err := admin.DeleteField(r.Context(), object, field)
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditObjectUpdated, AuditOptions{Target: "object", TargetID: object, Detail: detail})
	found, err := admin.Find(r.Context(), object)
	return found.Schema, err
}

// renameField gives a field a new API name, moving its values.
func (a *App) renameField(r *http.Request) (any, error) {
	admin, object, field, err := a.fieldChange(r)
	if err != nil {
		return nil, err
	}
	var input struct {
		APIName string `json:"apiName"`
	}
	if err := api.DecodeRequired(r, &input, "apiName"); err != nil {
		return nil, err
	}
	if err := admin.RenameField(r.Context(), object, field, input.APIName); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditObjectUpdated, AuditOptions{Target: "object", TargetID: object,
		Detail: map[string]any{"renamedField": field, "to": input.APIName}})
	found, err := admin.Find(r.Context(), object)
	return found.Schema, err
}

func (a *App) deactivateObject(r *http.Request) (any, error) {
	admin, err := a.objectAdmin(r)
	if err != nil {
		return nil, err
	}
	owner, err := a.pluginInstaller().Owner(r.Context(), r.PathValue("object"))
	if err != nil {
		return nil, err
	}
	if err := owner.CheckDeactivate(); err != nil {
		return nil, err
	}
	if err := admin.Deactivate(r.Context(), r.PathValue("object")); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditObjectDeleted, AuditOptions{Target: "object", TargetID: r.PathValue("object")})
	return nil, nil
}

// recountRollup works a roll-up out again for every record, in the
// background, as when it was first set up.
func (a *App) recountRollup(r *http.Request) (any, error) {
	admin, err := a.objectAdmin(r)
	if err != nil {
		return nil, err
	}
	found, err := admin.Find(r.Context(), r.PathValue("object"))
	if err != nil {
		return nil, err
	}
	field, ok := found.Schema.Field(r.PathValue("field"))
	if !ok || field.Type != meta.TypeRollup {
		return nil, api.Fail(http.StatusNotFound, "No roll-up named '"+r.PathValue("field")+"'")
	}
	if err := records.QueueRecount(r.Context(), a.DB, found.Schema.APIName, []string{field.APIName}); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditObjectUpdated, AuditOptions{Target: "object", TargetID: found.Schema.APIName,
		Detail: map[string]any{"recalculated": field.APIName}})
	return records.ReadRollupState(r.Context(), a.DB)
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
	caller, err := auth.RequireType(r, meta.AdminData)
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
	sample, err := formula.Check(check.Expression, *schema, graph, check.FieldAPIName,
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
	if _, err := auth.RequireType(r, meta.AdminData, meta.AdminForms); err != nil {
		return nil, err
	}
	return map[string]any{"configured": a.Cipher.IsConfigured(), "minimumKeyLength": cipher.MinimumKeyLength}, nil
}
