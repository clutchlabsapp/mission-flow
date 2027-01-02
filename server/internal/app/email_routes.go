package app

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// The email accounts MissionFlow sends from, and the log of what it sent,
// for administrators.
func (a *App) emailRoutes(router *api.Router) {
	router.Handle("GET /api/admin/email/accounts", a.adminEmailAccounts)
	router.Handle("POST /api/admin/email/accounts", a.createEmailAccount)
	router.Handle("PATCH /api/admin/email/accounts/{id}", a.updateEmailAccount)
	router.Handle("DELETE /api/admin/email/accounts/{id}", a.deleteEmailAccount)
	router.Handle("POST /api/admin/email/accounts/{id}/test", a.testEmailAccount)
	router.Handle("POST /api/admin/email/accounts/{id}/sign-in", a.beginEmailSignIn)
	router.HandleWriter("GET "+emailSignInPath, a.finishEmailSignIn)
	router.Handle("PUT /api/admin/email/password-sender", a.choosePasswordSender)
	router.Handle("GET /api/admin/email/addresses", a.adminEmailAddresses)
	router.Handle("POST /api/admin/email/addresses", a.createEmailAddress)
	router.Handle("PATCH /api/admin/email/addresses/{id}", a.updateEmailAddress)
	router.Handle("DELETE /api/admin/email/addresses/{id}", a.deleteEmailAddress)
	router.Handle("GET /api/admin/email/messages", a.adminEmailMessages)
	router.Handle("POST /api/admin/email/messages/{id}/retry", a.together((*App).retryEmailMessage))
}

// emailSignInPath is where Microsoft and Google send an administrator back
// to; it is registered with the app the organization made.
const emailSignInPath = "/api/admin/email/sign-in/callback"

func (a *App) emailStore() email.Store { return email.Store{DB: a.DB, Cipher: a.Cipher} }

func (a *App) outbox() email.Outbox { return email.Outbox{DB: a.DB, Files: a.Files} }

// emailAccountView is an account as the admin screen shows it: whether it
// has a secret, never the secret.
type emailAccountView struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	FromAddress     string         `json:"fromAddress"`
	FromName        string         `json:"fromName"`
	Provider        email.Provider `json:"provider"`
	Settings        email.Settings `json:"settings"`
	HasSecret       bool           `json:"hasSecret"`
	IsConnected     bool           `json:"isConnected"`
	ConnectedAs     string         `json:"connectedAs,omitempty"`
	AllowedProfiles []string       `json:"allowedProfiles"`
	SendAsUsers     bool           `json:"sendAsUsers"`
	SendAsProfiles  []string       `json:"sendAsProfiles"`
	IsActive        bool           `json:"isActive"`
	IsReady         bool           `json:"isReady"`
	UpdatedAt       *api.Time      `json:"updatedAt,omitempty"`
}

func emailAccountJSON(account email.Account) emailAccountView {
	return emailAccountView{ID: account.ID, Name: account.Name, FromAddress: account.FromAddress, FromName: account.FromName,
		Provider: account.Provider, Settings: account.Settings, HasSecret: account.Secret != "",
		IsConnected: account.RefreshToken != "", ConnectedAs: account.ConnectedAs, AllowedProfiles: account.AllowedProfiles,
		SendAsUsers: account.SendAsUsers, SendAsProfiles: account.SendAsProfiles, IsActive: account.IsActive, IsReady: account.IsReady(), UpdatedAt: api.TimeOf(account.UpdatedAt)}
}

// emailRedirectURL is this server's sign-in return address, as the browser
// reaches it.
func (a *App) emailRedirectURL(r *http.Request) string {
	return a.siteOrigin(r) + emailSignInPath
}

// siteOrigin is this server's address as the browser reaches it, such as
// https://crm.example.org.
func (a *App) siteOrigin(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || a.BrowserIsOnHTTPS(r) {
		scheme = "https"
	}
	return scheme + "://" + a.siteHost(r)
}

