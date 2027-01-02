package migrate

import (
	"context"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
)

// Taking away signing in through a plugin drops the linked accounts and the
// sign-in settings, and leaves every other setting alone.
func TestPluginSignInIsTakenAway(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	all := All()
	var before []Migration
	for i, m := range all {
		if m.Name == "0033_no_plugin_sign_in" {
			before, all = all[:i], all[:i+1]
		}
	}
	if before == nil {
		t.Fatal("there is no 0033_no_plugin_sign_in migration")
	}
	if _, err := Run(ctx, d, before); err != nil {
		t.Fatal(err)
	}
	user, now := db.NewID(), d.Time(time.Now())
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, 'p@x', 'h', 'P', FALSE, TRUE)`, []any{d.ID(user)}},
		{`INSERT INTO user_sign_ins (id, user_id, plugin_id, issuer, subject, created_at) VALUES ($1, $2, 'entra', 'https://i', 's', $3)`,
			[]any{d.ID(db.NewID()), d.ID(user), now}},
		{`INSERT INTO settings (name, value, updated_at) VALUES ('signIn.entra', '{"createUsers":true}', $1)`, []any{now}},
		{`INSERT INTO settings (name, value, updated_at) VALUES ('branding', '{}', $1)`, []any{now}},
	} {
		if _, err := d.Write.Exec(statement.sql, statement.args...); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Run(ctx, d, all); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Read.Exec(`SELECT 1 FROM user_sign_ins`); err == nil {
		t.Error("user_sign_ins is still there")
	}
	var names []string
	rows, err := d.Read.Query(`SELECT name FROM settings ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	if len(names) != 1 || names[0] != "branding" {
		t.Errorf("settings left: %v", names)
	}
	var users int
	if err := d.Read.QueryRow(`SELECT COUNT(*) FROM users WHERE id = $1`, d.ID(user)).Scan(&users); err != nil || users != 1 {
		t.Errorf("the user went too: %d %v", users, err)
	}
}
