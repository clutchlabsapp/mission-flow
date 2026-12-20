package app

import (
	"context"
	"net/http"
	"strconv"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Entries are seen and moved between statuses by administrators and by
// the groups a form's access rules share them with, all or some, read only
// or able to change their status (forms.Form.EntryAccess). Only
// administrators delete them.
func (a *App) formEntryRoutes(router *api.Router) {
	router.Handle("GET /api/entry-forms", a.entryForms)
	router.Handle("GET /api/entry-forms/{id}", a.entryForm)
	router.Handle("GET /api/entry-forms/{id}/entries", a.formEntries)
	router.Handle("GET /api/entry-forms/{id}/entries/{entry}", a.formEntry)
	router.Handle("PATCH /api/entry-forms/{id}/entries/{entry}", a.updateFormEntry)
	router.Handle("DELETE /api/entry-forms/{id}/entries/{entry}", a.deleteFormEntry)
	router.HandleWriter("GET /api/entry-forms/{id}/entries/{entry}/pdf", a.formEntryPDF)
	router.HandleWriter("POST /api/entry-forms/{id}/entries/pdf", a.formEntriesPDF)
	router.Handle("POST /api/entry-forms/{id}/entries/{entry}/pdf/save", a.saveEntryPDF)
}

// entryForms are the forms whose entries the caller may see, by name.
func (a *App) entryForms(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	all, err := forms.List(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	counts, err := forms.EntryCounts(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	out := []formSummary{}
	for _, f := range all {
		if !f.EntriesOpenTo(caller) {
			continue
		}
		count, err := a.visibleCount(r.Context(), caller, f, counts[f.ID])
		if err != nil {
			return nil, err
		}
		out = append(out, summarizeForm(f, count))
	}
	return out, nil
}

// visibleCount is how many of the form's all entries the caller sees.
func (a *App) visibleCount(ctx context.Context, caller *auth.Context, f forms.Form, all int) (int, error) {
	if f.SeesAll(caller) {
		return all, nil
	}
	entries, err := a.visibleEntries(ctx, caller, f)
	return len(entries), err
}

// visibleEntries is every entry of the form the caller may see, newest
// first, their encrypted answers opened.
func (a *App) visibleEntries(ctx context.Context, caller *auth.Context, f forms.Form) ([]forms.Entry, error) {
	entries, err := forms.AllEntries(ctx, a.DB, f.ID)
	if err != nil {
		return nil, err
	}
	for i := range entries {
		entries[i].Data = forms.OpenAnswers(a.Cipher, f, entries[i].Data)
	}
	return f.Visible(caller, entries), nil
}

// findEntryForm is the form at {id}, when the caller may see its entries.
func (a *App) findEntryForm(r *http.Request) (*forms.Form, *auth.Context, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, nil, err
	}
	f, err := forms.ByID(r.Context(), a.DB, r.PathValue("id"))
	if err != nil {
		return nil, nil, err
	}
	if f == nil {
		return nil, nil, api.Fail(http.StatusNotFound, "Form not found")
	}
	if !f.EntriesOpenTo(caller) {
		return nil, nil, api.Fail(http.StatusForbidden, "You can't see this form's entries")
	}
	return f, caller, nil
}

// entryForm is a form as its entries page needs it.
func (a *App) entryForm(r *http.Request) (any, error) {
	f, caller, err := a.findEntryForm(r)
	if err != nil {
		return nil, err
	}
	counts, err := forms.EntryCounts(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	count, err := a.visibleCount(r.Context(), caller, *f, counts[f.ID])
	return summarizeForm(*f, count), err
}

type entryBody struct {
	forms.Entry
	SubmittedAt api.Time  `json:"submittedAt"`
	UpdatedAt   *api.Time `json:"updatedAt,omitempty"`
	// Access is what the caller may do with it: read, or edit its status.
	Access meta.AccessLevel `json:"access"`
}

// entryJSON is the entry as the caller reads it, its encrypted answers
// opened, or nil when they may not see it.
func (a *App) entryJSON(caller *auth.Context, f forms.Form, e forms.Entry) *entryBody {
	e.Data = forms.OpenAnswers(a.Cipher, f, e.Data)
	access := f.EntryAccess(caller, e)
	if access == "" {
		return nil
	}
	return &entryBody{Entry: e, SubmittedAt: api.Time{Time: e.SubmittedAt}, UpdatedAt: api.TimeOf(e.UpdatedAt), Access: access}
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
	f, caller, err := a.findEntryForm(r)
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
	var found []forms.Entry
	var total int
	if f.SeesAll(caller) {
		found, total, err = forms.Entries(r.Context(), a.DB, f.ID, q)
	} else {
		found, total, err = a.someEntries(r.Context(), caller, *f, q)
	}
	if err != nil {
		return nil, err
	}
	out := entryPage{Entries: make([]entryBody, 0, len(found)), Total: total, Page: q.Page, PageSize: q.PageSize}
	for _, e := range found {
		if body := a.entryJSON(caller, *f, e); body != nil {
			out.Entries = append(out.Entries, *body)
		}
	}
	out.Labels, err = a.lookupLabels(r.Context(), caller, *f, found)
	return out, err
}

// someEntries is one page of the entries a caller who sees only some may
// see, newest first: the access rules' filters are checked on the opened
// answers, so every entry is read.
func (a *App) someEntries(ctx context.Context, caller *auth.Context, f forms.Form, q forms.EntryQuery) ([]forms.Entry, int, error) {
	visible, err := a.visibleEntries(ctx, caller, f)
	if err != nil {
		return nil, 0, err
	}
	kept := visible[:0]
	for _, e := range visible {
		if q.Status == "" || e.Status == q.Status {
			kept = append(kept, e)
		}
	}
	start := min((q.Page-1)*q.PageSize, len(kept))
	return kept[start:min(start+q.PageSize, len(kept))], len(kept), nil
}

// findEntry is the entry at {entry}, when the caller may see it. One they
// may not see reads as not found.
func (a *App) findEntry(r *http.Request) (*forms.Form, *forms.Entry, *auth.Context, error) {
	f, caller, err := a.findEntryForm(r)
	if err != nil {
		return nil, nil, nil, err
	}
	e, err := forms.EntryByID(r.Context(), a.DB, f.ID, r.PathValue("entry"))
	if err != nil {
		return nil, nil, nil, err
	}
	if e == nil || a.entryJSON(caller, *f, *e) == nil {
		return nil, nil, nil, api.Fail(http.StatusNotFound, "Entry not found")
	}
	return f, e, caller, nil
}

// findEditableEntry is the entry at {entry}, when the caller may change it.
func (a *App) findEditableEntry(r *http.Request) (*forms.Form, *forms.Entry, *auth.Context, error) {
	f, e, caller, err := a.findEntry(r)
	if err != nil {
		return nil, nil, nil, err
	}
	if a.entryJSON(caller, *f, *e).Access != meta.AccessEdit {
		return nil, nil, nil, api.Fail(http.StatusForbidden, "You can only read this entry")
	}
	return f, e, caller, nil
}

// entryWithPayments is one entry with its payments, if its form takes any.
type entryWithPayments struct {
	entryBody
	Payments []entryPayment `json:"payments,omitempty"`
}

func (a *App) formEntry(r *http.Request) (any, error) {
	f, e, caller, err := a.findEntry(r)
	if err != nil {
		return nil, err
	}
	payments, err := a.entryPayments(r.Context(), caller, e.ID)
	return entryWithPayments{entryBody: *a.entryJSON(caller, *f, *e), Payments: payments}, err
}

// updateFormEntry moves an entry to another of the form's statuses.
func (a *App) updateFormEntry(r *http.Request) (any, error) {
	f, e, caller, err := a.findEditableEntry(r)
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
	if body := a.entryJSON(caller, *f, *e); body != nil {
		return body, nil
	}
	// The new status took it out of the caller's reach.
	return nil, nil
}

// deleteFormEntry erases an entry; nothing can bring it back. Only an
// administrator may.
func (a *App) deleteFormEntry(r *http.Request) (any, error) {
	f, e, caller, err := a.findEntry(r)
	if err != nil {
		return nil, err
	}
	if !caller.IsAdmin {
		return nil, api.Fail(http.StatusForbidden, "Only administrators can delete entries")
	}
	if err := forms.DeleteEntry(r.Context(), a.DB, *f, *e, caller.Actor()); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditFormEntryDeleted, AuditOptions{Target: "formEntry", TargetID: e.ID,
		Detail: map[string]any{"form": f.Slug, "status": e.Status}})
	return nil, nil
}
