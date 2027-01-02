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
	// PasswordExpiresAt is when a temporary password stops signing them in;
	// nil is a password they chose.
	PasswordExpiresAt *time.Time
	Name              string
	IsAdmin           bool
	IsActive          bool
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
	// SSOConnectionID and SSOSubject are the single sign-on provider this
	// person signs in with and its permanent id for them; empty for none.
	SSOConnectionID string
	SSOSubject      string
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
	// PasswordExpiresAt is set while their password is temporary.
	PasswordExpiresAt *time.Time `json:"passwordExpiresAt,omitempty"`
}

// HoldsAdmin is whether the user holds any admin permission type.
func (u *User) HoldsAdmin() bool { return u.IsAdmin || u.Permissions.HoldsAdmin() }

func (u *User) Public() PublicUser {
	return PublicUser{ID: u.ID, Email: u.Email, Name: u.Name, IsAdmin: u.IsAdmin, HoldsAdmin: u.HoldsAdmin(), IsActive: u.IsActive,
		ProfileID: u.ProfileID, ProfileName: u.ProfileName, MFAEnabled: u.MFAEnabled, MFARequired: u.MFARequired,
		Pronouns: u.Pronouns, NamePronunciation: u.NamePronunciation, Language: u.Language,
		PasswordExpiresAt: u.PasswordExpiresAt}
}

const userQuery = `SELECT u.id, u.email, u.password_hash, u.name, u.is_admin, u.is_active, u.kind, u.profile_id, p.name, p.permissions,
	u.mfa_enabled_at IS NOT NULL, COALESCE(p.require_mfa, FALSE), ` + adminRequiresMFA + `, COALESCE(u.pronouns, ''), COALESCE(u.name_pronunciation, ''), COALESCE(u.language, ''), u.password_expires_at,
	COALESCE(u.sso_connection_id, ''), COALESCE(u.sso_subject, '')
	FROM users u LEFT JOIN profiles p ON p.id = u.profile_id `

// UserByEmail finds a user by email, which is stored lowercase. Nil if none.
func UserByEmail(ctx context.Context, d *db.DB, email string) (*User, error) {
	return db.One(ctx, d.Read, scanUser, userQuery+`WHERE u.email = $1`, strings.ToLower(email))
}

// UserByID finds a user by id. Nil if none.
func UserByID(ctx context.Context, d *db.DB, id string) (*User, error) {
	if !db.ValidID(id) {
		return nil, nil
	}
	return db.One(ctx, d.Read, scanUser, userQuery+`WHERE u.id = $1`, d.ID(id))
}

func scanUser(scan db.Scan) (User, error) {
	var u User
	var id, profileID db.NullID
	var profileName sql.NullString
	var permissions []byte
	var adminMFA bool
	var passwordExpires db.NullTime
	err := scan(&id, &u.Email, &u.PasswordHash, &u.Name, &u.IsAdmin, &u.IsActive, &u.Kind, &profileID, &profileName, &permissions,
		&u.MFAEnabled, &u.MFARequired, &adminMFA, &u.Pronouns, &u.NamePronunciation, &u.Language, &passwordExpires,
		&u.SSOConnectionID, &u.SSOSubject)
	if err != nil {
		return u, err
	}
	u.ID = id.ID
	u.ProfileID = profileID.Ptr()
	if passwordExpires.Valid {
		u.PasswordExpiresAt = &passwordExpires.Time
	}
	if profileName.Valid {
		u.ProfileName = &profileName.String
	}
	u.Permissions = meta.PermissionSet{Objects: map[string]meta.ObjectPermission{}, Fields: map[string]meta.FieldAccess{}}
	if permissions != nil {
		if err := json.Unmarshal(permissions, &u.Permissions); err != nil {
			return u, err
		}
	}
	if u.IsAdmin {
		u.Permissions.AdminTypes = meta.AdminTypes()
	} else if u.Permissions.HoldsAdmin() {
		u.MFARequired = adminMFA
	}
	return u, nil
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
	return db.One(ctx, d.Read, scanSession, `SELECT id, user_id, expires_at FROM user_sessions WHERE token = $1`, sessionKey(token))
}

