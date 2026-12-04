package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
)

// APIToken is a bearer credential acting as its user. Only its hash is kept.
type APIToken struct {
	ID         string
	Name       string
	Prefix     string
	UserID     string
	IsActive   bool
	ExpiresAt  *time.Time
	LastUsedAt *time.Time
	CreatedBy  *string
	CreatedAt  *time.Time
	UpdatedAt  *time.Time
}

// IsExpired is true once a token's expiry has passed; no expiry, never.
func (t *APIToken) IsExpired(now time.Time) bool {
	return t.ExpiresAt != nil && t.ExpiresAt.Before(now)
}

const tokenColumns = `id, name, prefix, user_id, is_active, expires_at, last_used_at, created_by, created_at, updated_at`

func scanToken(scan func(...any) error) (*APIToken, error) {
	var t APIToken
	var id, userID, createdBy db.NullID
	var expires, lastUsed, created, updated db.NullTime
	err := scan(&id, &t.Name, &t.Prefix, &userID, &t.IsActive, &expires, &lastUsed, &createdBy, &created, &updated)
	if err != nil {
		return nil, err
	}
	t.ID, t.UserID, t.CreatedBy = id.ID, userID.ID, createdBy.Ptr()
	t.ExpiresAt, t.LastUsedAt, t.CreatedAt, t.UpdatedAt = expires.Ptr(), lastUsed.Ptr(), created.Ptr(), updated.Ptr()
	return &t, nil
}

// TokenByHash finds a token by the hash of its plaintext. Nil if none.
func TokenByHash(ctx context.Context, d *db.DB, hash string) (*APIToken, error) {
	row := d.Read.QueryRowContext(ctx, `SELECT `+tokenColumns+` FROM api_tokens WHERE token_hash = $1`, hash)
	token, err := scanToken(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return token, err
}

// tokenTouchInterval is how stale "last used" may get: it only has to be
// good enough to spot a token nobody calls any more.
const tokenTouchInterval = 300 * time.Second

// TouchToken stamps a token as used, at most every five minutes.
func TouchToken(ctx context.Context, d *db.DB, token *APIToken, now time.Time) error {
	if token.LastUsedAt != nil && now.Sub(*token.LastUsedAt) < tokenTouchInterval {
		return nil
	}
	_, err := d.Write.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = $1, updated_at = $1 WHERE id = $2`,
		d.Time(now), d.ID(token.ID))
	if err == nil {
		token.LastUsedAt = &now
	}
	return err
}
