package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// A form with a payment saves the entry, then sends the person to the
// payment service. They come back to the form's page, which shows how the
// payment went. The confirmation email waits until it completes.
func (a *App) paymentRoutes(router *api.Router) {
	router.Handle("GET /api/admin/payment-plugins", a.paymentPlugins)
	router.Handle("GET /api/forms/{slug}/payments/{action}", a.formPayment)
	router.HandleWriter("GET /api/forms/{slug}/payments/{action}/return", a.returnFromPayment)
	router.Handle("POST /api/entry-forms/{id}/entries/{entry}/payments/{action}/refund", a.refundEntryPayment)
}

// paymentPlugins are the plugins a form can take payments through.
func (a *App) paymentPlugins(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminForms); err != nil {
		return nil, err
	}
	if a.Plugins == nil {
		return []pluginrun.PaymentPlugin{}, nil
	}
	return a.Plugins.PaymentPlugins(r.Context())
}

// checkFormPayment: a form's payment goes through an installed plugin
// that takes its currency.
func (a *App) checkFormPayment(ctx context.Context, f forms.Form) error {
	p := f.Definition.Payment
	if p == nil {
		return nil
	}
	if a.Plugins == nil {
		return forms.ErrPaymentPlugin
	}
	list, err := a.Plugins.PaymentPlugins(ctx)
	if err != nil {
		return err
	}
	for _, plugin := range list {
		if plugin.ID != p.PluginID {
			continue
		}
		if !slices.Contains(plugin.Currencies, p.Currency) {
			return api.Fail(http.StatusBadRequest, fmt.Sprintf("The %s plugin doesn't take %s", plugin.Name, p.Currency))
		}
		return nil
	}
	return api.Fail(http.StatusBadRequest, "The form's payment plugin isn't installed, or doesn't take payments")
}

// paymentsOpen is a form's payment plugin turned on with its keys saved,
// so a payment can start. Checked before an entry is saved, so nobody
// sends an entry that can't be paid for.
func (a *App) paymentsOpen(ctx context.Context, pluginID string) error {
	list, err := a.Plugins.PaymentPlugins(ctx)
	if err != nil {
		return err
	}
	for _, p := range list {
		if p.ID == pluginID && p.Enabled && p.Ready {
			return nil
		}
	}
	return api.Fail(http.StatusServiceUnavailable, "This form can't take payments right now, so your entry wasn't sent. Please try again later")
}

// formVersion is a fingerprint of the form as it was when someone paid.
func formVersion(f forms.Form) string {
	raw := must.Get(json.Marshal(f.Definition))
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:8])
}

// paymentLink is where the person goes to pay, as the page reads it.
type paymentLink struct {
	ID          string `json:"id"`
	RedirectURL string `json:"redirectUrl"`
}

// startEntryPayment starts paying for an entry just saved.
func (a *App) startEntryPayment(r *http.Request, f forms.Form, entry forms.Entry, amount string) (any, error) {
	p := f.Definition.Payment
	origin := a.siteOrigin(r)
	action, err := a.Plugins.StartPayment(r.Context(), pluginrun.PaymentStart{PluginID: p.PluginID, Amount: amount,
		Currency: p.Currency, Description: p.Description, FormID: f.ID, EntryID: entry.ID, FormVersion: formVersion(f),
		Expires: 24 * time.Hour,
		Return: func(id string) (string, string) {
			back := origin + "/api/forms/" + url.PathEscape(f.Slug) + "/payments/" + id + "/return"
			return back, back + "?cancelled=1"
		}})
	if err != nil {
		a.Log.Error("form payment didn't start", "form", f.Slug, "entry", entry.ID, "error", err)
		return nil, api.Fail(http.StatusBadGateway,
			"Your entry was saved, but the payment couldn't start. Please try again later or contact us.")
	}
	return map[string]any{"message": f.Definition.ThankYou(),
		"payment": paymentLink{ID: action.ID, RedirectURL: action.RedirectURL}}, nil
}

