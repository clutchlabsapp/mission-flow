package app

import (
	"net/http"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

// The Setup overview: what the system holds and what takes up its space.
func (a *App) overviewRoutes(router *api.Router) {
	router.Handle("GET /api/admin/overview", a.overview)
}

// setupFamilies are the audit actions that change how the app is set up,
// as against signing in or working with records.
var setupFamilies = []string{"object", "layout", "user", "profile", "form", "homePage", "sidebar", "help",
	"token", "emailAccount", "plugin"}

type typeSizeOut struct {
	store.TypeSize
	Label string `json:"label"`
	// Hidden is a type whose object was taken out of use, such as by a
	// removed plugin, whose records are kept.
	Hidden bool `json:"hidden,omitempty"`
}

type overviewOut struct {
	Version string           `json:"version"`
	Engine  string           `json:"engine"`
	Counts  store.Counts     `json:"counts"`
	Types   int              `json:"types"`
	Storage store.Storage    `json:"storage"`
	ByType  []typeSizeOut    `json:"byType"`
	Changes []store.AuditRow `json:"changes"`
	// Rollups is the roll-ups being worked out for every record, and the
	// records whose rules refused a new value.
	Rollups records.RollupState `json:"rollups"`
	// PasswordReset is whether people can reset a forgotten password.
	PasswordReset resetStatus `json:"passwordReset"`
}

func (a *App) overview(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminOperations); err != nil {
		return nil, err
	}
	ctx := r.Context()
	out := overviewOut{Version: version.Number, Engine: string(a.DB.Flavor), ByType: []typeSizeOut{}}
	var err error
	if out.Counts, err = store.CountAll(ctx, a.DB); err != nil {
		return nil, err
	}
	if out.Storage, err = store.MeasureStorage(ctx, a.DB); err != nil {
		return nil, err
	}
	schemas, err := store.Schemas(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	out.Types = len(schemas)
	labels := map[string]string{}
	for _, s := range schemas {
		labels[s.APIName] = s.LabelPlural
	}
	sizes, err := store.MeasureTypes(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	for _, t := range sizes {
		label, active := labels[t.Object]
		if !active {
			label = t.Object
		}
		out.ByType = append(out.ByType, typeSizeOut{TypeSize: t, Label: label, Hidden: !active})
		delete(labels, t.Object)
	}
	// Types with nothing in them yet still show, last.
	for _, s := range schemas {
		if _, empty := labels[s.APIName]; empty {
			out.ByType = append(out.ByType, typeSizeOut{TypeSize: store.TypeSize{Object: s.APIName}, Label: s.LabelPlural})
		}
	}
	changes, err := store.ReadAudit(ctx, a.DB, store.AuditQuery{Families: setupFamilies, PageSize: 5})
	if err != nil {
		return nil, err
	}
	out.Changes = changes.Entries
	if out.Rollups, err = records.ReadRollupState(ctx, a.DB); err != nil {
		return nil, err
	}
	if out.PasswordReset, err = a.resetStatus(r); err != nil {
		return nil, err
	}
	return out, nil
}