// siteHost is the host, and any port, that the browser asked for.
func (a *App) siteHost(r *http.Request) string {
	if a.Config.TrustedProxies > 0 {
		if forwarded := firstForwarded(r, "X-Forwarded-Host"); forwarded != "" {
			return forwarded
		}
	}
	return r.Host
}

// adminEmailAccounts is every account. Forms picks one for confirmations, so
// it gets their names and addresses without how they are set up.
func (a *App) adminEmailAccounts(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminEmail, meta.AdminOversight, meta.AdminForms)
	if err != nil {
		return nil, err
	}
	accounts, err := a.emailStore().Accounts(r.Context())
	if err != nil {
		return nil, err
	}
	sender, err := store.PasswordSender(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	views := make([]emailAccountView, len(accounts))
	for i, account := range accounts {
		views[i] = emailAccountJSON(account)
		if !caller.Can(meta.AdminEmail, meta.AdminOversight) {
			views[i] = emailAccountView{ID: account.ID, Name: account.Name, FromAddress: account.FromAddress, FromName: account.FromName,
				Provider: account.Provider, AllowedProfiles: []string{}, SendAsProfiles: []string{}, IsActive: account.IsActive, IsReady: account.IsReady()}
		}
	}
	return map[string]any{
		"accounts":    views,
		"redirectUrl": a.emailRedirectURL(r),
		// logOnly warns that nothing is really being delivered.
		"logOnly": a.Config.EmailLogOnly,
		// passwordSender is the account chosen for password emails, or "".
		"passwordSender": sender,
	}, nil
}

// choosePasswordSender picks the account that password emails are sent from,
// or none with an empty ID.
func (a *App) choosePasswordSender(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminEmail); err != nil {
		return nil, err
	}
	var input struct {
		AccountID string `json:"accountId"`
	}
	if err := api.DecodeRequired(r, &input, "accountId"); err != nil {
		return nil, err
	}
	var chosen email.Account
	if input.AccountID != "" {
		account, err := a.emailStore().Account(r.Context(), input.AccountID)
		if err != nil {
			return nil, err
		}
		if account == nil {
			return nil, api.Fail(http.StatusNotFound, "No such email account")
		}
		chosen = *account
	}
	if err := store.SavePasswordSender(r.Context(), a.DB, chosen.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditPasswordSender, AuditOptions{Target: "emailAccount", TargetID: chosen.ID,
		Detail: map[string]any{"name": chosen.Name, "from": chosen.FromAddress}})
	return map[string]string{"passwordSender": chosen.ID}, nil
}

// emailAccountInput is a create or a full update. A missing secret keeps the
// one saved; an empty one clears it.
type emailAccountInput struct {
	Name            string         `json:"name"`
	FromAddress     string         `json:"fromAddress"`
	FromName        string         `json:"fromName"`
	Provider        email.Provider `json:"provider"`
	Settings        email.Settings `json:"settings"`
	Secret          *string        `json:"secret"`
	AllowedProfiles []string       `json:"allowedProfiles"`
	SendAsUsers     bool           `json:"sendAsUsers"`
	SendAsProfiles  []string       `json:"sendAsProfiles"`
	IsActive        *bool          `json:"isActive"`
}

// apply copies the input over an account. A change of provider or app
// drops the sign-in, which belonged to the old one.
func (a *App) applyEmailAccount(ctx context.Context, account *email.Account, input emailAccountInput) error {
	if account.Provider != input.Provider || account.Settings.ClientID != input.Settings.ClientID ||
		account.Settings.TenantID != input.Settings.TenantID {
		account.RefreshToken, account.ConnectedAs = "", ""
	}
	account.Name, account.FromAddress = strings.TrimSpace(input.Name), strings.TrimSpace(input.FromAddress)
	account.FromName, account.Provider = strings.TrimSpace(input.FromName), input.Provider
	account.Settings = input.Settings
	account.Settings.Host, account.Settings.Username = strings.TrimSpace(account.Settings.Host), strings.TrimSpace(account.Settings.Username)
	if input.Secret != nil {
		account.Secret = *input.Secret
	}
	if input.IsActive != nil {
		account.IsActive = *input.IsActive
	}
	var err error
	if account.AllowedProfiles, err = a.knownProfiles(ctx, input.AllowedProfiles); err != nil {
		return err
	}
	account.SendAsUsers = input.SendAsUsers
	account.SendAsProfiles, err = a.knownProfiles(ctx, input.SendAsProfiles)
	return err
}