// formAction is the form at {slug} and its payment at {action}. The form
// may since have stopped taking entries.
func (a *App) formAction(r *http.Request) (*forms.Form, *actions.Action, error) {
	if a.Config.FormsNeedSignIn && auth.From(r) == nil {
		return nil, nil, api.Fail(http.StatusUnauthorized, "Sign in to see this payment")
	}
	notFound := api.Fail(http.StatusNotFound, "Payment not found")
	if a.Plugins == nil || !db.ValidID(r.PathValue("action")) {
		return nil, nil, notFound
	}
	f, err := forms.BySlug(r.Context(), a.DB, r.PathValue("slug"))
	if err != nil {
		return nil, nil, err
	}
	if f == nil {
		return nil, nil, notFound
	}
	action, err := a.Plugins.Actions().Get(r.Context(), r.PathValue("action"))
	if err != nil {
		return nil, nil, err
	}
	if action == nil || action.FormID != f.ID || action.Kind != pluginrun.PaymentKind {
		return nil, nil, notFound
	}
	return f, action, nil
}

// paymentStatus is what the person who paid sees about their payment.
type paymentStatus struct {
	Status      actions.Status `json:"status"`
	Amount      any            `json:"amount"`
	Currency    any            `json:"currency"`
	Description any            `json:"description"`
	// RedirectURL is where to finish paying, while it waits.
	RedirectURL string `json:"redirectUrl,omitempty"`
	Message     string `json:"message,omitempty"`
}

// formPayment is how a payment went, for the page the person comes back to.
func (a *App) formPayment(r *http.Request) (any, error) {
	f, action, err := a.formAction(r)
	if err != nil {
		return nil, err
	}
	out := paymentStatus{Status: action.Status, Amount: action.Expected["amount"], Currency: action.Expected["currency"],
		Description: action.Expected["description"]}
	switch action.Status {
	case actions.Pending:
		out.RedirectURL = action.RedirectURL
	case actions.Completed:
		out.Message = f.Definition.ThankYou()
	}
	return out, nil
}

// returnFromPayment is where the service sends the person back. Coming
// back proves nothing, so it asks the service, then shows the form's page.
func (a *App) returnFromPayment(w http.ResponseWriter, r *http.Request) (any, error) {
	f, action, err := a.formAction(r)
	if err != nil {
		return nil, err
	}
	if err := a.Plugins.CheckPayment(r.Context(), action, "return"); err != nil && !errors.Is(err, actions.ErrMoved) {
		a.Log.Warn("payment check on return failed", "form", f.Slug, "action", action.ID, "error", err)
	}
	query := url.Values{"payment": {action.ID}}
	if r.URL.Query().Get("cancelled") != "" {
		query.Set("cancelled", "1")
	}
	http.Redirect(w, r, "/f/"+url.PathEscape(f.Slug)+"?"+query.Encode(), http.StatusFound)
	return api.Written{}, nil
}

// entryPayment is a payment as staff see it on the entry.
type entryPayment struct {
	ID         string         `json:"id"`
	Status     actions.Status `json:"status"`
	Amount     any            `json:"amount"`
	Currency   any            `json:"currency"`
	ExternalID string         `json:"externalId,omitempty"`
	Error      string         `json:"error,omitempty"`
	Plugin     string         `json:"plugin"`
	Steps      []actions.Step `json:"steps"`
	CreatedAt  api.Time       `json:"createdAt"`
	CanRefund  bool           `json:"canRefund"`
}

// mayRefund: administrators, and people whose profile allows it, signed
// in themselves rather than through a token.
func mayRefund(caller *auth.Context) bool {
	return !caller.IsToken() && (caller.IsAdmin || caller.Permissions.RefundPayments)
}

