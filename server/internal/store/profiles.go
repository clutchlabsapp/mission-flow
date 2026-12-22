package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// Profile is a named permission set that users are given.
type Profile struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description *string            `json:"description,omitempty"`
	Permissions meta.PermissionSet `json:"permissions"`
	// RequireMFA makes the profile's people use two-step sign-in. On a profile
	// with an admin permission type it follows the Admin profile's.
	RequireMFA bool `json:"requireMfa"`
	// Builtin is BuiltinAdmin for the Admin profile, which cannot be deleted
	// or renamed; "" for the rest.
	Builtin   string `json:"builtin,omitempty"`
	UserCount int    `json:"userCount"`
}

const profileQuery = `SELECT p.id, p.name, p.description, p.permissions, p.require_mfa, ` + adminRequiresMFA + `, COALESCE(p.builtin, ''),
	(SELECT COUNT(*) FROM users u WHERE u.profile_id = p.id) FROM profiles p `

// adminRequiresMFA is the Admin profile's two-step sign-in setting, which
// covers every profile holding an admin permission type.
const adminRequiresMFA = `COALESCE((SELECT require_mfa FROM profiles WHERE builtin = '` + BuiltinAdmin + `'), FALSE)`

// AdminRequiresMFA is that setting, for a profile not saved yet.
func AdminRequiresMFA(ctx context.Context, d *db.DB) (bool, error) {
	var required bool
	err := d.Read.QueryRowContext(ctx, `SELECT `+adminRequiresMFA).Scan(&required)
	return required, err
}

// BuiltinAdmin marks the Admin profile. Being on it is what makes someone an
// administrator.
const BuiltinAdmin = "admin"

// IsAdmin is the Admin profile.
func (p *Profile) IsAdmin() bool { return p.Builtin == BuiltinAdmin }

// AdminProfileID is the Admin profile's id.
func AdminProfileID(ctx context.Context, d *db.DB) (string, error) {
	var id db.NullID
	err := d.Read.QueryRowContext(ctx, `SELECT id FROM profiles WHERE builtin = $1`, BuiltinAdmin).Scan(&id)
	return id.ID, err
}

// Profiles is every profile, by name, with how many users have each.
func Profiles(ctx context.Context, d *db.DB) ([]Profile, error) {
	rows, err := d.Read.QueryContext(ctx, profileQuery+`ORDER BY p.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Profile{}
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *p)
	}
	return list, rows.Err()
}

// ProfileByID finds a profile. Nil if none.
func ProfileByID(ctx context.Context, d *db.DB, id string) (*Profile, error) {
	if !db.ValidID(id) {
		return nil, nil
	}
	p, err := scanProfile(d.Read.QueryRowContext(ctx, profileQuery+`WHERE p.id = $1`, d.ID(id)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func scanProfile(row interface{ Scan(...any) error }) (*Profile, error) {
	var p Profile
	var id db.NullID
	var description sql.NullString
	var permissions []byte
	var adminMFA bool
	if err := row.Scan(&id, &p.Name, &description, &permissions, &p.RequireMFA, &adminMFA, &p.Builtin, &p.UserCount); err != nil {
		return nil, err
	}
	p.ID = id.ID
	if description.Valid {
		p.Description = &description.String
	}
	if err := json.Unmarshal(permissions, &p.Permissions); err != nil {
		return nil, err
	}
	if p.IsAdmin() {
		p.Permissions.AdminTypes = meta.AdminTypes()
	} else if p.Permissions.HoldsAdmin() {
		p.RequireMFA = adminMFA
	}
	return &p, nil
}

// ErrProfileNameTaken is a second profile with a name already in use.
var ErrProfileNameTaken = errors.New("a profile with that name already exists")

// SaveProfile creates a profile, when it has no id, or replaces one.
func SaveProfile(ctx context.Context, d *db.DB, p *Profile) error {
	var clash int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM profiles WHERE name = $1 AND id <> $2`,
		p.Name, d.ID(orNilID(p.ID))).Scan(&clash); err != nil {
		return err
	}
	if clash > 0 {
		return ErrProfileNameTaken
	}
	encoded := must.Get(json.Marshal(p.Permissions))
	now := d.Time(time.Now())
	if p.ID == "" {
		p.ID = db.NewID()
		_, err := d.Write.ExecContext(ctx, `INSERT INTO profiles (id, name, description, permissions, require_mfa, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $6)`, d.ID(p.ID), p.Name, p.Description, string(encoded), p.RequireMFA, now)
		return err
	}
	_, err := d.Write.ExecContext(ctx, `UPDATE profiles SET name = $1, description = $2, permissions = $3, require_mfa = $4, updated_at = $5
		WHERE id = $6`, p.Name, p.Description, string(encoded), p.RequireMFA, now, d.ID(p.ID))
	return err
}

// DeleteProfile removes a profile no user has. The Admin profile is never
// removed.
func DeleteProfile(ctx context.Context, d *db.DB, id string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM profiles WHERE id = $1 AND builtin IS NULL`, d.ID(id))
	return err
}

func orNilID(id string) string {
	if id == "" {
		return "00000000-0000-0000-0000-000000000000"
	}
	return id
}
