package app

import (
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
)

// Email written from a record: the accounts a person may send from, and the
// messages sent about each record.
func (a *App) recordEmailRoutes(router *api.Router) {
	router.Handle("GET /api/email/accounts", a.myEmailAccounts)
	router.Handle("GET /api/records/{object}/{id}/emails", a.recordEmails)
	router.Handle("POST /api/records/{object}/{id}/emails", a.sendRecordEmail)
}

// senderAccount is an account as a sender picks it: no settings.
type senderAccount struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	FromAddress string `json:"fromAddress"`
	FromName    string `json:"fromName,omitempty"`
}

// sendableAccounts are the switched-on, set-up accounts the caller's
// profile may send from.
func (a *App) sendableAccounts(r *http.Request, caller *auth.Context) ([]email.Account, error) {
	accounts, err := a.emailStore().Accounts(r.Context())
	var usable []email.Account
	for _, account := range accounts {
		if account.IsActive && account.IsReady() && account.MayUse(caller.IsAdmin, caller.ProfileID) {
			usable = append(usable, account)
		}
	}
	return usable, err
}

func (a *App) myEmailAccounts(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	accounts, err := a.sendableAccounts(r, caller)
	list := make([]senderAccount, len(accounts))
	for i, account := range accounts {
		list[i] = senderAccount{ID: account.ID, Name: account.Name, FromAddress: account.FromAddress, FromName: account.FromName}
	}
	return list, err
}

// recordEmails is what was sent about a record, to anyone who can read it.
func (a *App) recordEmails(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	if _, err := service.Get(r.Context(), schema, r.PathValue("id")); err != nil {
		return nil, err
	}
	messages, err := a.outbox().ForRecord(r.Context(), schema.APIName, r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	return a.emailMessageViews(r.Context(), messages), nil
}

// sendRecordEmail queues a message written from a record, from an account
// the caller's profile may use.
func (a *App) sendRecordEmail(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	record, err := service.Get(r.Context(), schema, r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	var input struct {
		AccountID string `json:"accountId"`
		To        string `json:"to"`
		Subject   string `json:"subject"`
		Body      string `json:"body"`
	}
	if err := api.DecodeRequired(r, &input, "accountId", "to", "subject", "body"); err != nil {
		return nil, err
	}
	caller := service.Caller
	account, err := a.emailStore().Account(r.Context(), input.AccountID)
	if err != nil {
		return nil, err
	}
	if account == nil || !account.MayUse(caller.IsAdmin, caller.ProfileID) {
		return nil, api.Fail(http.StatusForbidden, "You cannot send from that email account")
	}
	if !account.IsActive || !account.IsReady() {
		return nil, api.Fail(http.StatusBadRequest, "That email account is switched off or not set up")
	}
	to, subject := strings.TrimSpace(input.To), strings.TrimSpace(input.Subject)
	if err := email.CheckMessage(to, subject, input.Body); err != nil {
		return nil, err
	}
	m := email.Message{AccountID: &account.ID, FromAddress: account.FromAddress, ToAddress: to, Subject: subject,
		Body: input.Body, ObjectAPIName: &schema.APIName, RecordID: &record.ID, CreatedBy: &caller.UserID}
	if err := a.queueEmail(r.Context(), &m); err != nil {
		return nil, err
	}
	return emailMessageView{Message: m, AccountName: account.Name}, nil
}
