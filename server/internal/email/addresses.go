package email

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// Address is a From people can pick when they write an email, such as
// support@, sent through an account whose mailbox may send as it. Which
// addresses an account may send as is the provider's to allow: Microsoft
// 365's Send As permission, Gmail's "Send mail as" aliases, a domain or
// address verified with SES or SendGrid.
type Address struct {
	ID        string `json:"id"`
	Address   string `json:"address"`
	Name      string `json:"name"`
	AccountID string `json:"accountId"`
	// AllowedProfiles may send from the address; administrators always may.
	AllowedProfiles []string   `json:"allowedProfiles"`
	IsActive        bool       `json:"isActive"`
	CreatedBy       *string    `json:"createdBy,omitempty"`
	CreatedAt       *time.Time `json:"createdAt,omitempty"`
	UpdatedAt       *time.Time `json:"updatedAt,omitempty"`
}

// MayUse is true when a user with this profile may send from the address.
func (a Address) MayUse(isAdmin bool, profileID *string) bool {
	if !a.IsActive {
		return false
	}
	return isAdmin || profileID != nil && slices.Contains(a.AllowedProfiles, *profileID)
}

// Check is the first problem with an address an admin is saving, or nil.
func (a Address) Check() error {
	switch {
	case !IsAddress(a.Address):
		return api.Fail(400, "The from address is not an email address")
	case strings.ContainsAny(a.Name, "\r\n"):
		return api.Fail(400, "The from name must be one line")
	case !db.ValidID(a.AccountID):
		return api.Fail(400, "Choose the account that sends it")
	}
	return nil
}

const addressColumns = `id, address, name, account_id, allowed_profiles, is_active, created_by, created_at, updated_at`

func scanAddress(scan db.Scan) (Address, error) {
	var (
		a                Address
		id, account, by  db.NullID
		name             sql.NullString
		profiles         []byte
		created, updated db.NullTime
	)
	if err := scan(&id, &a.Address, &name, &account, &profiles, &a.IsActive, &by, &created, &updated); err != nil {
		return a, err
	}
	a.ID, a.Name, a.AccountID, a.CreatedBy, a.CreatedAt, a.UpdatedAt = id.ID, name.String, account.ID, by.Ptr(), created.Ptr(), updated.Ptr()
	return a, json.Unmarshal(profiles, &a.AllowedProfiles)
}

// Addresses is every address, in alphabetical order.
func (s Store) Addresses(ctx context.Context) ([]Address, error) {
	return db.List(ctx, s.DB.Read, scanAddress, `SELECT `+addressColumns+` FROM email_addresses ORDER BY address`)
}

// Address finds an address. Nil if none.
func (s Store) Address(ctx context.Context, id string) (*Address, error) {
	if !db.ValidID(id) {
		return nil, nil
	}
	return db.One(ctx, s.DB.Read, scanAddress, `SELECT `+addressColumns+` FROM email_addresses WHERE id = $1`, s.DB.ID(id))
}

// ErrAddressTaken is a second address the same as one already listed.
var ErrAddressTaken = api.Fail(409, "That from address is already listed")

// SaveAddress creates an address, when it has no id, or replaces one.
func (s Store) SaveAddress(ctx context.Context, a *Address) error {
	a.Address, a.Name = strings.TrimSpace(a.Address), strings.TrimSpace(a.Name)
	if err := a.Check(); err != nil {
		return err
	}
	account, err := s.Account(ctx, a.AccountID)
	if err != nil {
		return err
	}
	if account == nil {
		return api.Fail(400, "Choose the account that sends it")
	}
	var clash int
	if err := s.DB.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM email_addresses WHERE LOWER(address) = $1 AND id <> $2`,
		strings.ToLower(a.Address), s.DB.ID(orNil(a.ID))).Scan(&clash); err != nil {
		return err
	}
	if clash > 0 {
		return ErrAddressTaken
	}
	if a.AllowedProfiles == nil {
		a.AllowedProfiles = []string{}
	}
	profiles := string(must.Get(json.Marshal(a.AllowedProfiles)))
	now := time.Now()
	if a.ID == "" {
		a.ID, a.CreatedAt = db.NewID(), &now
		_, err = s.DB.Write.ExecContext(ctx, `INSERT INTO email_addresses (`+addressColumns+`)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)`,
			s.DB.ID(a.ID), a.Address, nullable(a.Name), s.DB.ID(a.AccountID), profiles, a.IsActive,
			s.DB.OptionalID(a.CreatedBy), s.DB.Time(now))
	} else {
		_, err = s.DB.Write.ExecContext(ctx, `UPDATE email_addresses SET address = $2, name = $3, account_id = $4,
			allowed_profiles = $5, is_active = $6, updated_at = $7 WHERE id = $1`,
			s.DB.ID(a.ID), a.Address, nullable(a.Name), s.DB.ID(a.AccountID), profiles, a.IsActive, s.DB.Time(now))
	}
	a.UpdatedAt = &now
	return err
}

// DeleteAddress takes an address off the list. Messages sent from it keep
// what they said.
func (s Store) DeleteAddress(ctx context.Context, id string) error {
	_, err := s.DB.Write.ExecContext(ctx, `DELETE FROM email_addresses WHERE id = $1`, s.DB.ID(id))
	return err
}