func scanSession(scan db.Scan) (Session, error) {
	var id, userID db.NullID
	var expires db.NullTime
	err := scan(&id, &userID, &expires)
	return Session{ID: id.ID, UserID: userID.ID, ExpiresAt: expires.Time}, err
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
	return db.List(ctx, d.Read, scanUser, userQuery+`WHERE u.kind = $1 ORDER BY u.email`, UserKindPerson)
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
		pronouns, name_pronunciation, password_expires_at)
		VALUES ($1, $2, $3, $4, `+adminFromProfile("$7")+`, $5, $6, $7, $8, $8, $9, $10, $11)`,
		d.ID(u.ID), u.Email, u.PasswordHash, u.Name, u.IsActive, u.Kind, d.OptionalID(u.ProfileID), now,
		nullIfEmpty(u.Pronouns), nullIfEmpty(u.NamePronunciation), optionalTime(d, u.PasswordExpiresAt))
	return err
}

// UpdateUser saves a user's name, pronouns, name pronunciation, active flag
// and profile. IsAdmin follows the profile, as for CreateUser. Not their
// password, which only SetPassword changes: saving a user read a moment ago
// must not put back the password they had then.
func UpdateUser(ctx context.Context, d *db.DB, u *User) error {
	_, err := d.Write.ExecContext(ctx, `UPDATE users SET name = $1, is_admin = `+adminFromProfile("$3")+`,
		is_active = $2, profile_id = $3, updated_at = $4, pronouns = $6, name_pronunciation = $7, language = $8 WHERE id = $5`,
		u.Name, u.IsActive, d.OptionalID(u.ProfileID), d.Time(time.Now()), d.ID(u.ID),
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

func optionalTime(d *db.DB, t *time.Time) any {
	if t == nil {
		return nil
	}
	return d.Time(*t)
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// UserBySSO is the person a single sign-on provider's id names, or nil.
func UserBySSO(ctx context.Context, d *db.DB, connectionID, subject string) (*User, error) {
	if connectionID == "" || subject == "" {
		return nil, nil
	}
	return db.One(ctx, d.Read, scanUser, userQuery+`WHERE u.sso_connection_id = $1 AND u.sso_subject = $2`, connectionID, subject)
}

// LinkSSO makes a person sign in with a single sign-on provider's id.
func LinkSSO(ctx context.Context, d *db.DB, userID, connectionID, subject string) error {
	_, err := d.Write.ExecContext(ctx, `UPDATE users SET sso_connection_id = $1, sso_subject = $2, updated_at = $3 WHERE id = $4`,
		connectionID, subject, d.Time(time.Now()), d.ID(userID))
	return err
}

// UnlinkSSO forgets every link to a provider, when it is removed or moved
// to another issuer, whose ids for people mean nothing here.
func UnlinkSSO(ctx context.Context, d *db.DB, connectionID string) error {
	_, err := d.Write.ExecContext(ctx, `UPDATE users SET sso_connection_id = NULL, sso_subject = NULL WHERE sso_connection_id = $1`,
		connectionID)
	return err
}

// SetUserEmail changes someone's email, lowercased. ErrEmailTaken when
// another person has it.
func SetUserEmail(ctx context.Context, d *db.DB, userID, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	existing, err := UserByEmail(ctx, d, email)
	if err != nil {
		return err
	}
	if existing != nil && existing.ID != userID {
		return ErrEmailTaken
	}
	_, err = d.Write.ExecContext(ctx, `UPDATE users SET email = $1, updated_at = $2 WHERE id = $3`, email, d.Time(time.Now()), d.ID(userID))
	return err
}
