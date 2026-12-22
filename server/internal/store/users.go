// Package store reads and writes the server's own tables: users, sessions,
// tokens, the audit log and the rest that are not records.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// User is a user with their profile's name and permissions.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	Name         string
	IsAdmin      bool
	IsActive     bool
	// Kind is UserKindPerson, or UserKindPlugin for the user a plugin acts as.
	Kind        string
	ProfileID   *string
	ProfileName *string
	Permissions meta.PermissionSet
	// MFAEnabled is two-step sign-in set up; MFARequired is the profile
	// asking for it, or the Admin profile for anyone holding an admin
	// permission type.
	MFAEnabled  bool
	MFARequired bool
	// Pronouns and NamePronunciation are what the person says about
	// themselves; empty is not said.
	Pronouns          string
	NamePronunciation string
	// Language is which language this person asked the interface to be in.
	// Empty is not choosing, which leaves it to their browser.
	Language string
}

// PublicUser is a user as the API shows one: never the password hash.
type PublicUser struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	IsAdmin bool   `json:"isAdmin"`
	// HoldsAdmin is any admin permission type: only someone who can edit
	// profiles may change this person.
	HoldsAdmin        bool    `json:"holdsAdmin,omitempty"`
	IsActive          bool    `json:"isActive"`
	ProfileID         *string `json:"profileID,omitempty"`
	ProfileName       *string `json:"profileName,omitempty"`
	MFAEnabled        bool    `json:"mfaEnabled"`
	MFARequired       bool    `json:"mfaRequired"`
	Pronouns          string  `json:"pronouns"`
	NamePronunciation string  `json:"namePronunciation"`
	Language          string  `json:"language,omitempty"`
}

// HoldsAdmin is whether the user holds any admin permission type.
func (u *User) HoldsAdmin() bool { return u.IsAdmin || u.Permissions.HoldsAdmin() }

func (u *User) Public() PublicUser {
	return PublicUser{ID: u.ID, Email: u.Email, Name: u.Name, IsAdmin: u.IsAdmin, HoldsAdmin: u.HoldsAdmin(), IsActive: u.IsActive,
		ProfileID: u.ProfileID, ProfileName: u.ProfileName, MFAEnabled: u.MFAEnabled, MFARequired: u.MFARequired,
		Pronouns: u.Pronouns, NamePronunciation: u.NamePronunciation, Language: u.Language}
}

const userQuery = `SELECT u.id, u.email, u.password_hash, u.name, u.is_admin, u.is_active, u.kind, u.profile_id, p.name, p.permissions,
	u.mfa_enabled_at IS NOT NULL, COALESCE(p.require_mfa, FALSE), ` + adminRequiresMFA + `, COALESCE(u.pronouns, ''), COALESCE(u.name_pronunciation, ''), COALESCE(u.language, '')
	FROM users u LEFT JOIN profiles p ON p.id = u.profile_id `

// UserByEmail finds a user by email, which is stored lowercase. Nil if none.
func UserByEmail(ctx context.Context, d *db.DB, email string) (*User, error) {
	return scanUser(d.Read.QueryRowContext(ctx, userQuery+`WHERE u.email = $1`, strings.ToLower(email)))
}

// UserByID finds a user by id. Nil if none.
func UserByID(ctx context.Context, d *db.DB, id string) (*User, error) {
	if !db.ValidID(id) {
		return nil, nil
	}
	return scanUser(d.Read.QueryRowContext(ctx, userQuery+`WHERE u.id = $1`, d.ID(id)))
}

func scanUser(row interface{ Scan(...any) error }) (*User, error) {
	var u User
	var id, profileID db.NullID
	var profileName sql.NullString
	var permissions []byte
	var adminMFA bool
	err := row.Scan(&id, &u.Email, &u.PasswordHash, &u.Name, &u.IsAdmin, &u.IsActive, &u.Kind, &profileID, &profileName, &permissions,
		&u.MFAEnabled, &u.MFARequired, &adminMFA, &u.Pronouns, &u.NamePronunciation, &u.Language)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.ID = id.ID
	u.ProfileID = profileID.Ptr()
	if profileName.Valid {
		u.ProfileName = &profileName.String
	}
	u.Permissions = meta.PermissionSet{Objects: map[string]meta.ObjectPermission{}, Fields: map[string]meta.FieldAccess{}}
	if permissions != nil {
		if err := json.Unmarshal(permissions, &u.Permissions); err != nil {
			return nil, err
		}
	}
	if u.IsAdmin {
		u.Permissions.AdminTypes = meta.AdminTypes()
	} else if u.Permissions.HoldsAdmin() {
		u.MFARequired = adminMFA
	}
	return &u, nil
}

// Session is a browser session: the cookie holds only its token.
type Session struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
}

// sessionKey is what is stored for a session's cookie token: its SHA-256,
// as for API tokens, so a copy of the database holds no session anyone can
// sign in with.
func sessionKey(token string) string { return auth.HashAPIToken(token) }

// CreateSession stores a new session for a user.
func CreateSession(ctx context.Context, d *db.DB, token, userID string, expires time.Time) error {
	_, err := d.Write.ExecContext(ctx,
		`INSERT INTO user_sessions (id, token, user_id, expires_at, created_at) VALUES ($1, $2, $3, $4, $5)`,
		db.NewID(), sessionKey(token), d.ID(userID), d.Time(expires), d.Time(time.Now()))
	return err
}

