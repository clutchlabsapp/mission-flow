package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/files"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Plugins' connections: the keys they reach outside services with. Saving
// keys takes the administrator's password and a two-step code, and every
// administrator is emailed about it, so keys can't be swapped quietly.
func (a *App) connectionRoutes(router *api.Router) {
	router.Handle("GET /api/admin/plugins/{id}/connections", a.pluginConnections)
	router.Handle("PUT /api/admin/plugins/{id}/connections/{connection}", a.savePluginConnection)
	router.Handle("DELETE /api/admin/plugins/{id}/connections/{connection}", a.deletePluginConnection)
	router.Handle("POST /api/admin/plugins/{id}/connections/{connection}/replace-address", a.replaceWebhook)
	router.HandleUpTo("POST /api/hooks/{plugin}/{connection}/{token}", pluginrun.MaxWebhookBody(files.MostLimitMB<<20), a.receiveWebhook)
}

// receiveWebhook hands a service's call to its plugin. The address's token
// is the only sign-in, checked before the call is read.
func (a *App) receiveWebhook(r *http.Request) (any, error) {
	if a.Plugins == nil {
		return nil, api.Fail(http.StatusNotFound, "Not Found")
	}
	webhook, err := a.Plugins.OpenWebhook(r.Context(), r.PathValue("plugin"), r.PathValue("connection"), r.PathValue("token"))
	if err != nil {
		return nil, err
	}
	if err := webhook.Receive(r.Context(), pluginrun.WebhookRequest{Header: r.Header, Query: r.URL.Query(), Body: r.Body}); err != nil {
		// Anything else is an error answer, so the service sends it again.
		if !errors.Is(err, pluginrun.ErrCheckLater) {
			return nil, err
		}
		a.Log.Warn("webhook check failed", "plugin", r.PathValue("plugin"), "error", err)
	}
	return map[string]bool{"received": true}, nil
}

// connectionView is a connection as the admin screen shows it: what the
// plugin asks for, and what is saved, without the keys.
type connectionView struct {
	plugins.Connection
	Saved      *connections.Connection `json:"saved"`
	WebhookURL string                  `json:"webhookUrl,omitempty"`
	// Desktop is the desktop app, where no service can call a webhook or
	// send people back from signing in.
	Desktop bool `json:"desktop,omitempty"`
}

// webhookPath is where a service calls a connection's webhook.
func webhookPath(pluginID, connectionID, token string) string {
	return "/api/hooks/" + pluginID + "/" + connectionID + "/" + token
}

// installedPlugin is an active plugin, for its connections, to someone who
// may change it.
func (a *App) installedPlugin(r *http.Request) (*plugins.Installed, error) {
	return a.installedPluginFor(r, meta.AdminPlugins)
}

