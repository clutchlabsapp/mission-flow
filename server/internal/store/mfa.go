package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// MFA is a user's two-step sign-in, as stored. Secrets are sealed: only the
// cipher opens them.
type MFA struct {
	// Secret is the sealed secret in use; "" while two-step sign-in is off.
	Secret string
	// Pending is a sealed secret being set up, until a code confirms it.
	Pending string
	// LastStep is the 30-second step of the last code accepted.
	LastStep int64
	// Recovery is the unused recovery codes' hashes.
	Recovery []string
}

// Enabled is two-step sign-in in use.
func (m *MFA) Enabled() bool { return m != nil && m.Secret != "" }

// UserMFA is a user's two-step sign-in. Nil when there is no such user.
func UserMFA(ctx context.Context, d *db.DB, userID string) (*MFA, error) {
	if !db.ValidID(userID) {
		return nil, nil
	}
	var secret, pending, recovery sql.NullString
	var step sql.NullInt64
	err := d.Read.QueryRowContext(ctx,
		`SELECT mfa_secret, mfa_pending, mfa_last_step, mfa_recovery FROM users WHERE id = $1`, d.ID(userID)).
		Scan(&secret, &pending, &step, &recovery)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &MFA{Secret: secret.String, Pending: pending.String, LastStep: step.Int64,
		Recovery: splitHashes(recovery.String)}, nil
}

func splitHashes(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// SetPendingMFA stores a sealed secret being set up. The secret in use, if
// any, keeps working until the new one is confirmed.
func SetPendingMFA(ctx context.Context, d *db.DB, userID, sealed string) error {
	_, err := d.Write.ExecContext(ctx, `UPDATE users SET mfa_pending = $1 WHERE id = $2`, sealed, d.ID(userID))
	return err
}

// ErrMFAChanged is a confirmation that lost a race: the pending secret it
// checked is no longer the one stored.
var ErrMFAChanged = errors.New("two-step sign-in changed while it was being confirmed")

// EnableMFA puts the pending secret in use, with new recovery codes. step is
// the code that confirmed it, which cannot be used again. pending is the
// sealed secret the code was checked against: a second setup started since
// leaves it unconfirmed.
func EnableMFA(ctx context.Context, d *db.DB, userID, pending string, step int64, recoveryHashes []string) error {
	result, err := d.Write.ExecContext(ctx, `UPDATE users SET mfa_secret = mfa_pending, mfa_pending = NULL,
		mfa_enabled_at = $1, mfa_last_step = $2, mfa_recovery = $3 WHERE id = $4 AND mfa_pending = $5`,
		d.Time(time.Now()), step, strings.Join(recoveryHashes, "\n"), d.ID(userID), pending)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return errors.Join(err, ErrMFAChanged)
	}
	return nil
}

// UseMFAStep records a code's step as used, and reports whether it was new:
// a code is accepted once, so one seen over someone's shoulder, or replayed,
// does not sign in again. Safe when two requests race.
func UseMFAStep(ctx context.Context, d *db.DB, userID string, step int64) (bool, error) {
	result, err := d.Write.ExecContext(ctx, `UPDATE users SET mfa_last_step = $1
		WHERE id = $2 AND mfa_secret IS NOT NULL AND (mfa_last_step IS NULL OR mfa_last_step < $1)`, step, d.ID(userID))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// UseRecoveryCode removes a recovery code's hash, and reports whether it
// was there: each code works once. Safe when two requests race, since the
// update only applies to the list it read.
func UseRecoveryCode(ctx context.Context, d *db.DB, userID, hash string) (bool, error) {
	for range 3 {
		mfa, err := UserMFA(ctx, d, userID)
		if err != nil || !mfa.Enabled() {
			return false, err
		}
		left := make([]string, 0, len(mfa.Recovery))
		found := false
		for _, h := range mfa.Recovery {
			if h == hash && !found {
				found = true
				continue
			}
			left = append(left, h)
		}
		if !found {
			return false, nil
		}
		result, err := d.Write.ExecContext(ctx, `UPDATE users SET mfa_recovery = $1 WHERE id = $2 AND mfa_recovery = $3`,
			strings.Join(left, "\n"), d.ID(userID), strings.Join(mfa.Recovery, "\n"))
		if err != nil {
			return false, err
		}
		if n, err := result.RowsAffected(); err != nil || n == 1 {
			return n == 1, err
		}
		// Another code was used at the same moment: read the list again.
	}
	return false, nil
}

// SetRecoveryCodes replaces a user's recovery codes.
func SetRecoveryCodes(ctx context.Context, d *db.DB, userID string, hashes []string) error {
	_, err := d.Write.ExecContext(ctx, `UPDATE users SET mfa_recovery = $1 WHERE id = $2 AND mfa_secret IS NOT NULL`,
		strings.Join(hashes, "\n"), d.ID(userID))
	return err
}

// ResealMFA stores a secret sealed again, under the current key.
func ResealMFA(ctx context.Context, d *db.DB, userID, sealed string) error {
	_, err := d.Write.ExecContext(ctx, `UPDATE users SET mfa_secret = $1 WHERE id = $2 AND mfa_secret IS NOT NULL`,
		sealed, d.ID(userID))
	return err
}

// ResetMFA turns a user's two-step sign-in off and forgets its secrets and
// recovery codes.
func ResetMFA(ctx context.Context, d *db.DB, userID string) error {
	_, err := d.Write.ExecContext(ctx, `UPDATE users SET mfa_secret = NULL, mfa_pending = NULL, mfa_enabled_at = NULL,
		mfa_last_step = NULL, mfa_recovery = NULL WHERE id = $1`, d.ID(userID))
	return err
}

// DeleteOtherSessions signs a user out everywhere but the session whose
// token is kept.
func DeleteOtherSessions(ctx context.Context, d *db.DB, userID, keepToken string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM user_sessions WHERE user_id = $1 AND token <> $2`,
		d.ID(userID), sessionKey(keepToken))
	return err
}

// DeleteSessionsWithoutMFA signs out the people on a profile who have not
// set up two-step sign-in, once it is required: their next sign-in sets it
// up.
func DeleteSessionsWithoutMFA(ctx context.Context, d *db.DB, profileID string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM user_sessions WHERE user_id IN
		(SELECT id FROM users WHERE profile_id = $1 AND mfa_secret IS NULL)`, d.ID(profileID))
	return err
}
