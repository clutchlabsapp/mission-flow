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

// TokenByID finds a token. Nil if none.
func TokenByID(ctx context.Context, d *db.DB, id string) (*APIToken, error) {
	if !db.ValidID(id) {
		return nil, nil
	}
	row := d.Read.QueryRowContext(ctx, `SELECT `+tokenColumns+` FROM api_tokens WHERE id = $1`, d.ID(id))
	token, err := scanToken(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return token, err
}

// Tokens is every token, newest first.
func Tokens(ctx context.Context, d *db.DB) ([]APIToken, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT `+tokenColumns+` FROM api_tokens ORDER BY created_at DESC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []APIToken{}
	for rows.Next() {
		token, err := scanToken(rows.Scan)
		if err != nil {
			return nil, err
		}
		list = append(list, *token)
	}
	return list, rows.Err()
}

// CreateToken stores a new token by the hash of its plaintext, and gives
// it its id.
func CreateToken(ctx context.Context, d *db.DB, t *APIToken, hash string) error {
	t.ID, t.IsActive = db.NewID(), true
	now := time.Now()
	t.CreatedAt, t.UpdatedAt = &now, &now
	_, err := d.Write.ExecContext(ctx, `INSERT INTO api_tokens (id, name, token_hash, prefix, user_id, is_active, expires_at,
		created_by, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)`,
		d.ID(t.ID), t.Name, hash, t.Prefix, d.ID(t.UserID), true, timeArg(d, t.ExpiresAt), idArg(d, t.CreatedBy), d.Time(now))
	return err
}

// UpdateToken saves a token's name, whether it works, and its expiry.
func UpdateToken(ctx context.Context, d *db.DB, t *APIToken) error {
	_, err := d.Write.ExecContext(ctx, `UPDATE api_tokens SET name = $1, is_active = $2, expires_at = $3, updated_at = $4 WHERE id = $5`,
		t.Name, t.IsActive, timeArg(d, t.ExpiresAt), d.Time(time.Now()), d.ID(t.ID))
	return err
}

// DeleteToken revokes a token for good.
func DeleteToken(ctx context.Context, d *db.DB, id string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM api_tokens WHERE id = $1`, d.ID(id))
	return err
}

func timeArg(d *db.DB, t *time.Time) any {
	if t == nil {
		return nil
	}
	return d.Time(*t)
}
