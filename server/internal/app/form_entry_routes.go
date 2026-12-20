package app

import (
	"net/http"
	"strconv"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Entries are seen and moved between statuses by administrators and by
// the people whose profile a form names (forms.Form.EntriesOpenTo). Only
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
		if f.EntriesOpenTo(caller) {
			out = append(out, summarizeForm(f, counts[f.ID]))
		}
	}
	return out, nil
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
	f, _, err := a.findEntryForm(r)
	if err != nil {
		return nil, err
	}
	counts, err := forms.EntryCounts(r.Context(), a.DB)
	return summarizeForm(*f, counts[f.ID]), err
}

type entryBody struct {
	forms.Entry
	SubmittedAt api.Time  `json:"submittedAt"`
	UpdatedAt   *api.Time `json:"updatedAt,omitempty"`
}

// entryJSON is the entry as those who may see it read it, its encrypted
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
	f, caller, err := a.findEntryForm(r)
	if err != nil {
		return nil, nil, nil, err
	}
	e, err := forms.EntryByID(r.Context(), a.DB, f.ID, r.PathValue("entry"))
	if err == nil && e == nil {
		err = api.Fail(http.StatusNotFound, "Entry not found")
	}
	return f, e, caller, err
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
	return entryWithPayments{entryBody: a.entryJSON(*f, *e), Payments: payments}, err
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
