package app

import (
	"net/http"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// The From addresses people pick when they write an email, each sent
// through an account, for administrators.

func (a *App) adminEmailAddresses(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminEmail, meta.AdminOversight); err != nil {
		return nil, err
	}
	list, err := a.emailStore().Addresses(r.Context())
	if list == nil {
		list = []email.Address{}
	}
	return list, err
}

// emailAddressInput is a create or a full update.
type emailAddressInput struct {
	Address         string   `json:"address"`
	Name            string   `json:"name"`
	AccountID       string   `json:"accountId"`
	AllowedProfiles []string `json:"allowedProfiles"`
	IsActive        *bool    `json:"isActive"`
}

func (a *App) applyEmailAddress(r *http.Request, address *email.Address) error {
	var input emailAddressInput
	if err := api.DecodeRequired(r, &input, "address", "accountId"); err != nil {
		return err
	}
	profiles, err := a.knownProfiles(r.Context(), input.AllowedProfiles)
	if err != nil {
		return err
	}
	address.Address, address.Name, address.AccountID, address.AllowedProfiles = input.Address, input.Name, input.AccountID, profiles
	if input.IsActive != nil {
		address.IsActive = *input.IsActive
	}
	return a.emailStore().SaveAddress(r.Context(), address)
}

func (a *App) createEmailAddress(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminEmail)
	if err != nil {
		return nil, err
	}
	address := email.Address{IsActive: true, CreatedBy: &caller.UserID}
	if err := a.applyEmailAddress(r, &address); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditEmailAddressCreated, AuditOptions{Target: "emailAddress", TargetID: address.ID,
		Detail: map[string]any{"address": address.Address, "account": address.AccountID}})
	return address, nil
}

func (a *App) findEmailAddress(r *http.Request) (*email.Address, error) {
	if _, err := auth.RequireType(r, meta.AdminEmail); err != nil {
		return nil, err
	}
	address, err := a.emailStore().Address(r.Context(), r.PathValue("id"))
	if err == nil && address == nil {
		err = api.Fail(http.StatusNotFound, "No such from address")
	}
	return address, err
}

func (a *App) updateEmailAddress(r *http.Request) (any, error) {
	address, err := a.findEmailAddress(r)
	if err != nil {
		return nil, err
	}
	if err := a.applyEmailAddress(r, address); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditEmailAddressUpdated, AuditOptions{Target: "emailAddress", TargetID: address.ID,
		Detail: map[string]any{"address": address.Address, "account": address.AccountID, "active": address.IsActive}})
	return address, nil
}

func (a *App) deleteEmailAddress(r *http.Request) (any, error) {
	address, err := a.findEmailAddress(r)
	if err != nil {
		return nil, err
	}
	if err := a.emailStore().DeleteAddress(r.Context(), address.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditEmailAddressDeleted, AuditOptions{Target: "emailAddress", TargetID: address.ID,
		Detail: map[string]any{"address": address.Address}})
	return map[string]bool{"deleted": true}, nil
}
