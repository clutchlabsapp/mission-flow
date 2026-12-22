package pluginrun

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
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// A payment goes through the plugin that takes it, but the plugin's word
// only counts for what MissionFlow can hold it to. MissionFlow decides the
// amount, keeps the account the connection pointed at, and asks the
// service itself when a payment finishes. A webhook only says when to ask.
//
// The plugin's code exports:
//
//	payments.start({ actionId, amount, currency, description, returnUrl, cancelUrl })
//	  → { externalId, redirectUrl }
//	payments.check({ actionId, externalId, amount, currency })
//	  → { status, externalId, amount, currency, accountId }
//	payments.refund({ actionId, externalId, amount, currency })
//	  → { status }
//	webhooks.<connection id>({ headers, body }) → { externalIds }

// PaymentKind is a payment action's kind.
const PaymentKind = "payment"

// Actions is the store of plugins' actions.
func (r *Runner) Actions() actions.Store {
	return actions.Store{DB: r.DB, OnChange: r.OnAction}
}

// PaymentStart is a payment MissionFlow asks a plugin to take.
type PaymentStart struct {
	PluginID    string
	Amount      string
	Currency    string
	Description string
	FormID      string
	EntryID     string
	FormVersion string
	// Return gives the addresses the payer comes back to, once the action
	// has its id.
	Return func(actionID string) (returnURL, cancelURL string)
	// Expires is how long the payer has.
	Expires time.Duration
}

// sameAmount compares amounts as numbers, so 25 and 25.00 match.
func sameAmount(a, b any) bool {
	as, aok := a.(string)
	bs, bok := b.(string)
	if !aok || !bok {
		return false
	}
	n, ok := actions.CompareAmounts(as, bs)
	return ok && n == 0
}

// fingerprint names the code a plugin ran, so an action shows which code
// started it.
func fingerprint(l *plugins.Loaded) string {
	sum := sha256.Sum256([]byte(l.Logic))
	return hex.EncodeToString(sum[:8])
}

// payments is a plugin that takes payments, with its connection.
func (r *Runner) payments(ctx context.Context, pluginID string) (*plugins.Loaded, *plugins.Connection, error) {
	l, err := r.loaded(ctx, pluginID)
	if err != nil {
		return nil, nil, err
	}
	if l.Manifest.Payments == nil {
		return nil, nil, api.Fail(http.StatusConflict, fmt.Sprintf("the %s plugin doesn't take payments", l.Manifest.Name))
	}
	return l, l.Manifest.FindConnection(l.Manifest.Payments.Connection), nil
}

// StartPayment saves a payment action and asks the plugin to start it with
// the service. It returns the action, pending with the address to send the
// payer to, or failed with why.
func (r *Runner) StartPayment(ctx context.Context, p PaymentStart) (*actions.Action, error) {
	l, def, err := r.payments(ctx, p.PluginID)
	if err != nil {
		return nil, err
	}
	amount, err := actions.Amount(p.Amount)
	if err != nil {
		return nil, err
	}
	currency := strings.ToUpper(p.Currency)
	if !slices.Contains(l.Manifest.Payments.Currencies, currency) {
		return nil, fmt.Errorf("the %s plugin doesn't take %s", l.Manifest.Name, currency)
	}
	saved, err := r.Connections().Find(ctx, l.Manifest.ID, def.ID)
	if err != nil {
		return nil, err
	}
	if saved == nil {
		return nil, fmt.Errorf("the %s connection isn't set up: an administrator adds its keys under Setup › Plugins", def.Label)
	}
	expires := p.Expires
	if expires <= 0 {
		expires = 24 * time.Hour
	}
	until := time.Now().Add(expires)
	store := r.Actions()
	a := &actions.Action{PluginID: l.Manifest.ID, ConnectionID: def.ID, AccountID: saved.AccountID, Kind: PaymentKind,
		Expected: map[string]any{"amount": amount, "currency": currency, "description": p.Description},
		FormID:   p.FormID, EntryID: p.EntryID, FormVersion: p.FormVersion, Code: fingerprint(l), ExpiresAt: &until}
	if err := store.Create(ctx, a); err != nil {
		return nil, err
	}
	returnURL, cancelURL := p.Return(a.ID)
	raw, err := r.run(ctx, l, "payments.start", "payments.start", []any{map[string]any{"actionId": a.ID,
		"amount": amount, "currency": currency, "description": p.Description, "returnUrl": returnURL,
		"cancelUrl": cancelURL}}, r.connectionHosts(l, def.ID), ActionTime)
	var started struct {
		ExternalID  string `json:"externalId"`
		RedirectURL string `json:"redirectUrl"`
	}
	if err == nil {
		err = json.Unmarshal(raw, &started)
	}
	if err == nil {
		err = checkStarted(*def, started.ExternalID, started.RedirectURL)
	}
	if err != nil {
		why := message(err)
		if moveErr := store.Move(ctx, a, actions.Change{To: actions.Failed, Error: why, By: "start"}); moveErr != nil {
			return nil, errors.Join(err, moveErr)
		}
		return a, fmt.Errorf("the payment couldn't start: %s", why)
	}
	if err := store.Move(ctx, a, actions.Change{To: actions.Pending, ExternalID: started.ExternalID,
		RedirectURL: started.RedirectURL, By: "start"}); err != nil {
		return nil, err
	}
	return a, nil
}

