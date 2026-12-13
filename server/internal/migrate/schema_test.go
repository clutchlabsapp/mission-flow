package migrate

import (
	"context"
	"slices"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
)

// The schema builds on SQLite, and on Postgres when TEST_DATABASE_URL is set,
// and a second run finds nothing to do.
func TestTheSchemaBuildsOnEitherEngine(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if names, err := Run(ctx, d, All()); err != nil || len(names) != len(All()) {
		t.Fatalf("%v %v", names, err)
	}
	if names, err := Run(ctx, d, All()); err != nil || len(names) != 0 {
		t.Fatalf("ran again: %v %v", names, err)
	}
	for _, table := range append(tableNames(), "record_search") {
		if table == "record_search" && d.Flavor != "sqlite" {
			continue
		}
		if _, err := d.Read.Exec("SELECT 1 FROM " + table + " WHERE 1 = 0"); err != nil {
			t.Errorf("%s: %v", table, err)
		}
	}
}

func tableNames() []string {
	var names []string
	for _, table := range slices.Concat(tables, formTables, helpTables, emailTables, pluginTables, pluginCodeTables, homePageTables, navigationTables) {
		names = append(names, table.Name)
	}
	return names
}

// Users the plugin installer made, by their unusable password or by a
// plugin's code naming them, become plugin users and are locked. A person's
// account with a plugin-looking address stays a person.
func TestPluginUsersAreMarkedByKind(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	all := All()
	before := slices.IndexFunc(all, func(m Migration) bool { return m.Name == "0008_user_kinds" })
	if _, err := Run(ctx, d, all[:before]); err != nil {
		t.Fatal(err)
	}
	const plugin, named, person = "11111111-1111-1111-1111-111111111111",
		"22222222-2222-2222-2222-222222222222", "33333333-3333-3333-3333-333333333333"
	for _, u := range []struct{ id, email, hash string }{
		{plugin, "grants@plugins.mission-flow.invalid", "!plugin"},
		{named, "events@plugins.mission-flow.invalid", "$2a$changed"},
		{person, "mallory@plugins.mission-flow.invalid", "$2a$real"},
	} {
		if _, err := d.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, $2, $3, 'U', $4, $4)`,
			d.ID(u.id), u.email, u.hash, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Write.Exec(`INSERT INTO plugin_code (id, plugin_id, logic, sources, user_id) VALUES ($1, 'events', '', '{}', $2)`,
		d.ID("44444444-4444-4444-4444-444444444444"), d.ID(named)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.Exec(`INSERT INTO user_sessions (id, token, user_id, expires_at) VALUES ($1, 'x', $2, $3)`,
		d.ID("55555555-5555-5555-5555-555555555555"), d.ID(named), "2099-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(ctx, d, all); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{plugin: "plugin", named: "plugin", person: "person"} {
		var kind, hash string
		var admin, active bool
		if err := d.Read.QueryRow(`SELECT kind, password_hash, is_admin, is_active FROM users WHERE id = $1`, d.ID(id)).
			Scan(&kind, &hash, &admin, &active); err != nil {
			t.Fatal(err)
		}
		locked := hash == "!plugin" && !admin && !active
		if kind != want || (want == "plugin") != locked {
			t.Errorf("%s: kind=%q hash=%q admin=%v active=%v", id, kind, hash, admin, active)
		}
	}
	var sessions int
	if err := d.Read.QueryRow(`SELECT COUNT(*) FROM user_sessions`).Scan(&sessions); err != nil || sessions != 0 {
		t.Errorf("%d plugin sessions left, %v", sessions, err)
	}
}
