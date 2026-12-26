package app

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/autohttps"
	"github.com/clutchlabsapp/mission-flow/server/internal/files"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

// The Setup overview: what the system holds and what takes up its space.
func (a *App) overviewRoutes(router *api.Router) {
	router.Handle("GET /api/admin/overview", a.overview)
	router.Handle("PUT /api/admin/file-limit", a.updateFileLimit)
	router.Handle("GET /api/admin/https", a.httpsStatus)
	router.Handle("PUT /api/admin/https", a.updateHTTPS)
}

// setupFamilies are the audit actions that change how the app is set up,
// as against signing in or working with records.
var setupFamilies = []string{"object", "layout", "user", "profile", "form", "homePage", "sidebar", "help",
	"token", "emailAccount", "plugin", "fileLimit", "https"}

// updateFileLimit changes the largest file a record takes.
func (a *App) updateFileLimit(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminOperations); err != nil {
		return nil, err
	}
	var input struct {
		MaximumMB int `json:"maximumMB"`
	}
	if err := api.DecodeRequired(r, &input, "maximumMB"); err != nil {
		return nil, err
	}
	before, err := store.FileLimit(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	if err := store.SaveFileLimit(r.Context(), a.DB, input.MaximumMB); errors.Is(err, store.ErrFileLimit) {
		return nil, api.Fail(http.StatusBadRequest, fmt.Sprintf("The largest file must be from %d to %d MB", files.LeastLimitMB, files.MostLimitMB))
	} else if err != nil {
		return nil, err
	}
	if before>>20 != input.MaximumMB {
		a.Audit(r, store.AuditFileLimitChanged, AuditOptions{Target: "settings", Detail: map[string]any{
			"from": before >> 20, "to": input.MaximumMB}})
	}
	return map[string]int{"maximumMB": input.MaximumMB}, nil
}

// requireHTTPS allows an administrator, in the app, on a server that can turn
// its own HTTPS on. A mistake can cut everyone off, so it takes more than
// looking after the server's jobs.
func (a *App) requireHTTPS(r *http.Request) error {
	caller, err := auth.Require(r)
	if err != nil {
		return err
	}
	if !caller.IsAdmin || caller.TokenID != nil {
		return api.Fail(http.StatusForbidden, "Only an administrator can change HTTPS, in the app")
	}
	if a.HTTPS == nil {
		return api.Fail(http.StatusNotFound, "This app can't turn on HTTPS by itself")
	}
	return nil
}

// httpsStatus is how getting a certificate goes, asked while it does.
func (a *App) httpsStatus(r *http.Request) (any, error) {
	if err := a.requireHTTPS(r); err != nil {
		return nil, err
	}
	return a.HTTPS.Status(), nil
}

// updateHTTPS turns the server's own HTTPS on for a domain, or with none off.
// Sending the same domain tries again after a failure.
func (a *App) updateHTTPS(r *http.Request) (any, error) {
	if err := a.requireHTTPS(r); err != nil {
		return nil, err
	}
	var input struct {
		Domain string `json:"domain"`
	}
	if err := api.DecodeRequired(r, &input, "domain"); err != nil {
		return nil, err
	}
	domain, err := autohttps.Domain(input.Domain)
	if err != nil {
		return nil, err
	}
	before, err := store.HTTPSDomain(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	// The ports first: a domain is saved only if the server can answer for it.
	if err := a.HTTPS.Use(domain); err != nil {
		return nil, err
	}
	if domain != before {
		if err := store.SaveHTTPSDomain(r.Context(), a.DB, domain); err != nil {
			a.HTTPS.Start(before)
			return nil, err
		}
		a.Audit(r, store.AuditHTTPSChanged, AuditOptions{Target: "settings", Detail: map[string]any{
			"from": before, "to": domain}})
	}
	return a.HTTPS.Status(), nil
}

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
	// FileLimitMB is the largest file a record takes.
	FileLimitMB int `json:"fileLimitMB"`
	// Rollups is the roll-ups being worked out for every record, and the
	// records whose rules refused a new value.
	Rollups records.RollupState `json:"rollups"`
	// PasswordReset is whether people can reset a forgotten password.
	PasswordReset resetStatus `json:"passwordReset"`
	// HTTPS is how the server's own HTTPS stands, for whoever may change it.
	HTTPS *autohttps.Status `json:"https,omitempty"`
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
	limit, err := store.FileLimit(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	out.FileLimitMB = limit >> 20
	if out.PasswordReset, err = a.resetStatus(r); err != nil {
		return nil, err
	}
	if a.requireHTTPS(r) == nil {
		status := a.HTTPS.Status()
		out.HTTPS = &status
	}
	return out, nil
}
