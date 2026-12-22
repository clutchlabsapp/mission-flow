package app

import (
	"context"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Forms are built by administrators and filled in by anyone with the link.
// Entries are kept apart from records. The Admin profile sees them, and so do
// the groups each form's access rules share them with; see
// form_entry_routes.go.
func (a *App) formRoutes(router *api.Router) {
	router.Handle("GET /api/admin/forms", a.adminForms)
	router.Handle("POST /api/admin/forms", a.together((*App).createForm))
	router.Handle("GET /api/admin/forms/{id}", a.adminForm)
	router.Handle("PUT /api/admin/forms/{id}", a.together((*App).updateForm))
	router.Handle("DELETE /api/admin/forms/{id}", a.deleteForm)
	router.Handle("GET /api/forms/{slug}", a.publicForm)
	router.Handle("POST /api/forms/{slug}/submit", a.submitForm)
	router.Handle("POST /api/forms/{slug}/lookup/{question}", a.lookupChoices)
	router.Handle("POST /api/admin/forms/lookup", a.previewChoices)
}

type formSummary struct {
	forms.Form
	Entries   int       `json:"entries"`
	CreatedAt *api.Time `json:"createdAt,omitempty"`
	UpdatedAt *api.Time `json:"updatedAt,omitempty"`
}

func summarizeForm(f forms.Form, entries int) formSummary {
	return formSummary{Form: f, Entries: entries, CreatedAt: api.TimeOf(f.CreatedAt), UpdatedAt: api.TimeOf(f.UpdatedAt)}
}

func (a *App) adminForms(r *http.Request) (any, error) {
	// Home pages can hold a form, so whoever builds those picks from them.
	if _, err := auth.RequireType(r, meta.AdminForms, meta.AdminLook); err != nil {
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
	out := make([]formSummary, 0, len(all))
	for _, f := range all {
		out = append(out, summarizeForm(f, counts[f.ID]))
	}
	return out, nil
}

func (a *App) findForm(r *http.Request) (*forms.Form, *auth.Context, error) {
	caller, err := auth.RequireType(r, meta.AdminForms)
	if err != nil {
		return nil, nil, err
	}
	f, err := forms.ByID(r.Context(), a.DB, r.PathValue("id"))
	if err == nil && f == nil {
		err = api.Fail(http.StatusNotFound, "Form not found")
	}
	return f, caller, err
}

func (a *App) adminForm(r *http.Request) (any, error) {
	f, _, err := a.findForm(r)
	if err != nil {
		return nil, err
	}
	counts, err := forms.EntryCounts(r.Context(), a.DB)
	return summarizeForm(*f, counts[f.ID]), err
}

type formInput struct {
	Name       string           `json:"name"`
	Slug       string           `json:"slug"`
	Definition forms.Definition `json:"definition"`
	IsActive   *bool            `json:"isActive"`
	// AccessRules, when sent, replaces the rules that share entries.
	AccessRules *[]meta.AccessRule `json:"accessRules"`
}

// applyForm checks the input and copies it onto the form.
func (a *App) applyForm(ctx context.Context, f *forms.Form, input formInput) error {
	f.Name, f.Slug, f.Definition = strings.TrimSpace(input.Name), input.Slug, input.Definition
	if input.IsActive != nil {
		f.IsActive = *input.IsActive
	}
	forms.Normalize(&f.Definition)
	if err := forms.Validate(*f); err != nil {
		return err
	}
	if input.AccessRules != nil {
		rules, err := a.knownGroups(ctx, *input.AccessRules)
		if err != nil {
			return err
		}
		f.AccessRules = rules
	}
	if err := f.Definition.CheckAccessRules(f.AccessRules); err != nil {
		return err
	}
	schemas, err := a.newRecordService(&auth.Context{IsAdmin: true}).Schemas(ctx)
	if err != nil {
		return err
	}
	if err := forms.CheckLookups(f.Definition, schemas); err != nil {
		return err
	}
	if err := objects.RequireKey(ctx, a.DB, a.Cipher, f.KeySchema()); err != nil {
		return err
	}
	if err := a.checkFormPayment(ctx, *f); err != nil {
		return err
	}
	if c := f.Definition.ConfirmationEmail; c != nil {
		account, err := a.emailStore().Account(ctx, c.AccountID)
		if err != nil {
			return err
		}
		if account == nil {
			return api.Fail(http.StatusBadRequest, "The confirmation email's account no longer exists")
		}
	}
	taken, err := forms.SlugTaken(ctx, a.DB, f.Slug, f.ID)
	if err == nil && taken {
		err = api.Fail(http.StatusConflict, "Another form already uses the link '"+f.Slug+"'")
	}
	return err
}

func (a *App) createForm(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminForms)
	if err != nil {
		return nil, err
	}
	var input formInput
	if err := api.DecodeRequired(r, &input, "name", "slug", "definition"); err != nil {
		return nil, err
	}
	f := forms.Form{IsActive: true, CreatedBy: &caller.UserID}
	if err := a.applyForm(r.Context(), &f, input); err != nil {
		return nil, err
	}
	if err := forms.Save(r.Context(), a.DB, &f); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditFormCreated, AuditOptions{Target: "form", TargetID: f.ID,
		Detail: map[string]any{"name": f.Name, "slug": f.Slug}})
	return summarizeForm(f, 0), nil
}