// checkStarted refuses a start that would send the payer anywhere but the
// service.
func checkStarted(def plugins.Connection, externalID, redirect string) error {
	if externalID == "" || len(externalID) > 200 {
		return errors.New("the plugin gave no id for the payment, or one over 200 characters")
	}
	u, err := url.Parse(redirect)
	if err != nil || u.Scheme != "https" || !def.HasHost(u.Hostname()) {
		return fmt.Errorf("the plugin sent the payer to %q, which isn't one of %s's addresses", redirect, def.Label)
	}
	return nil
}

// checked is the service's answer about a payment.
type checked struct {
	Status     string `json:"status"`
	ExternalID string `json:"externalId"`
	Amount     string `json:"amount"`
	Currency   string `json:"currency"`
	// AccountID, when the plugin gives it, is the account the money went
	// to, which must be the one the payment started with.
	AccountID string `json:"accountId"`
}

// serviceStatuses are what the service can say about a payment.
var serviceStatuses = map[string]actions.Status{
	"pending": actions.Pending, "completed": actions.Completed, "failed": actions.Failed,
	"cancelled": actions.Cancelled, "refunded": actions.Refunded,
}

// CheckPayment asks the service about a payment, through its plugin, and
// moves the action to what the service says, if that matches what
// MissionFlow asked for. by is what asked: "check", "webhook", or "return".
func (r *Runner) CheckPayment(ctx context.Context, a *actions.Action, by string) error {
	if !a.Status.Open() && a.Status != actions.Completed {
		return nil
	}
	store := r.Actions()
	l, def, err := r.payments(ctx, a.PluginID)
	if err != nil && !api.IsAbort(err) {
		// Not knowing is no reason to give up on a payment.
		return err
	}
	if err != nil {
		return r.expireIfDue(ctx, a, err.Error(), by)
	}
	saved, err := r.Connections().Find(ctx, a.PluginID, a.ConnectionID)
	if err != nil {
		return err
	}
	if saved == nil || saved.AccountID != a.AccountID {
		why := fmt.Sprintf("the %s connection no longer points at account %s", def.Label, a.AccountID)
		if !a.Status.Open() {
			return errors.New(why)
		}
		return store.Move(ctx, a, actions.Change{To: actions.Mismatch, Error: why, By: by})
	}
	if a.Status == actions.Created {
		// It never reached the service; its start failed partway.
		return r.expireIfDue(ctx, a, "the payment never reached the service", by)
	}
	raw, err := r.run(ctx, l, "payments.check", "payments.check", []any{map[string]any{"actionId": a.ID,
		"externalId": a.ExternalID, "amount": a.Expected["amount"], "currency": a.Expected["currency"]}},
		r.connectionHosts(l, def.ID), ActionTime)
	var answer checked
	if err == nil {
		err = json.Unmarshal(raw, &answer)
	}
	if err != nil {
		// The service or the plugin failed: try again later.
		return store.Move(ctx, a, actions.Change{To: a.Status, By: by})
	}
	to, ok := serviceStatuses[answer.Status]
	if !ok {
		return store.Move(ctx, a, actions.Change{To: a.Status, Note: fmt.Sprintf("the plugin said %q", answer.Status), By: by})
	}
	actual := map[string]any{"status": answer.Status, "amount": answer.Amount, "currency": answer.Currency}
	if answer.ExternalID != "" && answer.ExternalID != a.ExternalID {
		return store.Move(ctx, a, actions.Change{To: actions.Mismatch, Actual: actual, By: by,
			Error: fmt.Sprintf("the service answered about %s, not %s", answer.ExternalID, a.ExternalID)})
	}
	if answer.AccountID != "" && answer.AccountID != a.AccountID {
		return store.Move(ctx, a, actions.Change{To: actions.Mismatch, Actual: actual, By: by,
			Error: fmt.Sprintf("the money went to account %s, not %s", answer.AccountID, a.AccountID)})
	}
	switch {
	case to == a.Status:
		if to == actions.Pending {
			return r.expireIfDue(ctx, a, "", by)
		}
		return nil
	case to == actions.Completed && (!sameAmount(answer.Amount, a.Expected["amount"]) ||
		!strings.EqualFold(answer.Currency, fmt.Sprint(a.Expected["currency"]))):
		return store.Move(ctx, a, actions.Change{To: actions.Mismatch, Actual: actual, By: by,
			Error: fmt.Sprintf("paid %s %s, not %s %s", answer.Amount, answer.Currency, a.Expected["amount"], a.Expected["currency"])})
	case !actions.CanMove(a.Status, to):
		return nil
	}
	return store.Move(ctx, a, actions.Change{To: to, Actual: actual, By: by})
}

