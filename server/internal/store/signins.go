package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// SignIn is an account with an outside provider that a user signs in with,
// through a plugin that describes the provider.
type SignIn struct {
	PluginID string
	UserID   string
	// Issuer is the provider, and Subject its permanent id for the person.
	Issuer, Subject string
	// Account is what they are called there, for them to recognize it.
	Account   string
	CreatedAt time.Time
}

// ErrSignInTaken is an outside account another user already signs in with.
var ErrSignInTaken = errors.New("another user signs in with that account")

const signInColumns = `plugin_id, user_id, issuer, subject, account, created_at`

func scanSignIn(scan db.Scan) (SignIn, error) {
	var s SignIn
	var user db.NullID
	var account sql.NullString
	var created db.NullTime
	err := scan(&s.PluginID, &user, &s.Issuer, &s.Subject, &account, &created)
	s.UserID, s.Account, s.CreatedAt = user.ID, account.String, created.Time
	return s, err
}

// FindSignIn is who an outside account belongs to. Nil if nobody.
func FindSignIn(ctx context.Context, d *db.DB, pluginID, issuer, subject string) (*SignIn, error) {
	return db.One(ctx, d.Read, scanSignIn, `SELECT `+signInColumns+` FROM user_sign_ins
		WHERE plugin_id = $1 AND issuer = $2 AND subject = $3`, pluginID, issuer, subject)
}

// SignIns are the outside accounts a user signs in with.
func SignIns(ctx context.Context, d *db.DB, userID string) ([]SignIn, error) {
	return db.List(ctx, d.Read, scanSignIn, `SELECT `+signInColumns+` FROM user_sign_ins WHERE user_id = $1 ORDER BY plugin_id`, d.ID(userID))
}

// SaveSignIn lets a user sign in with an outside account, in place of any
// they had through the same plugin.
func SaveSignIn(ctx context.Context, d *db.DB, s SignIn) error {
	return d.InTx(ctx, func(d *db.DB) error {
		if err := DeleteSignIn(ctx, d, s.PluginID, s.UserID); err != nil {
			return err
		}
		result, err := d.Write.ExecContext(ctx, `INSERT INTO user_sign_ins (id, `+signInColumns+`)
			VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT (plugin_id, issuer, subject) DO NOTHING`,
			d.ID(db.NewID()), s.PluginID, d.ID(s.UserID), s.Issuer, s.Subject, nullIfEmpty(s.Account), d.Time(time.Now()))
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n == 1 {
			return err
		}
		return ErrSignInTaken
	})
}

// DeleteSignIn stops a user signing in through a plugin.
func DeleteSignIn(ctx context.Context, d *db.DB, pluginID, userID string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM user_sign_ins WHERE plugin_id = $1 AND user_id = $2`, pluginID, d.ID(userID))
	return err
}

// SignInSettings is what an administrator chose for a plugin's sign-in.
type SignInSettings struct {
	// CreateUsers makes an account for someone who has none.
	CreateUsers bool   `json:"createUsers"`
	ProfileID   string `json:"profileId"`
	// Issuer and Organization are who CreateUsers was turned on for. If the
	// plugin or its connection comes to name another, it no longer holds.
	Issuer       string `json:"issuer"`
	Organization string `json:"organization"`
}

func signInSetting(pluginID string) string { return "signIn." + pluginID }

// SignInSettingsFor is what was chosen for a plugin; nothing, until then.
func SignInSettingsFor(ctx context.Context, d *db.DB, pluginID string) (SignInSettings, error) {
	var s SignInSettings
	_, _, _, err := Setting(ctx, d, signInSetting(pluginID), &s)
	return s, err
}

// SaveSignInSettings changes them.
func SaveSignInSettings(ctx context.Context, d *db.DB, pluginID string, s SignInSettings) error {
	return SaveSetting(ctx, d.Write, d, signInSetting(pluginID), s, nil, time.Now())
}

// DeleteSignInSettings forgets what was chosen for a plugin.
func DeleteSignInSettings(ctx context.Context, d *db.DB, pluginID string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM settings WHERE name = $1`, signInSetting(pluginID))
	return err
}