func (a *App) updateForm(r *http.Request) (any, error) {
	f, _, err := a.findForm(r)
	if err != nil {
		return nil, err
	}
	var input formInput
	if err := api.DecodeRequired(r, &input, "name", "slug", "definition"); err != nil {
		return nil, err
	}
	previous := f.Definition
	if err := a.applyForm(r.Context(), f, input); err != nil {
		return nil, err
	}
	counts, err := forms.EntryCounts(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	if err := forms.CheckChange(previous, f.Definition, counts[f.ID]); err != nil {
		return nil, err
	}
	// Entries already in follow a field switched to encrypted or back, in
	// the same transaction as the form.
	encrypt, decrypt := forms.Toggled(previous, f.Definition)
	reseal := func(tx *db.Tx) error {
		_, err := forms.Reseal(r.Context(), tx, a.DB, a.Cipher, f.ID, encrypt, decrypt)
		return err
	}
	if err := forms.Save(r.Context(), a.DB, f, reseal); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditFormUpdated, AuditOptions{Target: "form", TargetID: f.ID,
		Detail: map[string]any{"name": f.Name, "slug": f.Slug, "isActive": f.IsActive}})
	return summarizeForm(*f, counts[f.ID]), nil
}

// deleteForm removes the form and its entries.
func (a *App) deleteForm(r *http.Request) (any, error) {
	f, _, err := a.findForm(r)
	if err != nil {
		return nil, err
	}
	counts, err := forms.EntryCounts(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	if err := forms.Delete(r.Context(), a.DB, f.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditFormDeleted, AuditOptions{Target: "form", TargetID: f.ID,
		Detail: map[string]any{"name": f.Name, "slug": f.Slug, "entries": counts[f.ID]}})
	return nil, nil
}

// openForm is a form taking entries. Where forms are for people signed in
// only, as in the desktop app, nobody else can see or fill one in.
func (a *App) openForm(r *http.Request) (*forms.Form, error) {
	if a.Config.FormsNeedSignIn && auth.From(r) == nil {
		return nil, api.Fail(http.StatusUnauthorized, "Sign in to fill in this form")
	}
	f, err := forms.BySlug(r.Context(), a.DB, r.PathValue("slug"))
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, api.Fail(http.StatusNotFound, "Form not found")
	}
	if !f.IsActive {
		return nil, api.Fail(http.StatusGone, "This form is not taking entries")
	}
	return f, nil
}

type publicFormBody struct {
	Title       string          `json:"title"`
	Description *string         `json:"description,omitempty"`
	SubmitLabel string          `json:"submitLabel"`
	Sections    []forms.Section `json:"sections"`
	// Payment tells the person what they'll pay, without the plugin.
	Payment *publicPayment `json:"payment,omitempty"`
}

type publicPayment struct {
	Currency       string `json:"currency"`
	Amount         string `json:"amount,omitempty"`
	AmountQuestion string `json:"amountQuestion,omitempty"`
	Minimum        string `json:"minimum,omitempty"`
	Maximum        string `json:"maximum,omitempty"`
	Description    string `json:"description"`
}

// publicForm is what the page needs to draw the form, and nothing about
// its entries or statuses.
func (a *App) publicForm(r *http.Request) (any, error) {
	f, err := a.openForm(r)
	if err != nil {
		return nil, err
	}
	d := f.Definition
	body := publicFormBody{Title: d.Title, Description: d.Description, SubmitLabel: d.SubmitText(), Sections: d.Sections}
	if p := d.Payment; p != nil {
		body.Payment = &publicPayment{Currency: p.Currency, Amount: p.Amount, AmountQuestion: p.AmountQuestion,
			Minimum: p.Minimum, Maximum: p.Maximum, Description: p.Description}
	}
	return body, nil
}