// entryPayments are an entry's payments, newest first.
func (a *App) entryPayments(ctx context.Context, caller *auth.Context, entryID string) ([]entryPayment, error) {
	out := []entryPayment{}
	if a.Plugins == nil {
		return out, nil
	}
	list, err := a.Plugins.Actions().ForEntry(ctx, entryID)
	if err != nil {
		return nil, err
	}
	for _, act := range list {
		if act.Kind != pluginrun.PaymentKind {
			continue
		}
		out = append(out, entryPayment{ID: act.ID, Status: act.Status, Amount: act.Expected["amount"],
			Currency: act.Expected["currency"], ExternalID: act.ExternalID, Error: act.Error, Plugin: act.PluginID,
			Steps: act.Steps, CreatedAt: api.Time{Time: act.CreatedAt},
			CanRefund: act.Status == actions.Completed && mayRefund(caller)})
	}
	return out, nil
}

// refundEntryPayment gives a completed payment back, in full.
func (a *App) refundEntryPayment(r *http.Request) (any, error) {
	f, e, caller, err := a.findEntry(r)
	if err != nil {
		return nil, err
	}
	if !mayRefund(caller) {
		return nil, api.Fail(http.StatusForbidden, "Your profile doesn't allow refunds")
	}
	notFound := api.Fail(http.StatusNotFound, "Payment not found")
	if a.Plugins == nil || !db.ValidID(r.PathValue("action")) {
		return nil, notFound
	}
	action, err := a.Plugins.Actions().Get(r.Context(), r.PathValue("action"))
	if err != nil {
		return nil, err
	}
	if action == nil || action.EntryID != e.ID || action.FormID != f.ID {
		return nil, notFound
	}
	if err := a.Plugins.RefundPayment(r.Context(), action, caller.UserID); err != nil {
		if errors.Is(err, actions.ErrMoved) {
			return nil, api.Fail(http.StatusConflict, "The payment changed just now. Refresh and try again")
		}
		return nil, err
	}
	a.Audit(r, store.AuditPaymentRefunded, AuditOptions{Target: "formEntry", TargetID: e.ID,
		Detail: map[string]any{"form": f.Slug, "payment": action.ID, "externalId": action.ExternalID,
			"amount": action.Expected["amount"], "currency": action.Expected["currency"], "status": action.Status}})
	return a.entryPayments(r.Context(), caller, e.ID)
}

// onAction hears of each payment that changes status: a completed one
// sends the form's confirmation, and one that doesn't match what was asked
// tells every administrator.
func (a *App) onAction(ctx context.Context, act actions.Action) {
	if act.FormID == "" || act.EntryID == "" {
		return
	}
	f, err := forms.ByID(ctx, a.DB, act.FormID)
	if err != nil || f == nil {
		a.Log.Warn("payment's form not found", "action", act.ID, "error", err)
		return
	}
	switch act.Status {
	case actions.Completed:
		entry, err := forms.EntryByID(ctx, a.DB, f.ID, act.EntryID)
		if err != nil || entry == nil {
			a.Log.Warn("paid entry not found", "action", act.ID, "error", err)
			return
		}
		opened := forms.OpenAnswers(a.Cipher, *f, entry.Data)
		if to := f.Definition.ConfirmationTo(opened); to != "" {
			a.confirmEntry(ctx, *f, *entry, to)
		}
	case actions.Mismatch:
		from, err := a.systemSender(ctx)
		if err != nil {
			a.Log.Error("payment mismatch, and no email account to tell administrators", "action", act.ID, "error", act.Error)
			return
		}
		a.emailAdmins(ctx, from, "A payment on "+f.Name+" needs a look",
			fmt.Sprintf("A payment on the form %s didn't match what MissionFlow asked for, so it isn't marked paid.\n\n"+
				"What happened: %s\nPayment: %s %s, the service's id %s\nEntry: %s\n\n"+
				"Open the entry in MissionFlow to see its steps, and check the payment in the service's dashboard.\n",
				f.Name, act.Error, act.Expected["amount"], act.Expected["currency"], act.ExternalID, act.EntryID), "")
	}
}
