package app

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/files"
	"github.com/clutchlabsapp/mission-flow/server/internal/importer"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func (a *App) importRoutes(router *api.Router) {
	router.Handle("POST /api/admin/import/{object}/preview", a.previewImport)
	router.Handle("POST /api/admin/import/{object}/run", a.runImport)
}

// importFile is the admin, the object, and the uploaded file's rows.
func (a *App) importFile(r *http.Request) (*auth.Context, meta.ObjectSchema, [][]string, string, error) {
	caller, err := auth.RequireType(r, meta.AdminData)
	if err != nil {
		return nil, meta.ObjectSchema{}, nil, "", err
	}
	schema, err := a.schema(r.Context(), r.PathValue("object"))
	if err != nil {
		return nil, meta.ObjectSchema{}, nil, "", err
	}
	upload, err := readUpload(r, files.MaximumBytes)
	if err != nil {
		return nil, meta.ObjectSchema{}, nil, "", err
	}
	rows, err := importer.ReadFile(upload.Bytes)
	return caller, *schema, rows, upload.Filename, err
}

// previewImport takes "file" and "hasHeader" (default true), and shows the
// columns, a sample, and suggested fields.
func (a *App) previewImport(r *http.Request) (any, error) {
	_, schema, rows, _, err := a.importFile(r)
	if err != nil {
		return nil, err
	}
	hasHeader, err := formBool(r, "hasHeader", true)
	if err != nil {
		return nil, err
	}
	return importer.MakePreview(rows, hasHeader, schema), nil
}

// runImport takes "file", "mapping" (JSON) and "dryRun" (default false).
func (a *App) runImport(r *http.Request) (any, error) {
	caller, schema, rows, filename, err := a.importFile(r)
	if err != nil {
		return nil, err
	}
	var mapping importer.Mapping
	if err := json.Unmarshal([]byte(r.FormValue("mapping")), &mapping); err != nil {
		return nil, api.Fail(http.StatusBadRequest, "'mapping' must be JSON: {columns, hasHeader, matchField}")
	}
	dryRun, err := formBool(r, "dryRun", false)
	if err != nil {
		return nil, err
	}
	result, err := (&importer.Importer{Service: a.newRecordService(caller), Schema: schema}).Run(r.Context(), rows, mapping, dryRun)
	if err != nil {
		return nil, err
	}
	if !dryRun {
		a.Audit(r, store.AuditDataImported, AuditOptions{Target: schema.APIName, Detail: map[string]any{
			"filename": filename, "created": result.Created, "updated": result.Updated, "failed": result.Failed,
		}})
	}
	return result, nil
}

func formBool(r *http.Request, name string, fallback bool) (bool, error) {
	text := r.FormValue(name)
	if text == "" {
		return fallback, nil
	}
	value, err := strconv.ParseBool(text)
	if err != nil {
		return false, api.Fail(http.StatusBadRequest, "'"+name+"' must be true or false")
	}
	return value, nil
}