type submission struct {
	Values map[string]any `json:"values"`
	// Prefill is what the form's link filled it in with.
	Prefill forms.Prefill `json:"prefill"`
	// Check is a bot check's answer, for a Guard.
	Check string `json:"check"`
}

// submitForm saves an entry with the form's first status.
func (a *App) submitForm(r *http.Request) (any, error) {
	if a.FormLimiter != nil && !a.FormLimiter.Allow(a.ClientIP(r)) {
		return nil, api.Fail(http.StatusTooManyRequests, "Too many entries from your address. Please try again later.")
	}
	f, err := a.openForm(r)
	if err != nil {
		return nil, err
	}
	var input submission
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	if a.FormGuard != nil {
		if err := a.FormGuard.Allow(r, *f, input.Check); err != nil {
			return nil, err
		}
	}
	lookUp, lookUpFailed := a.formRecords(r.Context(), auth.From(r))
	data, err := forms.Answers(f.Definition, input.Values, input.Prefill, lookUp)
	// A record that couldn't be read counts as blank in a formula, which
	// could make a total wrong, so the entry is not taken.
	if failed := lookUpFailed(); failed != nil {
		return nil, failed
	}
	if err != nil {
		return nil, err
	}
	if err := a.checkLookups(r.Context(), auth.From(r), *f, data); err != nil {
		return nil, err
	}
	var amount string
	if p := f.Definition.Payment; p != nil {
		if a.Plugins == nil {
			return nil, forms.ErrPaymentPlugin
		}
		if amount, err = f.Definition.PaymentAmount(data); err != nil {
			return nil, err
		}
		if err := a.paymentsOpen(r.Context(), p.PluginID); err != nil {
			return nil, err
		}
	}
	// Read before sealing: the address may be an encrypted answer.
	confirmTo := f.Definition.ConfirmationTo(data)
	if data, err = forms.SealAnswers(a.Cipher, *f, data); err != nil {
		return nil, err
	}
	entry, err := forms.Submit(r.Context(), a.DB, *f, data)
	if err != nil {
		return nil, err
	}
	if amount != "" {
		// The confirmation waits until the payment completes.
		return a.startEntryPayment(r, *f, entry, amount)
	}
	if confirmTo != "" {
		a.confirmEntry(r.Context(), *f, entry, confirmTo)
	}
	return map[string]string{"message": f.Definition.ThankYou()}, nil
}

// confirmEntry queues the form's confirmation email. The entry is saved
// whatever happens here, so a failure is only logged; the send log shows
// what went.
func (a *App) confirmEntry(ctx context.Context, f forms.Form, entry forms.Entry, to string) {
	c := f.Definition.ConfirmationEmail
	account, err := a.emailStore().Account(ctx, c.AccountID)
	if err != nil || account == nil {
		a.Log.Warn("form confirmation not sent: its email account is missing", "form", f.Slug, "error", err)
		return
	}
	m := email.Message{AccountID: &account.ID, FromAddress: account.FromAddress, ToAddress: to,
		Subject: c.Subject, Body: c.Body, FormID: &f.ID, EntryID: &entry.ID}
	if c.AttachPDF {
		labels, err := a.formLabels(ctx, f, entry)
		var data []byte
		if err == nil {
			data, err = a.printEntries(ctx, f, []forms.Entry{entry}, labels)
		}
		if err != nil {
			a.Log.Error("form confirmation's PDF not made; sending it without", "form", f.Slug, "error", err)
		} else {
			m.Attachments = []email.Attachment{{Filename: entryFilename(f, entry), ContentType: "application/pdf", Data: data}}
		}
	}
	if err := email.CheckMessage(m.ToAddress, m.Subject, m.Body); err != nil {
		a.Log.Warn("form confirmation not sent", "form", f.Slug, "error", err)
		return
	}
	if err := a.queueEmail(ctx, &m); err != nil {
		a.Log.Error("form confirmation not queued", "form", f.Slug, "error", err)
	}
}

// knownGroups is the rules with their groups' ids tidied, refusing a
// group that doesn't exist.
func (a *App) knownGroups(ctx context.Context, rules []meta.AccessRule) ([]meta.AccessRule, error) {
	if len(rules) == 0 {
		return []meta.AccessRule{}, nil
	}
	groups, err := store.Groups(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, g := range groups {
		known[g.ID] = true
	}
	for i, rule := range rules {
		for j, id := range rule.Groups {
			id = strings.ToUpper(strings.TrimSpace(id))
			if !known[id] {
				return nil, api.Fail(http.StatusBadRequest, "Access rule '"+rule.Label+"' shares with a group that doesn't exist")
			}
			rules[i].Groups[j] = id
		}
	}
	return rules, nil
}