// expireIfDue expires an open action past its time, and otherwise marks
// it checked.
func (r *Runner) expireIfDue(ctx context.Context, a *actions.Action, why, by string) error {
	store := r.Actions()
	if a.ExpiresAt != nil && time.Now().After(*a.ExpiresAt) && actions.CanMove(a.Status, actions.Expired) {
		return store.Move(ctx, a, actions.Change{To: actions.Expired, Error: why, By: by})
	}
	if a.Status == actions.Created && actions.CanMove(a.Status, actions.Failed) &&
		time.Since(a.CreatedAt) > 10*time.Minute {
		return store.Move(ctx, a, actions.Change{To: actions.Failed, Error: why, By: by})
	}
	if !a.Status.Open() {
		return nil
	}
	return store.Move(ctx, a, actions.Change{To: a.Status, By: by})
}

// ErrNotPaid is a refund of a payment that isn't completed.
var ErrNotPaid = api.Fail(http.StatusConflict, "Only a completed payment can be refunded")

// RefundPayment asks the service to give a completed payment back, in full.
func (r *Runner) RefundPayment(ctx context.Context, a *actions.Action, by string) error {
	if a.Kind != PaymentKind || a.Status != actions.Completed {
		return ErrNotPaid
	}
	l, def, err := r.payments(ctx, a.PluginID)
	if err != nil {
		return err
	}
	saved, err := r.Connections().Find(ctx, a.PluginID, a.ConnectionID)
	if err != nil {
		return err
	}
	if saved == nil || saved.AccountID != a.AccountID {
		return api.Fail(http.StatusConflict, fmt.Sprintf(
			"The %s connection no longer points at the account this payment went to, so it can't be refunded here", def.Label))
	}
	raw, err := r.run(ctx, l, "payments.refund", "payments.refund", []any{map[string]any{"actionId": a.ID,
		"externalId": a.ExternalID, "amount": a.Expected["amount"], "currency": a.Expected["currency"]}},
		r.connectionHosts(l, def.ID), ActionTime)
	var answer struct {
		Status string `json:"status"`
	}
	if err == nil {
		err = json.Unmarshal(raw, &answer)
	}
	if err != nil {
		// It may have been refunded before, in a try that couldn't be saved.
		if check := r.CheckPayment(ctx, a, by); check == nil && a.Status == actions.Refunded {
			return nil
		}
		return api.Fail(http.StatusBadGateway, "The refund didn't go through: "+message(err))
	}
	store := r.Actions()
	if answer.Status == "refunded" {
		return store.Move(ctx, a, actions.Change{To: actions.Refunded, By: by})
	}
	return store.Move(ctx, a, actions.Change{To: a.Status, Note: "Refund asked for; the service is still working on it", By: by})
}

// errNoWebhook is a webhook address that names nothing.
var errNoWebhook = api.Fail(http.StatusNotFound, "Not Found")