func (a *App) installedPluginFor(r *http.Request, types ...meta.AdminType) (*plugins.Installed, error) {
	if _, err := auth.RequireType(r, types...); err != nil {
		return nil, err
	}
	p, err := a.pluginInstaller().Find(r.Context(), r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	if p == nil || !p.IsActive {
		return nil, api.Fail(http.StatusNotFound, "Plugin not found")
	}
	return p, nil
}

// pluginConnections is what each connection asks for and what is saved. Its
// webhook address holds a secret, so Oversight doesn't get it.
func (a *App) pluginConnections(r *http.Request) (any, error) {
	p, err := a.installedPluginFor(r, meta.AdminPlugins, meta.AdminOversight)
	if err != nil {
		return nil, err
	}
	saved, err := a.Plugins.Connections().List(r.Context(), p.PluginID)
	if err != nil {
		return nil, err
	}
	views := []connectionView{}
	for _, def := range p.Manifest.Connections {
		view := connectionView{Connection: def, Desktop: a.Config.Desktop}
		for i := range saved {
			if saved[i].ConnectionID == def.ID {
				view.Saved = &saved[i]
				if def.Webhooks && !a.Config.Desktop && auth.From(r).Can(meta.AdminPlugins) {
					view.WebhookURL = a.siteOrigin(r) + webhookPath(p.PluginID, def.ID, saved[i].WebhookToken())
				}
			}
		}
		views = append(views, view)
	}
	return views, nil
}

// connectionInput is keys an administrator typed, with their password and
// a two-step code. ConfirmAccount repeats the new account's id when the
// keys belong to a different account than before.
type connectionInput struct {
	Values         map[string]string `json:"values"`
	Password       string            `json:"password"`
	Code           string            `json:"code"`
	ConfirmAccount string            `json:"confirmAccount"`
}

// accountChange is the answer when keys belong to another account: nothing
// is saved until the administrator confirms the new account.
type accountChange struct {
	Message     string `json:"message"`
	AccountFrom string `json:"accountFrom"`
	AccountTo   string `json:"accountTo"`
	NameTo      string `json:"nameTo"`
}

func (a *App) savePluginConnection(r *http.Request) (any, error) {
	p, err := a.installedPlugin(r)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	def := p.Manifest.FindConnection(r.PathValue("connection"))
	if def == nil {
		return nil, api.Fail(http.StatusNotFound, "This plugin has no such connection")
	}
	if !a.Cipher.IsConfigured() {
		return nil, connections.ErrNeedsKey
	}
	user, err := a.reconfirmingUser(r)
	if err != nil {
		return nil, err
	}
	var input connectionInput
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	sender, err := a.systemSender(ctx)
	if err != nil {
		return nil, err
	}
	keys := a.Plugins.Connections()
	saved, err := keys.Find(ctx, p.PluginID, def.ID)
	if err != nil {
		return nil, err
	}
	candidate, err := connections.Candidate(*def, p.PluginID, saved, input.Values)
	if err != nil {
		return nil, err
	}
	var account pluginrun.Account
	if def.Auth.Kind == plugins.AuthSignIn {
		account.ID, err = a.checkSignInKeys(ctx, p, candidate)
	} else {
		account, err = a.Plugins.VerifyConnection(ctx, p.PluginID, candidate)
	}
	if err != nil {
		return nil, err
	}
	if saved != nil && saved.AccountID != account.ID && input.ConfirmAccount != account.ID {
		// Nothing is saved: the screen asks the administrator to confirm.
		return map[string]any{"confirmAccount": accountChange{
			Message: fmt.Sprintf("These keys are for a different account (%s) than the saved ones (%s). Confirm to switch accounts.",
				describeAccount(account.ID, account.Name), describeAccount(saved.AccountID, saved.AccountName)),
			AccountFrom: saved.AccountID, AccountTo: account.ID, NameTo: account.Name}}, nil
	}
	// The password and code are checked last, so a mistake above doesn't use
	// up a code.
	if err := a.checkPasswordAgain(r, user, input.Password); err != nil {
		return nil, err
	}
	if kind, err := a.checkCode(r, user, strings.TrimSpace(input.Code), false); err != nil || kind == "" {
		if err == nil {
			err = api.Fail(http.StatusForbidden, "That two-step code isn't right, or was already used. Wait for the next one")
		}
		return nil, err
	}
	previous := ""
	if saved != nil {
		previous = saved.AccountID
	}
	candidate.AccountID, candidate.AccountName = account.ID, account.Name
	if err := keys.Save(ctx, candidate, user.ID); err != nil {
		return nil, err
	}
	detail := map[string]any{"plugin": p.Name, "connection": def.Label, "accountId": account.ID, "accountName": account.Name}
	if previous != "" && previous != account.ID {
		detail["previousAccountId"] = previous
	}
	a.Audit(r, store.AuditConnectionSaved, AuditOptions{Target: "plugin", TargetID: p.PluginID, Detail: detail})

	what := "saved keys for"
	switch {
	case saved == nil:
		what = "added keys for"
	case previous != account.ID:
		what = "switched to a different account for"
	}
	body := fmt.Sprintf("%s (%s) %s %s in the %s plugin at %s.\n\nAccount: %s\n",
		user.Name, user.Email, what, def.Label, p.Name, time.Now().UTC().Format("2 January 2006 15:04 UTC"),
		describeAccount(account.ID, account.Name))
	if previous != "" && previous != account.ID {
		body += fmt.Sprintf("Before: %s\n", describeAccount(previous, saved.AccountName))
	}
	body += "\nIf you didn't expect this, remove the keys under Setup › Plugins, then change the account's keys with " +
		"the service and your MissionFlow password.\n"
	a.emailAdmins(ctx, sender, fmt.Sprintf("%s keys changed in MissionFlow", def.Label), body, user.ID)

	return connectionView{Connection: *def, Saved: candidate}, nil
}

func (a *App) deletePluginConnection(r *http.Request) (any, error) {
	p, err := a.installedPlugin(r)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	def := p.Manifest.FindConnection(r.PathValue("connection"))
	if def == nil {
		return nil, api.Fail(http.StatusNotFound, "This plugin has no such connection")
	}
	if err := a.Plugins.Connections().Delete(ctx, p.PluginID, def.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditConnectionDeleted, AuditOptions{Target: "plugin", TargetID: p.PluginID,
		Detail: map[string]any{"plugin": p.Name, "connection": def.Label}})
	if sender, err := a.systemSender(ctx); err == nil {
		who := "An administrator"
		if caller := auth.From(r); caller != nil {
			who = caller.Name
		}
		a.emailAdmins(ctx, sender, fmt.Sprintf("%s keys removed in MissionFlow", def.Label),
			fmt.Sprintf("%s removed the keys for %s in the %s plugin. It can't reach %s until someone adds them again.\n",
				who, def.Label, p.Name, def.Label), "")
	}
	return nil, nil
}

// replaceWebhook gives a connection a new webhook address, for when the
// old one leaked. The old one stops at once.
func (a *App) replaceWebhook(r *http.Request) (any, error) {
	p, err := a.installedPlugin(r)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	def := p.Manifest.FindConnection(r.PathValue("connection"))
	if def == nil || !def.Webhooks {
		return nil, api.Fail(http.StatusNotFound, "This plugin has no such connection")
	}
	keys := a.Plugins.Connections()
	saved, err := keys.Find(ctx, p.PluginID, def.ID)
	if err != nil {
		return nil, err
	}
	if saved == nil {
		return nil, api.Fail(http.StatusConflict, "This connection has no address yet: save its keys first")
	}
	if err := keys.ReplaceWebhook(ctx, saved); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditWebhookReplaced, AuditOptions{Target: "plugin", TargetID: p.PluginID,
		Detail: map[string]any{"plugin": p.Name, "connection": def.Label}})
	return map[string]string{"webhookUrl": a.siteOrigin(r) + webhookPath(p.PluginID, def.ID, saved.WebhookToken())}, nil
}

