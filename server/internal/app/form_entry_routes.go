package app

import (
	"net/http"
	"strconv"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Entries are seen and moved between statuses by administrators only.
func (a *App) formEntryRoutes(router *api.Router) {
	router.Handle("GET /api/admin/forms/{id}/entries", a.formEntries)
	router.Handle("GET /api/admin/forms/{id}/entries/{entry}", a.formEntry)
	router.Handle("PATCH /api/admin/forms/{id}/entries/{entry}", a.updateFormEntry)
	router.Handle("DELETE /api/admin/forms/{id}/entries/{entry}", a.deleteFormEntry)
}

type entryBody struct {
	forms.Entry
	SubmittedAt api.Time  `json:"submittedAt"`
	UpdatedAt   *api.Time `json:"updatedAt,omitempty"`
}

// entryJSON is the entry as an administrator reads it, its encrypted
// answers opened.
func (a *App) entryJSON(f forms.Form, e forms.Entry) entryBody {
	e.Data = forms.OpenAnswers(a.Cipher, f, e.Data)
	return entryBody{Entry: e, SubmittedAt: api.Time{Time: e.SubmittedAt}, UpdatedAt: api.TimeOf(e.UpdatedAt)}
}

type entryPage struct {
	Entries []entryBody `json:"entries"`
	// Labels names the records lookup answers point at, by id.
	Labels   map[string]string `json:"labels"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
}

// formEntries takes status, page and pageSize (default 50), newest first.
func (a *App) formEntries(r *http.Request) (any, error) {
	f, caller, err := a.findForm(r)
	if err != nil {
		return nil, err
	}
	values := r.URL.Query()
	page, _ := strconv.Atoi(values.Get("page"))
	size, _ := strconv.Atoi(values.Get("pageSize"))
	if size == 0 {
		size = 50
	}
	q := forms.EntryQuery{Status: values.Get("status"), Page: max(page, 1), PageSize: min(max(size, 1), 500)}
	found, total, err := forms.Entries(r.Context(), a.DB, f.ID, q)
	if err != nil {
		return nil, err
	}
	out := entryPage{Entries: make([]entryBody, len(found)), Total: total, Page: q.Page, PageSize: q.PageSize}
	for i, e := range found {
		out.Entries[i] = a.entryJSON(*f, e)
	}
	out.Labels, err = a.lookupLabels(r.Context(), caller, *f, found)
	return out, err
}

func (a *App) findEntry(r *http.Request) (*forms.Form, *forms.Entry, *auth.Context, error) {
	f, caller, err := a.findForm(r)
	if err != nil {
		return nil, nil, nil, err
	}
	e, err := forms.EntryByID(r.Context(), a.DB, f.ID, r.PathValue("entry"))
	if err == nil && e == nil {
		err = api.Fail(http.StatusNotFound, "Entry not found")
	}
	return f, e, caller, err
}

func (a *App) formEntry(r *http.Request) (any, error) {
	f, e, _, err := a.findEntry(r)
	if err != nil {
		return nil, err
	}
	return a.entryJSON(*f, *e), nil
}

// updateFormEntry moves an entry to another of the form's statuses.
func (a *App) updateFormEntry(r *http.Request) (any, error) {
	f, e, caller, err := a.findEntry(r)
	if err != nil {
		return nil, err
	}
	var input struct {
		Status string `json:"status"`
	}
	if err := api.DecodeRequired(r, &input, "status"); err != nil {
		return nil, err
	}
	if !f.Definition.HasStatus(input.Status) {
		return nil, api.Fail(http.StatusBadRequest, "'"+input.Status+"' is not one of this form's statuses")
	}
	if err := forms.SetStatus(r.Context(), a.DB, *f, e, input.Status, caller.Actor()); err != nil {
		return nil, err
	}
	return a.entryJSON(*f, *e), nil
}

// deleteFormEntry erases an entry; nothing can bring it back.
func (a *App) deleteFormEntry(r *http.Request) (any, error) {
	f, e, caller, err := a.findEntry(r)
	if err != nil {
		return nil, err
	}
	if err := forms.DeleteEntry(r.Context(), a.DB, *f, *e, caller.Actor()); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditFormEntryDeleted, AuditOptions{Target: "formEntry", TargetID: e.ID,
		Detail: map[string]any{"form": f.Slug, "status": e.Status}})
	return nil, nil
}
