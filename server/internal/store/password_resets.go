package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// PasswordReset is one request to reset a password by email.
type PasswordReset struct {
	ID        string
	UserID    string
	MessageID string
	// CodeHash and LinkHash are signatures of the emailed code and of the
	// link's secret; empty until the email is sent, and LinkHash for good
	// when it carries no link.
	CodeHash string
	LinkHash string
	// Language is the one the page that asked was in; empty is English.
	Language  string
	CreatedAt time.Time
}

// MaxResetTries is how many wrong codes one request takes.
const MaxResetTries = 5

const resetQuery = `SELECT id, user_id, message_id, code_hash, link_hash, language, created_at FROM password_resets `

func scanPasswordReset(scan db.Scan) (PasswordReset, error) {
	var r PasswordReset
	var id, user, message db.NullID
	var code, link, language sql.NullString
	var created db.NullTime
	err := scan(&id, &user, &message, &code, &link, &language, &created)
	r.ID, r.UserID, r.MessageID = id.ID, user.ID, message.ID
	r.CodeHash, r.LinkHash, r.Language, r.CreatedAt = code.String, link.String, language.String, created.Time
	return r, err
}

// changed is whether an update changed exactly one row.
func changed(result sql.Result, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// CreatePasswordReset stores a request, to be sent in the message given. It
// is false, and stores nothing, when the user has made limit requests since
// the time given. Call it in a transaction.
func CreatePasswordReset(ctx context.Context, d *db.DB, userID, messageID, language string, limit int, since time.Time) (bool, error) {
	// Holding the user's row makes requests at the same moment take turns,
	// so together they can't pass the limit.
	if _, err := d.Write.ExecContext(ctx, `UPDATE users SET updated_at = updated_at WHERE id = $1`, d.ID(userID)); err != nil {
		return false, err
	}
	var made int
	err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM password_resets WHERE user_id = $1 AND created_at > $2`,
		d.ID(userID), d.Time(since)).Scan(&made)
	if err != nil || made >= limit {
		return false, err
	}
	_, err = d.Write.ExecContext(ctx, `INSERT INTO password_resets (id, user_id, message_id, language, created_at) VALUES ($1, $2, $3, $4, $5)`,
		d.ID(db.NewID()), d.ID(userID), d.ID(messageID), nullIfEmpty(language), d.Time(time.Now()))
	return err == nil, err
}

// PasswordResetByMessage is the open request a message carries. Nil if none.
func PasswordResetByMessage(ctx context.Context, d *db.DB, messageID string) (*PasswordReset, error) {
	return db.One(ctx, d.Read, scanPasswordReset, resetQuery+`WHERE message_id = $1 AND closed_at IS NULL`, d.ID(messageID))
}

// ArmPasswordReset gives a request the code and link about to be sent, and
// closes the user's other requests that were sent, so only the newest code
// works. Wrong tries carry over: sending again must not allow more guesses.
// It is false when the request has been closed. Call it in a transaction.
func ArmPasswordReset(ctx context.Context, d *db.DB, r PasswordReset, expires time.Time) (bool, error) {
	armed, err := changed(d.Write.ExecContext(ctx, `UPDATE password_resets SET code_hash = $1, link_hash = $2, expires_at = $3
		WHERE id = $4 AND closed_at IS NULL`, r.CodeHash, nullIfEmpty(r.LinkHash), d.Time(expires), d.ID(r.ID)))
	if err != nil || !armed {
		return false, err
	}
	_, err = d.Write.ExecContext(ctx, `UPDATE password_resets SET closed_at = $1
		WHERE user_id = $2 AND id <> $3 AND closed_at IS NULL AND code_hash IS NOT NULL`,
		d.Time(time.Now()), d.ID(r.UserID), d.ID(r.ID))
	return err == nil, err
}

const resetWorks = ` AND code_hash IS NOT NULL AND closed_at IS NULL AND expires_at > `

// OpenPasswordReset is the request whose code works for a user now. Nil if
// none.
func OpenPasswordReset(ctx context.Context, d *db.DB, userID string, now time.Time) (*PasswordReset, error) {
	return db.One(ctx, d.Read, scanPasswordReset, resetQuery+`WHERE user_id = $1`+resetWorks+`$2 ORDER BY created_at DESC LIMIT 1`,
		d.ID(userID), d.Time(now))
}

// PasswordResetByLink is the request whose link works now. Nil if none.
func PasswordResetByLink(ctx context.Context, d *db.DB, linkHash string, now time.Time) (*PasswordReset, error) {
	return db.One(ctx, d.Read, scanPasswordReset, resetQuery+`WHERE link_hash = $1`+resetWorks+`$2`, linkHash, d.Time(now))
}

// CountResetTry counts a wrong code before it is known to be wrong, so
// guesses made at once can't pass the limit. It is false when there are no
// tries left.
func CountResetTry(ctx context.Context, d *db.DB, id string) (bool, error) {
	return changed(d.Write.ExecContext(ctx, `UPDATE password_resets SET wrong_tries = wrong_tries + 1
		WHERE id = $1 AND wrong_tries < $2 AND closed_at IS NULL`, d.ID(id), MaxResetTries))
}

// UncountResetTry gives back a try whose code was right.
func UncountResetTry(ctx context.Context, d *db.DB, id string) error {
	_, err := d.Write.ExecContext(ctx, `UPDATE password_resets SET wrong_tries = wrong_tries - 1 WHERE id = $1`, d.ID(id))
	return err
}

// ClosePasswordReset uses a request up. It is false when it already was:
// of two people using it at once, only one is told true.
func ClosePasswordReset(ctx context.Context, d *db.DB, id string) (bool, error) {
	return changed(d.Write.ExecContext(ctx, `UPDATE password_resets SET closed_at = $1 WHERE id = $2 AND closed_at IS NULL`,
		d.Time(time.Now()), d.ID(id)))
}

// DeleteOldPasswordResets removes requests made before a time.
func DeleteOldPasswordResets(ctx context.Context, d *db.DB, before time.Time) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM password_resets WHERE created_at < $1`, d.Time(before))
	return err
}

