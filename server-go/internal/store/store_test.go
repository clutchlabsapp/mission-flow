package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/migrate"
)

// testDB is a migrated database: SQLite, or Postgres when TEST_DATABASE_URL
// is set, since every query here must work on both.
func testDB(t *testing.T) *db.DB {
	t.Helper()
	ctx := context.Background()
	url := "sqlite://" + filepath.Join(t.TempDir(), "test.sqlite")
	if server := os.Getenv("TEST_DATABASE_URL"); server != "" {
		url = scratchPostgres(t, server)
	}
	d, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	noViews := func(context.Context, *migrate.Tx) error { return nil }
	if _, err := migrate.Run(ctx, d, migrate.All(noViews)); err != nil {
		t.Fatal(err)
	}
	return d
}

func exec(t *testing.T, d *db.DB, query string, args ...any) {
	t.Helper()
	if _, err := d.Write.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

const (
	profileID = "AB2EE8E3-D9C2-4D00-97BF-82920E71292B"
	userID    = "53C3EFEC-7174-4420-A824-936401FD9826"
)

func seedUser(t *testing.T, d *db.DB) {
	exec(t, d, `INSERT INTO profiles (id, name, permissions) VALUES ($1, 'Standard User', $2)`,
		profileID, `{"objects":{"person":{"read":true}},"fields":{}}`)
	exec(t, d, `INSERT INTO users (id, email, password_hash, name, is_admin, is_active, profile_id)
		VALUES ($1, 'ada@example.com', 'hash', 'Ada', $2, $3, $4)`, userID, false, true, profileID)
}

func TestUsersAreFoundWithTheirProfile(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	seedUser(t, d)
	user, err := UserByEmail(ctx, d, "Ada@Example.com")
	if err != nil || user == nil {
		t.Fatal(user, err)
	}
	if user.ID != userID || *user.ProfileID != profileID || *user.ProfileName != "Standard User" ||
		!user.Permissions.Object("person").Read || user.IsAdmin || !user.IsActive {
		t.Errorf("%+v", user)
	}
	if again, _ := UserByID(ctx, d, userID); again == nil || again.Email != "ada@example.com" {
		t.Error("by id")
	}
	if nobody, err := UserByEmail(ctx, d, "nobody@example.com"); nobody != nil || err != nil {
		t.Error(nobody, err)
	}
}

func TestSessionsLiveUntilTheyExpire(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	seedUser(t, d)
	soon := time.Now().Add(time.Hour)
	if err := CreateSession(ctx, d, "live", userID, soon); err != nil {
		t.Fatal(err)
	}
	CreateSession(ctx, d, "stale", userID, time.Now().Add(-time.Hour))
	session, err := SessionByToken(ctx, d, "live")
	if err != nil || session.UserID != userID || session.ExpiresAt.Sub(soon).Abs() > time.Millisecond {
		t.Fatal(session, err)
	}
	if err := DeleteExpiredSessions(ctx, d); err != nil {
		t.Fatal(err)
	}
	if stale, _ := SessionByToken(ctx, d, "stale"); stale != nil {
		t.Error("an expired session survived")
	}
	DeleteSession(ctx, d, "live")
	if gone, _ := SessionByToken(ctx, d, "live"); gone != nil {
		t.Error("a signed-out session survived")
	}
}

func TestTokensAreStampedAtMostEveryFiveMinutes(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	seedUser(t, d)
	exec(t, d, `INSERT INTO api_tokens (id, name, token_hash, prefix, user_id, is_active) VALUES
		('0B3C1E2A-9F7A-4C55-8E1D-2A6B4C3D5E6F', 'Zapier', 'abc', 'mf_12345678', $1, $2)`, userID, true)
	token, err := TokenByHash(ctx, d, "abc")
	if err != nil || token == nil || token.UserID != userID || !token.IsActive || token.LastUsedAt != nil {
		t.Fatal(token, err)
	}
	now := time.Now()
	TouchToken(ctx, d, token, now)
	TouchToken(ctx, d, token, now.Add(time.Minute))
	reread, _ := TokenByHash(ctx, d, "abc")
	if reread.LastUsedAt == nil || reread.LastUsedAt.Sub(now).Abs() > time.Millisecond {
		t.Errorf("last used %v", reread.LastUsedAt)
	}
}