// knownProfiles is the profiles named, as the database writes their ids,
// refusing any that doesn't exist.
func (a *App) knownProfiles(ctx context.Context, ids []string) ([]string, error) {
	known := []string{}
	for _, id := range ids {
		profile, err := store.ProfileByID(ctx, a.DB, id)
		if err != nil {
			return nil, err
		}
		if profile == nil {
			return nil, api.Fail(http.StatusBadRequest, "Unknown profile "+id)
		}
		known = append(known, profile.ID)
	}
	return known, nil
}

func (a *App) createEmailAccount(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminEmail)
	if err != nil {
		return nil, err
	}
	var input emailAccountInput
	if err := api.DecodeRequired(r, &input, "name", "fromAddress", "provider"); err != nil {
		return nil, err
	}
	account := email.Account{IsActive: true, Provider: input.Provider, Settings: input.Settings, CreatedBy: &caller.UserID}
	if err := a.applyEmailAccount(r.Context(), &account, input); err != nil {
		return nil, err
	}
	err = a.DB.InTx(r.Context(), func(d *db.DB) error {
		emails := email.Store{DB: d, Cipher: a.Cipher}
		if err := emails.Save(r.Context(), &account); err != nil {
			return err
		}
		// Its own address is the first people can send from, for the same
		// profiles, unless another account's list has it already.
		own := email.Address{Address: account.FromAddress, Name: account.FromName, AccountID: account.ID,
			AllowedProfiles: account.AllowedProfiles, IsActive: true, CreatedBy: &caller.UserID}
		if err := emails.SaveAddress(r.Context(), &own); err != nil && !errors.Is(err, email.ErrAddressTaken) {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditEmailAccountCreated, AuditOptions{Target: "emailAccount", TargetID: account.ID,
		Detail: map[string]any{"name": account.Name, "from": account.FromAddress, "provider": account.Provider}})
	return emailAccountJSON(account), nil
}

func (a *App) findEmailAccount(r *http.Request) (*email.Account, *auth.Context, error) {
	caller, err := auth.RequireType(r, meta.AdminEmail)
	if err != nil {
		return nil, nil, err
	}
	account, err := a.emailStore().Account(r.Context(), r.PathValue("id"))
	if err == nil && account == nil {
		err = api.Fail(http.StatusNotFound, "No such email account")
	}
	return account, caller, err
}

func (a *App) updateEmailAccount(r *http.Request) (any, error) {
	account, _, err := a.findEmailAccount(r)
	if err != nil {
		return nil, err
	}
	var input emailAccountInput
	if err := api.DecodeRequired(r, &input, "name", "fromAddress", "provider"); err != nil {
		return nil, err
	}
	if err := a.applyEmailAccount(r.Context(), account, input); err != nil {
		return nil, err
	}
	if err := a.emailStore().Save(r.Context(), account); err != nil {
		return nil, err
	}
	if a.SignIns != nil {
		a.SignIns.Forget(account.ID)
	}
	detail := map[string]any{"name": account.Name, "from": account.FromAddress, "isActive": account.IsActive}
	if input.Secret != nil {
		detail["secretChanged"] = true
	}
	a.Audit(r, store.AuditEmailAccountUpdated, AuditOptions{Target: "emailAccount", TargetID: account.ID, Detail: detail})
	return emailAccountJSON(*account), nil
}

func (a *App) deleteEmailAccount(r *http.Request) (any, error) {
	account, _, err := a.findEmailAccount(r)
	if err != nil {
		return nil, err
	}
	if err := a.emailStore().Delete(r.Context(), account.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditEmailAccountDeleted, AuditOptions{Target: "emailAccount", TargetID: account.ID,
		Detail: map[string]any{"name": account.Name, "from": account.FromAddress}})
	return nil, nil
}

// queueEmail puts a message in the outbox and wakes the sender.
func (a *App) queueEmail(ctx context.Context, m *email.Message) error {
	if err := email.Place(ctx, a.DB, a.Files, m); err != nil {
		return err
	}
	if err := email.Queue(ctx, a.DB.Write, a.DB.Flavor, m); err != nil {
		email.Unplace(ctx, a.DB, a.Files, m)
		return err
	}
	// Once it is saved, or the worker wakes to find nothing.
	a.DB.AfterCommit(func(*db.DB) { a.Email.Wake() })
	return nil
}

// testEmailAccount sends a short message, to the administrator unless they
// name someone else, so they can see the account works.
func (a *App) testEmailAccount(r *http.Request) (any, error) {
	account, caller, err := a.findEmailAccount(r)
	if err != nil {
		return nil, err
	}
	var input struct {
		To string `json:"to"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	to := strings.TrimSpace(input.To)
	if to == "" {
		to = caller.Email
	}
	if !account.IsReady() {
		return nil, api.Fail(http.StatusBadRequest, "Finish setting up the account first: it needs its password, key or sign-in")
	}
	m := email.Message{AccountID: &account.ID, FromAddress: account.FromAddress, ToAddress: to,
		Subject: "Test email from MissionFlow",
		Body: "This is a test from the email account \"" + account.Name + "\" in MissionFlow.\n\n" +
			"If you are reading it, the account can send.",
		CreatedBy: &caller.UserID}
	if err := email.CheckMessage(m.ToAddress, m.Subject, m.Body); err != nil {
		return nil, err
	}
	if err := a.queueEmail(r.Context(), &m); err != nil {
		return nil, err
	}
	return m, nil
}

// beginEmailSignIn is the Microsoft or Google address to send the
// administrator to.
func (a *App) beginEmailSignIn(r *http.Request) (any, error) {
	account, caller, err := a.findEmailAccount(r)
	if err != nil {
		return nil, err
	}
	switch {
	case !account.Provider.SignsIn():
		return nil, api.Fail(http.StatusBadRequest, "Only Office 365 and Gmail accounts sign in")
	case account.Settings.ClientID == "" || account.Secret == "":
		return nil, api.Fail(http.StatusBadRequest, "Save the app's client ID and client secret first")
	case a.SignIns == nil:
		return nil, api.Fail(http.StatusServiceUnavailable, "Email is not running on this server")
	}
	state := a.SignIns.Begin(account.ID, caller.UserID)
	return map[string]string{"url": email.AuthCodeURL(a.SignIns.Config(*account, a.emailRedirectURL(r)), state)}, nil
}

// finishEmailSignIn is where Microsoft or Google send the administrator
// back. It keeps the sign-in and returns them to the email screen, with
// what went wrong if anything did.
func (a *App) finishEmailSignIn(w http.ResponseWriter, r *http.Request) (any, error) {
	back := func(query url.Values) (any, error) {
		http.Redirect(w, r, "/admin/email?"+query.Encode(), http.StatusFound)
		return api.Written{}, nil
	}
	failed := func(reason string) (any, error) { return back(url.Values{"signInError": {reason}}) }
	caller, err := auth.RequireType(r, meta.AdminEmail)
	if err != nil {
		return failed("Sign in to MissionFlow as someone who can set up email, then try again.")
	}
	params := r.URL.Query()
	if a.SignIns == nil {
		return failed("Email is not running on this server.")
	}
	accountID, ok := a.SignIns.Finish(params.Get("state"), caller.UserID)
	if !ok {
		return failed("The sign-in took too long or was started elsewhere. Try again.")
	}
	if refusal := params.Get("error"); refusal != "" {
		return failed(strings.TrimSpace(refusal + ": " + params.Get("error_description")))
	}
	account, err := a.emailStore().Account(r.Context(), accountID)
	if err != nil || account == nil {
		return failed("The email account is gone.")
	}
	token, err := a.SignIns.Config(*account, a.emailRedirectURL(r)).Exchange(r.Context(), params.Get("code"))
	if err != nil {
		a.Log.Warn("email sign-in refused", "account", account.Name, "error", err)
		return failed("Microsoft or Google refused the sign-in: " + err.Error())
	}
	if token.RefreshToken == "" {
		return failed("The sign-in did not allow offline access, so MissionFlow could not keep it. Try again and accept every permission.")
	}
	connectedAs := email.SignedInAs(token)
	if err := a.emailStore().SaveSignIn(r.Context(), account.ID, token.RefreshToken, connectedAs); err != nil {
		return failed(err.Error())
	}
	a.Audit(r, store.AuditEmailSignedIn, AuditOptions{Target: "emailAccount", TargetID: account.ID,
		Detail: map[string]any{"name": account.Name, "connectedAs": connectedAs}})
	return back(url.Values{"connected": {account.ID}})
}

// emailMessageView is a message with the name of the account it went from.
type emailMessageView struct {
	email.Message
	AccountName string `json:"accountName,omitempty"`
	// HTML is a markdown body as it was sent, made safe, for showing it.
	HTML string `json:"html,omitempty"`
}

func (a *App) adminEmailMessages(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminEmail, meta.AdminOversight); err != nil {
		return nil, err
	}
	query := r.URL.Query()
	var status email.Status
	if s := query.Get("status"); s != "" {
		if err := status.UnmarshalJSON([]byte(strconv.Quote(s))); err != nil {
			return nil, api.Fail(http.StatusBadRequest, "Unknown status "+s)
		}
	}
	offset, _ := strconv.Atoi(query.Get("offset"))
	const pageSize = 50
	messages, err := a.outbox().Recent(r.Context(), status, pageSize+1, max(offset, 0))
	if err != nil {
		return nil, err
	}
	views, err := a.emailMessageViews(r.Context(), messages[:min(len(messages), pageSize)])
	if err != nil {
		return nil, err
	}
	return map[string]any{"messages": views, "more": len(messages) > pageSize}, nil
}

func (a *App) emailMessageViews(ctx context.Context, messages []email.Message) ([]emailMessageView, error) {
	accounts, err := a.emailStore().Accounts(ctx)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, account := range accounts {
		names[account.ID] = account.Name
	}
	views := make([]emailMessageView, len(messages))
	for i, m := range messages {
		views[i].Message = m
		if m.BodyFormat == email.Markdown {
			views[i].HTML = email.RenderMarkdown(m.Body)
		}
		if m.AccountID != nil {
			views[i].AccountName = names[*m.AccountID]
		}
	}
	return views, nil
}

func (a *App) retryEmailMessage(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminEmail); err != nil {
		return nil, err
	}
	if m, err := a.outbox().Message(r.Context(), r.PathValue("id")); err != nil || m == nil {
		if err == nil {
			err = api.Fail(http.StatusNotFound, "No such email")
		}
		return nil, err
	}
	err := a.outbox().Retry(r.Context(), r.PathValue("id"))
	if err == email.ErrNotFailed {
		return nil, api.Fail(http.StatusConflict, "Only a failed email can be sent again")
	}
	if err != nil {
		return nil, err
	}
	a.DB.AfterCommit(func(*db.DB) { a.Email.Wake() })
	m, err := a.outbox().Message(r.Context(), r.PathValue("id"))
	return m, err
}