// maxWebhookIDs bounds what one webhook can make MissionFlow check.
const maxWebhookIDs = 20

// Webhook hands a service's call to the connection's plugin, which says
// which payments it is about, and checks each with the service.
func (r *Runner) Webhook(ctx context.Context, pluginID, connectionID, token string, headers http.Header, body string) error {
	saved, err := r.Connections().ByWebhook(ctx, pluginID, connectionID, token)
	if err != nil {
		return err
	}
	if saved == nil {
		return errNoWebhook
	}
	installed, err := r.Installed(ctx)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(installed, func(l *plugins.Loaded) bool { return l.Manifest.ID == pluginID && l.Enabled })
	if at < 0 {
		return errNoWebhook
	}
	l := installed[at]
	function := "webhooks." + connectionID
	flat := map[string]string{}
	for key := range headers {
		flat[strings.ToLower(key)] = headers.Get(key)
	}
	raw, err := r.run(ctx, l, function, function, []any{map[string]any{"headers": flat, "body": body}},
		r.connectionHosts(l, connectionID), ActionTime)
	if err != nil {
		return api.Fail(http.StatusBadRequest, message(err))
	}
	var said struct {
		ExternalIDs []string `json:"externalIds"`
		ExternalID  string   `json:"externalId"`
	}
	if raw != nil && string(raw) != "null" {
		if err := json.Unmarshal(raw, &said); err != nil {
			return api.Fail(http.StatusBadRequest, "the plugin's answer wasn't { externalIds }")
		}
	}
	ids := said.ExternalIDs
	if said.ExternalID != "" {
		ids = append(ids, said.ExternalID)
	}
	if len(ids) > maxWebhookIDs {
		ids = ids[:maxWebhookIDs]
	}
	store := r.Actions()
	var errs []error
	for _, id := range ids {
		found, err := store.ByExternal(ctx, pluginID, connectionID, id)
		if err != nil {
			return err
		}
		for i := range found {
			if err := r.CheckPayment(ctx, &found[i], "webhook"); err != nil && !errors.Is(err, actions.ErrMoved) {
				errs = append(errs, err)
			}
		}
	}
	if len(errs) > 0 {
		return errors.Join(ErrCheckLater, errors.Join(errs...))
	}
	return nil
}

// ErrCheckLater is a webhook that was understood, but whose payments could
// not all be checked: the scheduled check tries those again.
var ErrCheckLater = errors.New("the payments will be checked again")

// ActionsJob is the scheduled job that checks waiting actions.
const ActionsJob = "plugin.actions"

// CheckActions asks services about the actions still waiting on them, and
// expires those past their time.
func (r *Runner) CheckActions(ctx context.Context) error {
	due, err := r.Actions().Due(ctx, 50)
	if err != nil {
		return err
	}
	on, err := r.Active(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for i := range due {
		// A plugin that is off waits: its payments are checked once it's
		// back on.
		if due[i].Kind != PaymentKind || !slices.ContainsFunc(on, func(l *plugins.Loaded) bool { return l.Manifest.ID == due[i].PluginID }) {
			continue
		}
		if err := r.CheckPayment(ctx, &due[i], "check"); err != nil && !errors.Is(err, actions.ErrMoved) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// PaymentPlugin is an installed plugin that takes payments, for choosing
// one on a form.
type PaymentPlugin struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Currencies []string `json:"currencies"`
	// Ready is its connection having keys saved.
	Ready bool `json:"ready"`
	// Enabled is turned on. A form can be set up with a plugin that is
	// off, but takes no payments until it is on.
	Enabled bool `json:"enabled"`
}

// PaymentPlugins are the installed plugins that take payments, on or off.
func (r *Runner) PaymentPlugins(ctx context.Context) ([]PaymentPlugin, error) {
	active, err := r.Installed(ctx)
	if err != nil {
		return nil, err
	}
	out := []PaymentPlugin{}
	for _, l := range active {
		if l.Manifest.Payments == nil {
			continue
		}
		saved, err := r.Connections().Find(ctx, l.Manifest.ID, l.Manifest.Payments.Connection)
		if err != nil {
			return nil, err
		}
		out = append(out, PaymentPlugin{ID: l.Manifest.ID, Name: l.Manifest.Name,
			Currencies: l.Manifest.Payments.Currencies, Ready: saved != nil, Enabled: l.Enabled})
	}
	return out, nil
}
