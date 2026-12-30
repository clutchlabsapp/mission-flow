package app

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Email written from a record: who a person may send as, the people they
// may send to, how the words will look, and the messages sent about each
// record.
func (a *App) recordEmailRoutes(router *api.Router) {
	router.Handle("GET /api/email/accounts", a.myEmailAccounts)
	router.Handle("GET /api/email/from", a.myFromChoices)
	router.Handle("GET /api/email/recipients", a.emailRecipients)
	router.Handle("POST /api/email/preview", a.previewEmail)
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

// fromChoice is one From a person may pick: an address on the list, or
// themselves through an account that may send as them. ID says which, as
// "address:<id>" or "me:<account id>".
type fromChoice struct {
	ID      string `json:"id"`
	Address string `json:"address"`
	Name    string `json:"name,omitempty"`
	// Via is the account that sends it, for telling two of oneself apart.
	Via  string `json:"via"`
	Self bool   `json:"self,omitempty"`
	// account and from are what the message is sent through and as.
	account *email.Account
}

// fromChoices is every From the caller may pick, the listed addresses
// first, in order.
func (a *App) fromChoices(r *http.Request, caller *auth.Context) ([]fromChoice, error) {
	ctx := r.Context()
	emails := a.emailStore()
	accounts, err := emails.Accounts(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[string]*email.Account{}
	for i := range accounts {
		if accounts[i].IsActive && accounts[i].IsReady() {
			byID[accounts[i].ID] = &accounts[i]
		}
	}
	addresses, err := emails.Addresses(ctx)
	if err != nil {
		return nil, err
	}
	choices := []fromChoice{}
	for _, address := range addresses {
		account := byID[address.AccountID]
		if account == nil || !address.MayUse(caller.IsAdmin, caller.ProfileID) {
			continue
		}
		choices = append(choices, fromChoice{ID: "address:" + address.ID, Address: address.Address, Name: address.Name,
			Via: account.Name, account: account})
	}
	me, err := store.UserByID(ctx, a.DB, caller.UserID)
	if err != nil || me == nil || !email.IsAddress(me.Email) {
		return choices, err
	}
	for i := range accounts {
		account := byID[accounts[i].ID]
		if account != nil && account.MaySendAsUser(caller.IsAdmin, caller.ProfileID) {
			choices = append(choices, fromChoice{ID: "me:" + account.ID, Address: me.Email, Name: me.Name, Via: account.Name,
				Self: true, account: account})
		}
	}
	return choices, nil
}

func (a *App) myFromChoices(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	return a.fromChoices(r, caller)
}

// recipient is a person's address to offer in To, Cc and Bcc.
type recipient struct {
	PersonID string `json:"personId"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	// Field is which of the person's email fields it is, such as
	// Alternate Email, for someone with two.
	Field string `json:"field"`
}

// maxRecipientMatches is how many people one search offers.
const maxRecipientMatches = 8

// emailRecipients is the people matching what someone has typed, by name
// or by any of their email addresses, each address they can see once.
func (a *App) emailRecipients(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	term := strings.TrimSpace(r.URL.Query().Get("q"))
	found := []recipient{}
	if len([]rune(term)) < 2 {
		return found, nil
	}
	service := a.newRecordService(caller)
	schemas, err := service.Schemas(r.Context())
	if err != nil {
		return nil, err
	}
	person, ok := schemas[personObject]
	if !ok || !caller.Object(personObject).Read {
		return found, nil
	}
	var fields []meta.FieldDef
	for _, field := range person.Fields {
		if field.Type == meta.TypeEmail && !field.Encrypted && caller.FieldAccess(personObject, field.APIName) != meta.FieldHidden {
			fields = append(fields, field)
		}
	}
	if len(fields) == 0 {
		return found, nil
	}
	// A list's search looks at the name when it is stored, and otherwise at
	// every field it can, addresses included, as the search at the top does.
	// One looking at the name only is widened to the addresses. The service
	// leaves out any field the caller cannot see.
	var look []string
	if name, ok := person.Field(person.NameField); ok && name.Searchable() {
		look = []string{name.APIName}
		for _, field := range fields {
			look = append(look, field.APIName)
		}
	}
	page, err := service.List(r.Context(), person, records.ListQuery{Search: term, SearchFields: look, PageSize: maxRecipientMatches})
	if err != nil {
		return nil, err
	}
	for _, record := range page.Records {
		name := meta.DisplayString(record.Data[person.NameField])
		for _, field := range fields {
			address, _ := record.Data[field.APIName].(string)
			if address = strings.TrimSpace(address); email.IsAddress(address) {
				found = append(found, recipient{PersonID: record.ID, Name: name, Address: address, Field: field.Label})
			}
		}
	}
	return found, nil
}

// previewEmail is a message's words as the HTML they will be sent as.
func (a *App) previewEmail(r *http.Request) (any, error) {
	if _, err := auth.Require(r); err != nil {
		return nil, err
	}
	var input struct {
		Body string `json:"body"`
	}
	if err := api.DecodeRequired(r, &input, "body"); err != nil {
		return nil, err
	}
	if len(input.Body) > email.MaxBody {
		return nil, api.Fail(http.StatusBadRequest, "The message is too long")
	}
	return map[string]string{"html": email.RenderMarkdown(input.Body)}, nil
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
	return a.emailMessageViews(r.Context(), messages)
}

// addressList is one address or a list of them: To was once only one.
type addressList []string

func (l *addressList) UnmarshalJSON(data []byte) error {
	var one string
	if json.Unmarshal(data, &one) == nil {
		*l = email.SplitAddresses(one)
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return err
	}
	*l = nil
	for _, address := range many {
		if address = strings.TrimSpace(address); address != "" {
			*l = append(*l, address)
		}
	}
	return nil
}

// sendRecordEmail queues a message written from a record, from a From the
// caller may pick, or an account their profile may use.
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
		// From is a fromChoice's id. AccountID, from before there were
		// choices, sends as the account's own address.
		From      string           `json:"from"`
		AccountID string           `json:"accountId"`
		To        addressList      `json:"to"`
		Cc        addressList      `json:"cc"`
		Bcc       addressList      `json:"bcc"`
		Subject   string           `json:"subject"`
		Body      string           `json:"body"`
		Format    email.BodyFormat `json:"format"`
	}
	if err := api.DecodeRequired(r, &input, "to", "subject", "body"); err != nil {
		return nil, err
	}
	if input.Format != "" && input.Format != email.Markdown {
		return nil, api.Fail(http.StatusBadRequest, "The format can only be markdown, or left out for plain text")
	}
	caller := service.Caller
	var account *email.Account
	var fromAddress, fromName string
	switch {
	case input.From != "":
		choices, err := a.fromChoices(r, caller)
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(choices, func(c fromChoice) bool { return c.ID == input.From })
		if i < 0 {
			return nil, api.Fail(http.StatusForbidden, "You cannot send from that address")
		}
		account, fromAddress, fromName = choices[i].account, choices[i].Address, choices[i].Name
	case input.AccountID != "":
		if account, err = a.emailStore().Account(r.Context(), input.AccountID); err != nil {
			return nil, err
		}
		if account == nil || !account.MayUse(caller.IsAdmin, caller.ProfileID) {
			return nil, api.Fail(http.StatusForbidden, "You cannot send from that email account")
		}
		if !account.IsActive || !account.IsReady() {
			return nil, api.Fail(http.StatusBadRequest, "That email account is switched off or not set up")
		}
		fromAddress = account.FromAddress
	default:
		return nil, api.Fail(http.StatusBadRequest, "Choose who the email is from")
	}
	subject := strings.TrimSpace(input.Subject)
	if err := email.CheckMessageTo(input.To, input.Cc, input.Bcc, subject, input.Body); err != nil {
		return nil, err
	}
	m := email.Message{AccountID: &account.ID, FromAddress: fromAddress, FromName: fromName,
		ToAddress: email.JoinAddresses(input.To), Cc: input.Cc, Bcc: input.Bcc, Subject: subject, Body: input.Body,
		BodyFormat: input.Format, ObjectAPIName: &schema.APIName, RecordID: &record.ID, CreatedBy: &caller.UserID}
	if err := a.queueEmail(r.Context(), &m); err != nil {
		return nil, err
	}
	return emailMessageView{Message: m, AccountName: account.Name}, nil
}