// SessionByToken finds a session by its cookie token. Nil if none.
func SessionByToken(ctx context.Context, d *db.DB, token string) (*Session, error) {
	var s Session
	var id, userID db.NullID
	var expires db.NullTime
	err := d.Read.QueryRowContext(ctx, `SELECT id, user_id, expires_at FROM user_sessions WHERE token = $1`, sessionKey(token)).
		Scan(&id, &userID, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.ID, s.UserID, s.ExpiresAt = id.ID, userID.ID, expires.Time
	return &s, nil
}

// DeleteSession signs a session out.
func DeleteSession(ctx context.Context, d *db.DB, token string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM user_sessions WHERE token = $1`, sessionKey(token))
	return err
}

// DeleteExpiredSessions removes sessions past their expiry. Nothing else
// does, so they would pile up for every user who stops coming back.
func DeleteExpiredSessions(ctx context.Context, d *db.DB) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM user_sessions WHERE expires_at < $1`, d.Time(time.Now()))
	return err
}

// DeleteAllSessions signs everyone out.
func DeleteAllSessions(ctx context.Context, d *db.DB) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM user_sessions`)
	return err
}

// The kinds of user. A plugin's user exists only so its changes have an
// author: only the plugin installer makes one, and it can never sign in,
// hold a session or token, or be edited as a person.
const (
	UserKindPerson = "person"
	UserKindPlugin = "plugin"
)

// PluginUserDomain ends the address of each user a plugin acts as. It is
// reserved, so no person's address can take a plugin's, but it is not what
// marks a plugin user: Kind is.
const PluginUserDomain = "@plugins.mission-flow.invalid"

// IsPluginUser is a user a plugin acts as.
func (u *User) IsPluginUser() bool { return u.Kind == UserKindPlugin }

// Users is every user who can sign in or be made able to, by email: not the
// users plugins act as.
func Users(ctx context.Context, d *db.DB) ([]User, error) {
	rows, err := d.Read.QueryContext(ctx, userQuery+`WHERE u.kind = $1 ORDER BY u.email`, UserKindPerson)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return users, rows.Err()
}

// ErrEmailTaken is a second user with an email already in use.
var ErrEmailTaken = errors.New("a user with that email already exists")

// adminFromProfile is a user's is_admin, worked out from the profile id in
// the given parameter: administrators are exactly the people on the Admin
// profile.
func adminFromProfile(param string) string {
	return `COALESCE((SELECT builtin = '` + BuiltinAdmin + `' FROM profiles WHERE id = ` + param + `), FALSE)`
}

// CreateUser stores a new user, email lowercased, and gives it its id.
// IsAdmin follows the profile: the Admin profile makes an administrator.
// Pronouns start as the Person pronouns field's default unless given.
func CreateUser(ctx context.Context, d *db.DB, u *User) error {
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	existing, err := UserByEmail(ctx, d, u.Email)
	if err != nil {
		return err
	}
	if existing != nil {
		return ErrEmailTaken
	}
	if u.Pronouns == "" {
		if _, u.Pronouns, err = Pronouns(ctx, d); err != nil {
			return err
		}
	}
	u.ID = db.NewID()
	now := d.Time(time.Now())
	u.Kind = UserKindPerson
	_, err = d.Write.ExecContext(ctx, `INSERT INTO users (id, email, password_hash, name, is_admin, is_active, kind, profile_id, created_at, updated_at,
		pronouns, name_pronunciation)
		VALUES ($1, $2, $3, $4, `+adminFromProfile("$7")+`, $5, $6, $7, $8, $8, $9, $10)`,
		d.ID(u.ID), u.Email, u.PasswordHash, u.Name, u.IsActive, u.Kind, idArg(d, u.ProfileID), now,
		nullIfEmpty(u.Pronouns), nullIfEmpty(u.NamePronunciation))
	return err
}

// UpdateUser saves a user's name, pronouns, name pronunciation, password
// hash, active flag and profile.
// IsAdmin follows the profile, as for CreateUser.
func UpdateUser(ctx context.Context, d *db.DB, u *User) error {
	_, err := d.Write.ExecContext(ctx, `UPDATE users SET name = $1, password_hash = $2, is_admin = `+adminFromProfile("$4")+`,
		is_active = $3, profile_id = $4, updated_at = $5, pronouns = $7, name_pronunciation = $8, language = $9 WHERE id = $6`,
		u.Name, u.PasswordHash, u.IsActive, idArg(d, u.ProfileID), d.Time(time.Now()), d.ID(u.ID),
		nullIfEmpty(u.Pronouns), nullIfEmpty(u.NamePronunciation), nullIfEmpty(u.Language))
	return err
}

// OtherActiveAdmins is how many people besides this one are on the Admin
// profile and can sign in.
func OtherActiveAdmins(ctx context.Context, d *db.DB, userID string) (int, error) {
	var n int
	err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE kind = $1 AND is_admin = $2 AND is_active = $2 AND id <> $3`,
		UserKindPerson, true, d.ID(userID)).Scan(&n)
	return n, err
}

// DeleteUserSessions signs a user out everywhere.
func DeleteUserSessions(ctx context.Context, d *db.DB, userID string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM user_sessions WHERE user_id = $1`, d.ID(userID))
	return err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func idArg(d *db.DB, id *string) any {
	if id == nil {
		return nil
	}
	return d.ID(*id)
}
