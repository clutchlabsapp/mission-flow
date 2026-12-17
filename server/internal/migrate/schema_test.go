package migrate

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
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
	for _, table := range slices.Concat(tables, formTables, helpTables, emailTables, pluginTables, pluginCodeTables, pageTables, settingsTables, fileLinkTables) {
		if !slices.Contains(droppedTables, table.Name) {
			names = append(names, table.Name)
		}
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

// Folding the small tables away keeps what they held: plugin code moves
// onto its plugin, and the branding and key check become settings.
func TestSmallTablesFoldWithTheirData(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	all := All()
	before := slices.IndexFunc(all, func(m Migration) bool { return m.Name == "0011_fewer_tables" })
	if _, err := Run(ctx, d, all[:before]); err != nil {
		t.Fatal(err)
	}
	const user = "11111111-1111-1111-1111-111111111111"
	const file = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, 'g@x', '!plugin', 'G', $2, $2)`, []any{d.ID(user), false}},
		{`INSERT INTO plugins (id, plugin_id, name, version, repository_url, tag, commit_hash, manifest, objects, is_active)
			VALUES ($1, 'grants', 'Grants', '1.0.0', 'x', 'v1', 'abc', '{}', '[]', $2)`, []any{d.ID("22222222-2222-2222-2222-222222222222"), true}},
		{`INSERT INTO plugins (id, plugin_id, name, version, repository_url, tag, commit_hash, manifest, objects, is_active)
			VALUES ($1, 'plain', 'Plain', '1.0.0', 'x', 'v1', 'abc', '{}', '[]', $2)`, []any{d.ID("33333333-3333-3333-3333-333333333333"), true}},
		{`INSERT INTO plugin_code (id, plugin_id, logic, sources, user_id) VALUES ($1, 'grants', 'run()', '{"a.ts":"x"}', $2)`,
			[]any{d.ID("44444444-4444-4444-4444-444444444444"), d.ID(user)}},
		{`INSERT INTO branding (id, app_name, default_mode, light, dark, logo, logo_type) VALUES ($1, 'Hopewell', 'dark', '{"brand":"#123456"}', '{}', $2, 'image/png')`,
			[]any{d.ID("55555555-5555-5555-5555-555555555555"), []byte{1, 2, 3}}},
		{`INSERT INTO encryption_check (id, value) VALUES ($1, 'sealed:abc')`, []any{d.ID("66666666-6666-6666-6666-666666666666")}},
		{`INSERT INTO files (id, sha256, bytes, content_type, size, filename) VALUES ($1, 'abc', $2, 'image/png', 3, 'x.png')`,
			[]any{d.ID(file), []byte{1, 2, 3}}},
		{`INSERT INTO attachments (id, file_id, object_api_name, record_id, role, position, attached_by) VALUES ($1, $2, 'person', $3, 'inline', 2, $4)`,
			[]any{d.ID("77777777-7777-7777-7777-777777777777"), d.ID(file), d.ID("88888888-8888-8888-8888-888888888888"), d.ID(user)}},
		{`INSERT INTO help_images (id, name, file_id, uploaded_by) VALUES ($1, 'x.png', $2, $3)`,
			[]any{d.ID("99999999-9999-9999-9999-999999999999"), d.ID(file), d.ID(user)}},
	} {
		if _, err := d.Write.Exec(statement.sql, statement.args...); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Run(ctx, d, all); err != nil {
		t.Fatal(err)
	}

	var logic, sources sql.NullString
	var userID db.NullID
	if err := d.Read.QueryRow(`SELECT logic, sources, user_id FROM plugins WHERE plugin_id = 'grants'`).Scan(&logic, &sources, &userID); err != nil {
		t.Fatal(err)
	}
	if logic.String != "run()" || !strings.Contains(sources.String, `"a.ts"`) || !strings.EqualFold(userID.ID, user) {
		t.Errorf("grants = %q %q %q", logic.String, sources.String, userID.ID)
	}
	if err := d.Read.QueryRow(`SELECT logic FROM plugins WHERE plugin_id = 'plain'`).Scan(&logic); err != nil || logic.Valid {
		t.Errorf("plain = %v, %v", logic, err)
	}

	var value string
	var data []byte
	if err := d.Read.QueryRow(`SELECT value, data FROM settings WHERE name = 'branding'`).Scan(&value, &data); err != nil {
		t.Fatal(err)
	}
	var branding struct {
		AppName, DefaultMode string
		Light                map[string]string
	}
	if err := json.Unmarshal([]byte(value), &branding); err != nil || branding.AppName != "Hopewell" || branding.DefaultMode != "dark" ||
		branding.Light["brand"] != "#123456" || data != nil {
		t.Errorf("branding = %s %v %v", value, data, err)
	}
	if err := d.Read.QueryRow(`SELECT value, data FROM settings WHERE name = 'logo'`).Scan(&value, &data); err != nil ||
		!strings.Contains(value, "image/png") || len(data) != 3 {
		t.Errorf("logo = %s %v %v", value, data, err)
	}
	var check string
	if err := d.Read.QueryRow(`SELECT value FROM settings WHERE name = 'encryptionCheck'`).Scan(&value); err != nil ||
		json.Unmarshal([]byte(value), &check) != nil || check != "sealed:abc" {
		t.Errorf("check = %s, %v", value, err)
	}
	links := map[string]string{}
	rows, err := d.Read.Query(`SELECT role, COALESCE(object_api_name, ''), COALESCE(name, ''), position, created_by FROM file_links WHERE file_id = $1`, d.ID(file))
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var role, object, name string
		var position int
		var by db.NullID
		if err := rows.Scan(&role, &object, &name, &position, &by); err != nil {
			t.Fatal(err)
		}
		links[role] = fmt.Sprintf("%s|%s|%d|%t", object, name, position, strings.EqualFold(by.ID, user))
	}
	rows.Close()
	if links["inline"] != "person||2|true" || links["help"] != "|x.png|0|true" || len(links) != 2 {
		t.Errorf("file links = %v", links)
	}
	for _, gone := range droppedTables {
		if _, err := d.Read.Exec("SELECT 1 FROM " + gone); err == nil {
			t.Errorf("%s is still there", gone)
		}
	}
}

// Upgrading makes the built-in Admin profile and moves every administrator
// onto it; a profile someone had already named Admin keeps its people under
// another name.
func TestAdministratorsMoveOntoTheBuiltInAdminProfile(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	all := All()
	before := slices.IndexFunc(all, func(m Migration) bool { return m.Name == "0014_admin_profile" })
	if _, err := Run(ctx, d, all[:before]); err != nil {
		t.Fatal(err)
	}
	const theirs, boss, staff = "11111111-1111-1111-1111-111111111111",
		"22222222-2222-2222-2222-222222222222", "33333333-3333-3333-3333-333333333333"
	if _, err := d.Write.Exec(`INSERT INTO profiles (id, name, permissions) VALUES ($1, 'Admin', '{"objects":{},"fields":{}}')`, d.ID(theirs)); err != nil {
		t.Fatal(err)
	}
	for _, u := range []struct {
		id    string
		admin bool
	}{{boss, true}, {staff, false}} {
		if _, err := d.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active, profile_id) VALUES ($1, $2, 'h', 'U', $3, TRUE, $4)`,
			d.ID(u.id), u.id+"@example.org", u.admin, d.ID(theirs)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Run(ctx, d, all); err != nil {
		t.Fatal(err)
	}
	var adminID db.NullID
	var name string
	var required bool
	if err := d.Read.QueryRow(`SELECT id, name, require_mfa FROM profiles WHERE builtin = 'admin'`).Scan(&adminID, &name, &required); err != nil {
		t.Fatal(err)
	}
	if name != "Admin" || !required {
		t.Errorf("built-in profile %q, requires two-step sign-in %v", name, required)
	}
	var renamed string
	d.Read.QueryRow(`SELECT name FROM profiles WHERE id = $1`, d.ID(theirs)).Scan(&renamed)
	if renamed != "Admin (before the built-in Admin)" {
		t.Errorf("their profile = %q", renamed)
	}
	for id, want := range map[string]string{boss: adminID.ID, staff: d.ID(theirs)} {
		var profile db.NullID
		d.Read.QueryRow(`SELECT profile_id FROM users WHERE id = $1`, d.ID(id)).Scan(&profile)
		if !strings.EqualFold(profile.ID, want) {
			t.Errorf("%s is on %s, not %s", id, profile.ID, want)
		}
	}
}