// TemporaryPasswordLife is how long a password that the person didn't choose
// themselves signs them in.
const TemporaryPasswordLife = 48 * time.Hour

// TemporaryPasswordEnds is when a temporary password given now stops working.
func TemporaryPasswordEnds() *time.Time {
	ends := time.Now().Add(TemporaryPasswordLife)
	return &ends
}

// SetPassword gives a user the password they chose, as a hash, and cancels
// every reset they had open. It and SetTemporaryPassword are the only ways a
// person's password changes.
func SetPassword(ctx context.Context, d *db.DB, userID, hash string) error {
	return setPassword(ctx, d, userID, hash, nil)
}

// SetTemporaryPassword is SetPassword for one that someone else chose, or
// the server made up: it stops working after TemporaryPasswordLife.
func SetTemporaryPassword(ctx context.Context, d *db.DB, userID, hash string) error {
	return setPassword(ctx, d, userID, hash, TemporaryPasswordEnds())
}

func setPassword(ctx context.Context, d *db.DB, userID, hash string, expires *time.Time) error {
	return d.InTx(ctx, func(d *db.DB) error {
		now := d.Time(time.Now())
		if _, err := d.Write.ExecContext(ctx, `UPDATE users SET password_hash = $1, updated_at = $2, password_expires_at = $4 WHERE id = $3`,
			hash, now, d.ID(userID), optionalTime(d, expires)); err != nil {
			return err
		}
		_, err := d.Write.ExecContext(ctx, `UPDATE password_resets SET closed_at = $1 WHERE user_id = $2 AND closed_at IS NULL`,
			now, d.ID(userID))
		return err
	})
}

// siteSetting names the setting that holds the site's address.
const siteSetting = "siteAddress"

// SiteAddress is where people reach this server, such as
// https://crm.example.org. Empty until an administrator has signed in.
func SiteAddress(ctx context.Context, d *db.DB) (string, error) {
	var address string
	_, _, _, err := Setting(ctx, d, siteSetting, &address)
	return address, err
}

// RememberSiteAddress saves the site's address if none is saved.
func RememberSiteAddress(ctx context.Context, d *db.DB, address string) error {
	_, err := d.Write.ExecContext(ctx, `INSERT INTO settings (name, value, updated_at) VALUES ($1, $2, $3) ON CONFLICT (name) DO NOTHING`,
		siteSetting, string(must.Get(json.Marshal(address))), d.Time(time.Now()))
	return err
}

// SaveSiteAddress replaces the site's address.
func SaveSiteAddress(ctx context.Context, d *db.DB, address string) error {
	return SaveSetting(ctx, d.Write, d, siteSetting, address, nil, time.Now())
}

// senderSetting names the setting that holds which email account password
// emails are sent from.
const senderSetting = "passwordSender"

// PasswordSender is the ID of the email account chosen to send password
// emails, or "" for none. The account may have been deleted since.
func PasswordSender(ctx context.Context, d *db.DB) (string, error) {
	var id string
	_, _, _, err := Setting(ctx, d, senderSetting, &id)
	return id, err
}

// SavePasswordSender chooses the account, or none with "".
func SavePasswordSender(ctx context.Context, d *db.DB, id string) error {
	return SaveSetting(ctx, d.Write, d, senderSetting, id, nil, time.Now())
}