func describeAccount(id, name string) string {
	if name == "" {
		return id
	}
	return name + " (" + id + ")"
}

// reconfirmingUser is the administrator saving keys, who must be a person
// with two-step sign-in on: their password and a code are asked for again.
func (a *App) reconfirmingUser(r *http.Request) (*store.User, error) {
	caller := must.Get(auth.RequireType(r, meta.AdminPlugins)) // installedPlugin has checked
	if caller.TokenID != nil {
		return nil, api.Fail(http.StatusForbidden, "Connection keys are saved by a person, in the app, not with an API token")
	}
	user, err := a.activeUser(r.Context(), caller.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, api.Fail(http.StatusUnauthorized, "Unauthorized")
	}
	if !user.MFAEnabled {
		return nil, api.Fail(http.StatusForbidden,
			"Saving connection keys needs your password and a two-step code. Turn on two-step sign-in under My account first")
	}
	return user, nil
}

// systemSender is the account MissionFlow's own notices go from: the first
// active, set-up one. Keys aren't saved without one, so every
// administrator hears about it.
func (a *App) systemSender(ctx context.Context) (*email.Account, error) {
	accounts, err := a.emailStore().Accounts(ctx)
	if err != nil {
		return nil, err
	}
	for i := range accounts {
		if accounts[i].IsActive && accounts[i].IsReady() {
			return &accounts[i], nil
		}
	}
	return nil, api.Fail(http.StatusConflict,
		"Set up an email account under Setup › Email first: every administrator is emailed when connection keys change")
}

// emailAdmins queues a notice to everyone active who can change plugins,
// which every administrator can. A failure is
// logged, not returned: the change it reports has already happened.
func (a *App) emailAdmins(ctx context.Context, from *email.Account, subject, body, by string) {
	users, err := store.Users(ctx, a.DB)
	if err != nil {
		a.Log.Warn("could not list administrators to email", "error", err)
		return
	}
	var createdBy *string
	if by != "" {
		createdBy = &by
	}
	for _, u := range users {
		if !(u.IsAdmin || u.Permissions.HasAdmin(meta.AdminPlugins)) || !u.IsActive || u.IsPluginUser() || u.Email == "" {
			continue
		}
		m := &email.Message{AccountID: &from.ID, FromAddress: from.FromAddress, ToAddress: u.Email, Subject: subject,
			Body: body, CreatedBy: createdBy}
		if err := a.queueEmail(ctx, m); err != nil {
			a.Log.Warn("could not email an administrator", "to", u.Email, "error", err)
		}
	}
}
