package migrate

import (
	"context"
	"database/sql"
	"log/slog"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// All is every migration, in order. Add new ones to the end; never edit one
// that has shipped.
func All() []Migration {
	return []Migration{initialSchema, formsSchema, helpSchema, emailSchema, pluginsSchema, pluginCodeSchema, hashedSessions, userKinds, viaPlugin, pagesSchema, fewerTables, entryProfiles, mfaSchema, adminProfile, userPronouns, emailFiles, userGroups, scheduledJobs, pluginConnections, formAccessRules, userLanguage, translations, pluginShipped, passwordResets, pluginServices, resetLanguage, temporaryPasswords, sitePages, emailAddresses, pinnedViews, pinnedSidebar, fileStores, noPluginSignIn, userSSO}
}

func timestamps() []Column {
	return []Column{{Name: "created_at", Type: DateTime}, {Name: "updated_at", Type: DateTime}}
}

func columns(groups ...[]Column) []Column {
	var all []Column
	for _, group := range groups {
		all = append(all, group...)
	}
	return all
}

// initialSchema makes every system table. Custom objects never add tables:
// their records live in the shared records table as JSON.
var initialSchema = Migration{Name: "0001_initial", Prepare: func(ctx context.Context, tx *Tx) error {
	if err := tx.Create(ctx, tables...); err != nil {
		return err
	}
	if err := tx.Exec(ctx, indexes(tx.DB.Flavor)...); err != nil {
		return err
	}
	return createSearchIndex(ctx, tx)
}}

// formsSchema adds forms, which anyone with the link can fill in, and the
// entries they collect. Entries are not records: each form asks its own
// questions, and an entry moves through the form's own statuses.
var formsSchema = Migration{Name: "0002_forms", Prepare: func(ctx context.Context, tx *Tx) error {
	if err := tx.Create(ctx, formTables...); err != nil {
		return err
	}
	desc := Descending("submitted_at", tx.DB.Flavor)
	return tx.Exec(ctx,
		"CREATE INDEX form_entries_form_idx ON form_entries (form_id, "+desc+")",
		"CREATE INDEX form_entries_status_idx ON form_entries (form_id, status, "+desc+")")
}}

var formTables = []Table{
	{Name: "forms", Unique: [][]string{{"slug"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "name", Type: Text, Required: true},
		{Name: "slug", Type: Text, Required: true},
		{Name: "definition", Type: JSON, Required: true},
		{Name: "is_active", Type: Bool, Required: true, Default: "TRUE"},
		{Name: "created_by", Type: UUID},
	}, timestamps())},
	{Name: "form_entries", Columns: []Column{
		IDColumn,
		{Name: "form_id", Type: UUID, Required: true, References: "forms", OnDelete: "CASCADE"},
		{Name: "status", Type: Text, Required: true},
		{Name: "data", Type: JSON, Required: true},
		{Name: "submitted_at", Type: DateTime, Required: true},
		{Name: "updated_at", Type: DateTime},
		{Name: "updated_by", Type: UUID},
	}},
}

// helpSchema adds the help pages people read in the app. They start as the
// documentation the server ships with, and administrators edit, add and
// remove them. Images uploaded for them are stored as files, as record
// attachments are.
var helpSchema = Migration{Name: "0003_help", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Create(ctx, helpTables...)
}}

var helpTables = []Table{
	{Name: "help_pages", Unique: [][]string{{"slug"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "slug", Type: Text, Required: true},
		{Name: "title", Type: Text, Required: true},
		{Name: "parent_id", Type: UUID},
		{Name: "position", Type: Int, Required: true, Default: "0"},
		{Name: "body", Type: Text, Required: true},
		{Name: "admin_only", Type: Bool, Required: true, Default: "FALSE"},
		// source is the shipped file a page came from, and shipped_hash the
		// version of it the page last matched; both are empty on pages
		// administrators made.
		{Name: "source", Type: Text},
		{Name: "shipped_hash", Type: Text},
		// A shipped page that is deleted is kept, marked, so it does not come
		// back with the next start.
		{Name: "deleted_at", Type: DateTime},
		{Name: "updated_by", Type: UUID},
	}, timestamps())},
	{Name: "help_images", Unique: [][]string{{"name"}}, Columns: []Column{
		IDColumn,
		{Name: "name", Type: Text, Required: true},
		{Name: "file_id", Type: UUID, Required: true, References: "files", OnDelete: "CASCADE"},
		{Name: "uploaded_by", Type: UUID},
		{Name: "created_at", Type: DateTime},
	}},
}

// emailSchema adds the accounts MissionFlow sends email through, and the
// outbox: every message waits there until the sender hands it to the
// account's provider, and stays as the record of what went to whom.
var emailSchema = Migration{Name: "0004_email", Prepare: func(ctx context.Context, tx *Tx) error {
	if err := tx.Create(ctx, emailTables...); err != nil {
		return err
	}
	desc := func(column string) string { return Descending(column, tx.DB.Flavor) }
	return tx.Exec(ctx,
		"CREATE INDEX email_messages_due_idx ON email_messages (status, next_attempt_at)",
		"CREATE INDEX email_messages_record_idx ON email_messages (object_api_name, record_id, "+desc("created_at")+")",
		"CREATE INDEX email_messages_created_idx ON email_messages ("+desc("created_at")+")")
}}

var emailTables = []Table{
	{Name: "email_accounts", Unique: [][]string{{"name"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "name", Type: Text, Required: true},
		{Name: "from_address", Type: Text, Required: true},
		{Name: "from_name", Type: Text},
		{Name: "provider", Type: Text, Required: true},
		// settings is what the provider needs that is not secret: a host and
		// port, a user name, an app's client id.
		{Name: "settings", Type: JSON, Required: true},
		// secret is the password, key or client secret, and refresh_token the
		// Microsoft or Google sign-in; both sealed with the encryption key.
		{Name: "secret", Type: Text},
		{Name: "refresh_token", Type: Text},
		{Name: "connected_as", Type: Text},
		// allowed_profiles may send from the account; administrators always may.
		{Name: "allowed_profiles", Type: JSON, Required: true},
		{Name: "is_active", Type: Bool, Required: true, Default: "TRUE"},
		{Name: "created_by", Type: UUID},
	}, timestamps())},
	{Name: "email_messages", Columns: []Column{
		IDColumn,
		{Name: "account_id", Type: UUID, References: "email_accounts", OnDelete: "SET NULL"},
		{Name: "from_address", Type: Text, Required: true},
		{Name: "to_address", Type: Text, Required: true},
		{Name: "subject", Type: Text, Required: true},
		{Name: "body", Type: Text, Required: true},
		{Name: "status", Type: Text, Required: true},
		{Name: "attempts", Type: Int, Required: true, Default: "0"},
		{Name: "next_attempt_at", Type: DateTime},
		{Name: "last_error", Type: Text},
		{Name: "sent_at", Type: DateTime},
		// What the message was sent about: a record, or a form's entry.
		{Name: "object_api_name", Type: Text},
		{Name: "record_id", Type: UUID},
		{Name: "form_id", Type: UUID},
		{Name: "entry_id", Type: UUID},
		{Name: "created_by", Type: UUID},
		{Name: "created_at", Type: DateTime, Required: true},
		{Name: "updated_at", Type: DateTime},
	}},
}

// pluginsSchema records the plugins installed from git repositories: which
// release, pinned to its exact commit, and the objects each one added.
var pluginsSchema = Migration{Name: "0005_plugins", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Create(ctx, pluginTables...)
}}

var pluginTables = []Table{
	{Name: "plugins", Unique: [][]string{{"plugin_id"}}, Columns: columns([]Column{
		IDColumn,
		// plugin_id is the manifest's id, which prefixes its objects' names.
		{Name: "plugin_id", Type: Text, Required: true},
		{Name: "name", Type: Text, Required: true},
		{Name: "version", Type: Text, Required: true},
		{Name: "repository_url", Type: Text, Required: true},
		{Name: "tag", Type: Text, Required: true},
		{Name: "commit_hash", Type: Text, Required: true},
		{Name: "manifest", Type: JSON, Required: true},
		// objects are the API names the plugin added.
		{Name: "objects", Type: JSON, Required: true},
		// A removed plugin keeps its row, and its objects keep their records,
		// so installing it again brings them back.
		{Name: "is_active", Type: Bool, Required: true, Default: "TRUE"},
		{Name: "installed_by", Type: UUID},
	}, timestamps())},
}

// pluginCodeSchema keeps what plugin logic needs: its built code and the
// files it came from, the user it acts as, what it logged, and the little
// it saves between runs.
var pluginCodeSchema = Migration{Name: "0006_plugin_code", Prepare: func(ctx context.Context, tx *Tx) error {
	if err := tx.Create(ctx, pluginCodeTables...); err != nil {
		return err
	}
	return tx.Exec(ctx, "CREATE INDEX plugin_logs_plugin_idx ON plugin_logs (plugin_id, id)")
}}

var pluginCodeTables = []Table{
	{Name: "plugin_code", Unique: [][]string{{"plugin_id"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "plugin_id", Type: Text, Required: true},
		// logic is the built script; sources are the files as written.
		{Name: "logic", Type: Text},
		{Name: "sources", Type: JSON, Required: true},
		// user_id is who the plugin acts as: a user of its own that cannot
		// sign in, so its changes show as the plugin's.
		{Name: "user_id", Type: UUID, References: "users", OnDelete: "SET NULL"},
	}, timestamps())},
	{Name: "plugin_logs", Columns: []Column{
		{Name: "id", Type: Identity},
		{Name: "plugin_id", Type: Text, Required: true},
		{Name: "at", Type: DateTime, Required: true},
		// hook is what ran: beforeSave, onEvent, a schedule or an action.
		{Name: "hook", Type: Text, Required: true},
		{Name: "level", Type: Text, Required: true},
		{Name: "message", Type: Text, Required: true},
	}},
	{Name: "plugin_state", Unique: [][]string{{"plugin_id", "key"}}, Columns: []Column{
		IDColumn,
		{Name: "plugin_id", Type: Text, Required: true},
		{Name: "key", Type: Text, Required: true},
		{Name: "value", Type: JSON, Required: true},
		{Name: "updated_at", Type: DateTime},
	}},
}

var tables = []Table{
	// People and access.
	{Name: "profiles", Unique: [][]string{{"name"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "name", Type: Text, Required: true},
		{Name: "description", Type: Text},
		{Name: "permissions", Type: JSON, Required: true},
	}, timestamps())},
	{Name: "users", Unique: [][]string{{"email"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "email", Type: Text, Required: true},
		{Name: "password_hash", Type: Text, Required: true},
		{Name: "name", Type: Text, Required: true},
		{Name: "is_admin", Type: Bool, Required: true, Default: "FALSE"},
		{Name: "is_active", Type: Bool, Required: true, Default: "TRUE"},
		{Name: "profile_id", Type: UUID, References: "profiles", OnDelete: "SET NULL"},
	}, timestamps())},
	{Name: "user_sessions", Unique: [][]string{{"token"}}, Columns: []Column{
		IDColumn,
		{Name: "token", Type: Text, Required: true},
		{Name: "user_id", Type: UUID, Required: true, References: "users", OnDelete: "CASCADE"},
		{Name: "expires_at", Type: DateTime, Required: true},
		{Name: "created_at", Type: DateTime},
	}},
	// Bearer credentials for integrations; only the hash is kept.
	{Name: "api_tokens", Unique: [][]string{{"token_hash"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "name", Type: Text, Required: true},
		{Name: "token_hash", Type: Text, Required: true},
		{Name: "prefix", Type: Text, Required: true},
		{Name: "user_id", Type: UUID, Required: true, References: "users", OnDelete: "CASCADE"},
		{Name: "is_active", Type: Bool, Required: true, Default: "TRUE"},
		{Name: "expires_at", Type: DateTime},
		{Name: "last_used_at", Type: DateTime},
		{Name: "created_by", Type: UUID},
	}, timestamps())},

	// Objects and their records.
	{Name: "object_definitions", Unique: [][]string{{"api_name"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "api_name", Type: Text, Required: true},
		{Name: "schema", Type: JSON, Required: true},
		{Name: "is_active", Type: Bool, Required: true, Default: "TRUE"},
	}, timestamps())},
	{Name: "records", Columns: []Column{
		IDColumn,
		{Name: "object_api_name", Type: Text, Required: true},
		{Name: "data", Type: JSON, Required: true},
		{Name: "owner_id", Type: UUID, References: "users", OnDelete: "SET NULL"},
		{Name: "created_by", Type: UUID},
		{Name: "updated_by", Type: UUID},
		{Name: "created_at", Type: DateTime},
		{Name: "updated_at", Type: DateTime},
		{Name: "deleted_at", Type: DateTime},
		// Every row one delete removed carries the id of the record that was
		// asked for, so an undo restores them together.
		{Name: "delete_batch", Type: UUID},
	}},
	{Name: "page_layouts", Columns: columns([]Column{
		IDColumn,
		{Name: "object_api_name", Type: Text, Required: true},
		{Name: "name", Type: Text, Required: true},
		{Name: "is_default", Type: Bool, Required: true, Default: "FALSE"},
		{Name: "definition", Type: JSON, Required: true},
	}, timestamps())},
	// The last number issued for each auto-numbered field.
	{Name: "record_counters", Unique: [][]string{{"object_api_name", "field_api_name"}}, Columns: []Column{
		{Name: "object_api_name", Type: Text, Required: true},
		{Name: "field_api_name", Type: Text, Required: true},
		{Name: "issued", Type: Int, Required: true},
	}},

	// Views and dashboards.
	{Name: "views", Columns: columns([]Column{
		IDColumn,
		{Name: "name", Type: Text, Required: true},
		{Name: "description", Type: Text},
		{Name: "object_api_name", Type: Text, Required: true},
		{Name: "definition", Type: JSON, Required: true},
		{Name: "visibility", Type: Text, Required: true},
		{Name: "visible_to_profiles", Type: JSON, Required: true},
		{Name: "is_default", Type: Bool, Required: true, Default: "FALSE"},
		{Name: "created_by", Type: UUID},
	}, timestamps())},
	{Name: "dashboards", Columns: columns([]Column{
		IDColumn,
		{Name: "name", Type: Text, Required: true},
		{Name: "description", Type: Text},
		{Name: "tiles", Type: JSON, Required: true},
		{Name: "visibility", Type: Text, Required: true},
		{Name: "visible_to_profiles", Type: JSON, Required: true},
		{Name: "created_by", Type: UUID},
	}, timestamps())},
	// The app's name, logo and palettes, in one row.
	{Name: "branding", Columns: []Column{
		IDColumn,
		{Name: "app_name", Type: Text, Required: true},
		{Name: "default_mode", Type: Text, Required: true},
		{Name: "light", Type: JSON, Required: true},
		{Name: "dark", Type: JSON, Required: true},
		{Name: "logo", Type: Bytes},
		{Name: "logo_type", Type: Text},
		{Name: "updated_at", Type: DateTime},
	}},

	// Logs. Events are a pruned delivery feed; history and audit are kept.
	{Name: "events", Columns: []Column{
		{Name: "id", Type: Identity},
		{Name: "occurred_at", Type: DateTime, Required: true},
		{Name: "object_api_name", Type: Text, Required: true},
		{Name: "type", Type: Text, Required: true},
		{Name: "record_id", Type: UUID, Required: true},
		{Name: "actor_kind", Type: Text, Required: true},
		{Name: "actor_id", Type: UUID},
		{Name: "owner_id", Type: UUID},
		{Name: "data", Type: JSON, Required: true},
		{Name: "prior", Type: JSON},
	}},
	{Name: "field_history", Columns: []Column{
		{Name: "id", Type: Identity},
		{Name: "changed_at", Type: DateTime, Required: true},
		{Name: "object_api_name", Type: Text, Required: true},
		{Name: "record_id", Type: UUID, Required: true},
		{Name: "change_type", Type: Text, Required: true},
		{Name: "field_api_name", Type: Text},
		{Name: "delta", Type: JSON, Required: true},
		{Name: "actor_kind", Type: Text, Required: true},
		{Name: "actor_id", Type: UUID},
	}},
	{Name: "audit_log", Columns: []Column{
		{Name: "id", Type: Identity},
		{Name: "at", Type: DateTime, Required: true},
		{Name: "actor_id", Type: UUID},
		{Name: "actor_email", Type: Text},
		{Name: "action", Type: Text, Required: true},
		{Name: "target_type", Type: Text},
		{Name: "target_id", Type: Text},
		{Name: "detail", Type: JSON, Required: true},
		{Name: "ip", Type: Text},
	}},

	// Files are stored once by hash; attachments link them to records (and
	// become file_links in 0011_fewer_tables).
	{Name: "files", Unique: [][]string{{"sha256"}}, Columns: []Column{
		IDColumn,
		{Name: "sha256", Type: Text, Required: true},
		{Name: "bytes", Type: Bytes, Required: true},
		{Name: "content_type", Type: Text, Required: true},
		{Name: "size", Type: Int, Required: true},
		{Name: "filename", Type: Text, Required: true},
		{Name: "uploaded_by", Type: UUID},
		{Name: "created_at", Type: DateTime},
	}},
	{Name: "attachments", Unique: [][]string{{"file_id", "record_id"}}, Columns: []Column{
		IDColumn,
		{Name: "file_id", Type: UUID, Required: true, References: "files", OnDelete: "CASCADE"},
		{Name: "object_api_name", Type: Text, Required: true},
		{Name: "record_id", Type: UUID, Required: true},
		{Name: "role", Type: Text, Required: true},
		{Name: "position", Type: Int, Required: true, Default: "0"},
		{Name: "attached_by", Type: UUID},
		{Name: "created_at", Type: DateTime},
	}},

	// Comments, and the records each one mentions.
	{Name: "record_comments", Columns: []Column{
		IDColumn,
		{Name: "object_api_name", Type: Text, Required: true},
		{Name: "record_id", Type: UUID, Required: true},
		{Name: "body", Type: Text, Required: true},
		{Name: "author_id", Type: UUID},
		{Name: "created_at", Type: DateTime},
	}},
	{Name: "comment_mentions", Columns: []Column{
		IDColumn,
		{Name: "comment_id", Type: UUID, Required: true, References: "record_comments", OnDelete: "CASCADE"},
		{Name: "object_api_name", Type: Text, Required: true},
		{Name: "record_id", Type: UUID, Required: true},
	}},

	// One known value sealed with the encryption key, so startup can tell
	// whether ENCRYPTION_KEY is the key fields were written with.
	{Name: "encryption_check", Columns: []Column{
		IDColumn,
		{Name: "value", Type: Text, Required: true},
		{Name: "created_at", Type: DateTime},
	}},
}

// indexes serve the queries the app makes. Newest-first columns are written
// per engine: see Descending.
func indexes(flavor db.Flavor) []string {
	desc := func(column string) string { return Descending(column, flavor) }
	return []string{
		// List views order by date within an object; private objects add the
		// owner; the recycle bin reads the deleted half of the table.
		"CREATE INDEX records_object_updated_idx ON records (object_api_name, " + desc("updated_at") + ") WHERE deleted_at IS NULL",
		"CREATE INDEX records_object_created_idx ON records (object_api_name, " + desc("created_at") + ") WHERE deleted_at IS NULL",
		"CREATE INDEX records_object_owner_idx ON records (object_api_name, owner_id) WHERE deleted_at IS NULL",
		"CREATE INDEX records_deleted_idx ON records (" + desc("deleted_at") + ", object_api_name) WHERE deleted_at IS NOT NULL",

		"CREATE INDEX user_sessions_user_idx ON user_sessions (user_id)",
		"CREATE INDEX user_sessions_expires_idx ON user_sessions (expires_at)",
		"CREATE INDEX users_profile_idx ON users (profile_id)",
		"CREATE INDEX page_layouts_object_idx ON page_layouts (object_api_name)",
		"CREATE INDEX views_object_idx ON views (object_api_name)",

		// Event consumers page by id within objects; pruning goes by age.
		"CREATE INDEX events_object_id_idx ON events (object_api_name, id)",
		"CREATE INDEX events_occurred_idx ON events (occurred_at)",
		// "What happened to this record", "what did this person change",
		// and "when did this field last move".
		"CREATE INDEX field_history_record_idx ON field_history (record_id, " + desc("id") + ")",
		"CREATE INDEX field_history_actor_idx ON field_history (actor_id, " + desc("changed_at") + ")",
		"CREATE INDEX field_history_field_idx ON field_history (object_api_name, field_api_name, " + desc("changed_at") + ")",
		// The audit log is read newest first, often for one person or action.
		"CREATE INDEX audit_log_at_idx ON audit_log (" + desc("id") + ")",
		"CREATE INDEX audit_log_actor_idx ON audit_log (actor_id, " + desc("id") + ")",
		"CREATE INDEX audit_log_action_idx ON audit_log (action, " + desc("id") + ")",

		"CREATE INDEX attachments_record_idx ON attachments (object_api_name, record_id)",
		"CREATE INDEX attachments_file_idx ON attachments (file_id)",
		"CREATE INDEX record_comments_record_idx ON record_comments (object_api_name, record_id, created_at)",
		"CREATE INDEX comment_mentions_record_idx ON comment_mentions (object_api_name, record_id)",
		"CREATE INDEX comment_mentions_comment_idx ON comment_mentions (comment_id)",
	}
}

// createSearchIndex makes SQLite's search table, whose trigram tokenizer
// makes MATCH a substring search. Postgres gets the trigram extension, which
// needs a privilege the database may not grant; search still works without
// it, by scanning, so a refusal is only a warning.
func createSearchIndex(ctx context.Context, tx *Tx) error {
	if tx.DB.Flavor == db.SQLite {
		return tx.Exec(ctx, "CREATE VIRTUAL TABLE record_search "+
			"USING fts5(record_id UNINDEXED, object_api_name UNINDEXED, body, tokenize='trigram')")
	}
	// A failed statement spoils a Postgres transaction, so it is fenced off.
	if err := tx.Exec(ctx, "SAVEPOINT pg_trgm"); err != nil {
		return err
	}
	if err := tx.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS pg_trgm"); err != nil {
		slog.Warn("pg_trgm is unavailable, so search will scan", "error", err)
		return tx.Exec(ctx, "ROLLBACK TO SAVEPOINT pg_trgm")
	}
	return tx.Exec(ctx, "RELEASE SAVEPOINT pg_trgm")
}

// hashedSessions signs everyone out once: sessions are now stored by the
// hash of their token, so the plain tokens stored before can never match
// again and are only a risk while they sit in the database.
var hashedSessions = Migration{Name: "0007_hashed_sessions", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx, "DELETE FROM user_sessions")
}}

// userKinds marks the users plugins act as by a column of their own, not by
// their email address, which a person's account could also be given. A
// plugin user is one the installer made (its unusable password) or one a
// plugin's code names. Each is locked: inactive, not an admin, no password,
// no sessions and no tokens.
var userKinds = Migration{Name: "0008_user_kinds", Prepare: func(ctx context.Context, tx *Tx) error {
	const plugins = "(SELECT id FROM users WHERE password_hash = '!plugin' " +
		"UNION SELECT user_id FROM plugin_code WHERE user_id IS NOT NULL)"
	return tx.Exec(ctx,
		AddColumnSQL("users", Column{Name: "kind", Type: Text, Required: true, Default: "'person'"}, tx.DB.Flavor),
		"UPDATE users SET kind = 'plugin', is_active = FALSE, is_admin = FALSE, password_hash = '!plugin' WHERE id IN "+plugins,
		"DELETE FROM user_sessions WHERE user_id IN "+plugins,
		"UPDATE api_tokens SET is_active = FALSE WHERE user_id IN "+plugins)
}}

// viaPlugin marks a change a person made through a plugin's screen with the
// plugin, in the event feed and the field history.
var viaPlugin = Migration{Name: "0009_via_plugin", Prepare: func(ctx context.Context, tx *Tx) error {
	column := Column{Name: "via_plugin", Type: Text}
	return tx.Exec(ctx, AddColumnSQL("events", column, tx.DB.Flavor), AddColumnSQL("field_history", column, tx.DB.Flavor))
}}

// pagesSchema adds pages: home pages and sidebars. Each is built once and
// shared by the profiles that point at it; a profile pointing at none gets
// the default page of that kind. It also gives each person their pins.
var pagesSchema = Migration{Name: "0010_pages", Prepare: func(ctx context.Context, tx *Tx) error {
	if err := tx.Create(ctx, pageTables...); err != nil {
		return err
	}
	f := tx.DB.Flavor
	if err := tx.Exec(ctx,
		AddColumnSQL("profiles", Column{Name: "home_page_id", Type: UUID, References: "pages", OnDelete: "SET NULL"}, f),
		AddColumnSQL("profiles", Column{Name: "sidebar_id", Type: UUID, References: "pages", OnDelete: "SET NULL"}, f),
		// The pages a person pinned to the top of their sidebar, in order.
		AddColumnSQL("users", Column{Name: "pins", Type: JSON}, f),
		// At most one default page of each kind.
		"CREATE UNIQUE INDEX pages_one_default ON pages (kind) WHERE is_default",
	); err != nil {
		return err
	}
	return tx.Exec(ctx, pageKindChecks(f)...)
}}

// pageKindChecks make the database itself refuse a profile whose home page
// is a sidebar, or whose sidebar is a home page, and a page changing kind.
// A foreign key can only say the page exists.
func pageKindChecks(f db.Flavor) []string {
	const wrongKind = "A profile can only use a home page as its home page and a sidebar as its sidebar"
	const kindFixed = "A page cannot change kind"
	if f == db.Postgres {
		return []string{
			`CREATE FUNCTION profile_page_kinds() RETURNS trigger LANGUAGE plpgsql AS $$
			BEGIN
				IF (NEW.home_page_id IS NOT NULL AND (SELECT kind FROM pages WHERE id = NEW.home_page_id) IS DISTINCT FROM 'home')
					OR (NEW.sidebar_id IS NOT NULL AND (SELECT kind FROM pages WHERE id = NEW.sidebar_id) IS DISTINCT FROM 'sidebar') THEN
					RAISE EXCEPTION '` + wrongKind + `';
				END IF;
				RETURN NEW;
			END $$`,
			`CREATE TRIGGER profiles_page_kinds BEFORE INSERT OR UPDATE OF home_page_id, sidebar_id ON profiles
				FOR EACH ROW EXECUTE PROCEDURE profile_page_kinds()`,
			`CREATE FUNCTION page_kind_fixed() RETURNS trigger LANGUAGE plpgsql AS $$
			BEGIN
				IF NEW.kind <> OLD.kind THEN
					RAISE EXCEPTION '` + kindFixed + `';
				END IF;
				RETURN NEW;
			END $$`,
			`CREATE TRIGGER pages_kind_fixed BEFORE UPDATE OF kind ON pages
				FOR EACH ROW EXECUTE PROCEDURE page_kind_fixed()`,
		}
	}
	when := `WHEN (NEW.home_page_id IS NOT NULL AND (SELECT kind FROM pages WHERE id = NEW.home_page_id) IS NOT 'home')
		OR (NEW.sidebar_id IS NOT NULL AND (SELECT kind FROM pages WHERE id = NEW.sidebar_id) IS NOT 'sidebar')
		BEGIN SELECT RAISE(ABORT, '` + wrongKind + `'); END`
	return []string{
		`CREATE TRIGGER profiles_page_kinds_insert BEFORE INSERT ON profiles ` + when,
		`CREATE TRIGGER profiles_page_kinds_update BEFORE UPDATE OF home_page_id, sidebar_id ON profiles ` + when,
		`CREATE TRIGGER pages_kind_fixed BEFORE UPDATE OF kind ON pages WHEN NEW.kind <> OLD.kind
			BEGIN SELECT RAISE(ABORT, '` + kindFixed + `'); END`,
	}
}

var pageTables = []Table{
	{Name: "pages", Columns: columns([]Column{
		IDColumn,
		// kind is home or sidebar.
		{Name: "kind", Type: Text, Required: true},
		{Name: "name", Type: Text, Required: true},
		{Name: "description", Type: Text},
		// layout is a home page's columns; a sidebar has none.
		{Name: "layout", Type: Text},
		// content is a home page's columns of items, or a sidebar's groups.
		{Name: "content", Type: JSON, Required: true},
		{Name: "is_default", Type: Bool, Required: true, Default: "FALSE"},
		{Name: "created_by", Type: UUID},
	}, timestamps())},
}

// fewerTables folds three small tables into others: a plugin's code into its
// row in plugins, and the branding and the encryption key check, each a
// single row, into settings; the logo becomes a setting of its own.
var fewerTables = Migration{Name: "0011_fewer_tables", Prepare: func(ctx context.Context, tx *Tx) error {
	if err := tx.Create(ctx, append(settingsTables, fileLinkTables...)...); err != nil {
		return err
	}
	f := tx.DB.Flavor
	code := func(column string) string {
		return "(SELECT c." + column + " FROM plugin_code c WHERE c.plugin_id = plugins.plugin_id)"
	}
	branding := `json_object('appName', app_name, 'defaultMode', default_mode, 'light', json(light), 'dark', json(dark))`
	logo := `json_object('type', logo_type)`
	check := `json_quote(value)`
	if f == db.Postgres {
		branding = `jsonb_build_object('appName', app_name, 'defaultMode', default_mode, 'light', light, 'dark', dark)`
		logo = `jsonb_build_object('type', logo_type)`
		check = `to_jsonb(value)`
	}
	return tx.Exec(ctx,
		AddColumnSQL("plugins", Column{Name: "logic", Type: Text}, f),
		AddColumnSQL("plugins", Column{Name: "sources", Type: JSON}, f),
		// user_id is who the plugin's code acts as: a user of its own that
		// cannot sign in, so its changes show as the plugin's.
		AddColumnSQL("plugins", Column{Name: "user_id", Type: UUID, References: "users", OnDelete: "SET NULL"}, f),
		`UPDATE plugins SET logic = `+code("logic")+`, sources = `+code("sources")+`, user_id = `+code("user_id"),
		`INSERT INTO settings (name, value, updated_at) SELECT 'branding', `+branding+`, updated_at FROM branding`,
		`INSERT INTO settings (name, value, data, updated_at) SELECT 'logo', `+logo+`, logo, updated_at FROM branding
			WHERE logo IS NOT NULL AND logo_type IS NOT NULL`,
		`INSERT INTO settings (name, value, updated_at) SELECT 'encryptionCheck', `+check+`, created_at FROM encryption_check LIMIT 1`,
		`DROP TABLE plugin_code`,
		`DROP TABLE branding`,
		`DROP TABLE encryption_check`,
		`INSERT INTO file_links (id, file_id, object_api_name, record_id, role, position, created_by, created_at)
			SELECT id, file_id, object_api_name, record_id, role, position, attached_by, created_at FROM attachments`,
		`INSERT INTO file_links (id, file_id, name, role, position, created_by, created_at)
			SELECT id, file_id, name, 'help', 0, uploaded_by, created_at FROM help_images`,
		`DROP TABLE attachments`,
		`DROP TABLE help_images`,
		"CREATE INDEX file_links_record_idx ON file_links (object_api_name, record_id)",
		"CREATE INDEX file_links_file_idx ON file_links (file_id)",
	)
}}

// droppedTables are made by earlier migrations and gone after fewerTables.
var droppedTables = []string{"plugin_code", "branding", "encryption_check", "attachments", "help_images"}

var fileLinkTables = []Table{
	// Where each stored file is used: on a record (listed with it, or shown
	// inside its text), or as a picture help pages show by name. A file
	// nothing links to is deleted.
	{Name: "file_links", Unique: [][]string{{"file_id", "record_id"}, {"name"}}, Columns: []Column{
		IDColumn,
		{Name: "file_id", Type: UUID, Required: true, References: "files", OnDelete: "CASCADE"},
		// role is attachment or inline for a record's file, help for a
		// help picture.
		{Name: "role", Type: Text, Required: true},
		// A record's file: the record, and its place among the record's files.
		{Name: "object_api_name", Type: Text},
		{Name: "record_id", Type: UUID},
		{Name: "position", Type: Int, Required: true, Default: "0"},
		// A help picture: the name pages show it by.
		{Name: "name", Type: Text},
		{Name: "created_by", Type: UUID},
		{Name: "created_at", Type: DateTime},
	}},
}

var settingsTables = []Table{
	// One row per setting the whole app has, such as the branding. data
	// holds a setting's file, such as the logo.
	{Name: "settings", Unique: [][]string{{"name"}}, Columns: []Column{
		{Name: "name", Type: Text, Required: true},
		{Name: "value", Type: JSON, Required: true},
		{Name: "data", Type: Bytes},
		{Name: "updated_at", Type: DateTime},
	}},
}

// entryProfiles lets profiles besides administrators see and process a
// form's entries: the profiles, by id, each form names.
var entryProfiles = Migration{Name: "0012_entry_profiles", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx, AddColumnSQL("forms", Column{Name: "entry_profiles", Type: JSON, Required: true, Default: "'[]'"}, tx.DB.Flavor))
}}

// mfaSchema adds two-step sign-in: a code from an authenticator app after
// the password. Each person's secret is stored encrypted, like an encrypted
// field; recovery codes only as hashes. A profile can require it.
var mfaSchema = Migration{Name: "0013_mfa", Prepare: func(ctx context.Context, tx *Tx) error {
	f := tx.DB.Flavor
	return tx.Exec(ctx,
		// The secret in use, sealed; NULL while two-step sign-in is off.
		AddColumnSQL("users", Column{Name: "mfa_secret", Type: Text}, f),
		// A secret being set up, sealed, until a code from it is confirmed.
		AddColumnSQL("users", Column{Name: "mfa_pending", Type: Text}, f),
		AddColumnSQL("users", Column{Name: "mfa_enabled_at", Type: DateTime}, f),
		// The 30-second step of the last code accepted, so no code works twice.
		AddColumnSQL("users", Column{Name: "mfa_last_step", Type: Int}, f),
		// Unused recovery codes' SHA-256 hashes, one per line.
		AddColumnSQL("users", Column{Name: "mfa_recovery", Type: Text}, f),
		AddColumnSQL("profiles", Column{Name: "require_mfa", Type: Bool, Required: true, Default: "FALSE"}, f))
}}

// adminProfile makes administrators a built-in profile, Admin, that cannot be
// deleted, and requires two-step sign-in by default. Being on it is what
// makes someone an administrator; users.is_admin follows it. Everyone who
// was an administrator moves onto it. A profile someone had already named
// Admin keeps its people and permissions, under another name.
var adminProfile = Migration{Name: "0014_admin_profile", Prepare: func(ctx context.Context, tx *Tx) error {
	f := tx.DB.Flavor
	if err := tx.Exec(ctx,
		// What a built-in profile is for: 'admin', or NULL for the rest.
		AddColumnSQL("profiles", Column{Name: "builtin", Type: Text}, f),
		"UPDATE profiles SET name = name || ' (before the built-in Admin)' WHERE name = 'Admin'"); err != nil {
		return err
	}
	id := tx.DB.ID(db.NewID())
	now := tx.DB.Time(time.Now())
	if _, err := tx.ExecContext(ctx, `INSERT INTO profiles (id, name, description, permissions, require_mfa, builtin, created_at, updated_at)
		VALUES ($1, 'Admin', 'Administrators: they can see and change everything, including Setup', '{"objects":{},"fields":{}}', TRUE, 'admin', $2, $2)`,
		id, now); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE users SET profile_id = $1 WHERE is_admin = TRUE AND kind = 'person'`, id)
	return err
}}

// userPronouns lets each person say their pronouns and how to say their
// name. Pronouns come from the Person object's pronouns choices; NULL is
// not said.
var userPronouns = Migration{Name: "0015_user_pronouns", Prepare: func(ctx context.Context, tx *Tx) error {
	f := tx.DB.Flavor
	return tx.Exec(ctx,
		AddColumnSQL("users", Column{Name: "pronouns", Type: Text}, f),
		AddColumnSQL("users", Column{Name: "name_pronunciation", Type: Text}, f))
}}

// emailFiles lets a message carry files, such as a form entry's PDF on its
// confirmation: a file link with role email names the message it goes with.
var emailFiles = Migration{Name: "0016_email_files", Prepare: func(ctx context.Context, tx *Tx) error {
	f := tx.DB.Flavor
	return tx.Exec(ctx,
		AddColumnSQL("file_links", Column{Name: "email_message_id", Type: UUID, References: "email_messages", OnDelete: "CASCADE"}, f),
		`CREATE INDEX file_links_email ON file_links (email_message_id)`)
}}

// userGroups adds groups of people, which access rules share private records
// with. A group lists its people and the groups inside it (subgroups), both as JSON
// arrays of ids.
var userGroups = Migration{Name: "0017_user_groups", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Create(ctx, Table{Name: "user_groups", Unique: [][]string{{"name"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "name", Type: Text, Required: true},
		{Name: "description", Type: Text},
		{Name: "users", Type: JSON, Required: true},
		{Name: "subgroups", Type: JSON, Required: true},
	}, timestamps())})
}}

// scheduledJobs keeps what admins change about each background job (paused,
// a schedule of their own) and how its last run went. The jobs themselves
// come from the app and from plugins; a row appears once a job first runs.
var scheduledJobs = Migration{Name: "0018_scheduled_jobs", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Create(ctx, Table{Name: "scheduled_jobs", Unique: [][]string{{"job_id"}}, Columns: []Column{
		{Name: "job_id", Type: Text, Required: true},
		{Name: "paused", Type: Bool, Required: true, Default: "FALSE"},
		// schedule is an admin's own schedule; empty keeps the job's default.
		{Name: "schedule", Type: JSON},
		{Name: "last_started", Type: DateTime},
		{Name: "last_finished", Type: DateTime},
		{Name: "last_status", Type: Text},
		{Name: "last_error", Type: Text},
		{Name: "last_duration_ms", Type: Int},
		{Name: "next_run", Type: DateTime},
		{Name: "updated_at", Type: DateTime},
	}})
}}

// pluginConnections adds the keys plugins reach outside services with, and
// the actions they take there, such as a payment, whose expected values are
// locked when the action starts.
var pluginConnections = Migration{Name: "0019_plugin_connections", Prepare: func(ctx context.Context, tx *Tx) error {
	err := tx.Create(ctx, Table{Name: "plugin_connections", Unique: [][]string{{"plugin_id", "connection_id"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "plugin_id", Type: Text, Required: true},
		{Name: "connection_id", Type: Text, Required: true},
		// settings are the fields that aren't secret; secrets the others,
		// as one value sealed with the encryption key.
		{Name: "settings", Type: JSON, Required: true},
		{Name: "secrets", Type: Text, Required: true},
		// account_id is the account the keys belong to, as the plugin read
		// it when they were first saved. Keys for another account need an
		// administrator to confirm again.
		{Name: "account_id", Type: Text, Required: true},
		{Name: "account_name", Type: Text},
		// webhook_token is the secret part of the connection's webhook
		// address, sealed like secrets.
		{Name: "webhook_token", Type: Text, Required: true},
		{Name: "updated_by", Type: UUID},
	}, timestamps())}, Table{Name: "plugin_actions", Columns: columns([]Column{
		IDColumn,
		{Name: "plugin_id", Type: Text, Required: true},
		{Name: "connection_id", Type: Text, Required: true},
		{Name: "account_id", Type: Text, Required: true},
		// kind is what the action is, such as payment; status where it is.
		{Name: "kind", Type: Text, Required: true},
		{Name: "status", Type: Text, Required: true},
		// external_id is the service's id for it, once it has one.
		{Name: "external_id", Type: Text},
		// expected holds what MissionFlow asked for, such as the amount and
		// currency; actual what the service says happened.
		{Name: "expected", Type: JSON, Required: true},
		{Name: "actual", Type: JSON},
		// source says where it started: a form entry, with the form's version.
		{Name: "form_id", Type: UUID},
		{Name: "entry_id", Type: UUID},
		{Name: "form_version", Type: Text},
		// code is a fingerprint of the plugin's code that started it.
		{Name: "code", Type: Text, Required: true},
		{Name: "redirect_url", Type: Text},
		{Name: "steps", Type: JSON, Required: true},
		{Name: "error", Type: Text},
		{Name: "expires_at", Type: DateTime},
		// version goes up with each change, so two at once can't both win.
		{Name: "version", Type: Int, Required: true},
	}, timestamps())})
	if err != nil {
		return err
	}
	return tx.Exec(ctx,
		"CREATE INDEX plugin_actions_external_idx ON plugin_actions (plugin_id, connection_id, external_id)",
		"CREATE INDEX plugin_actions_status_idx ON plugin_actions (status, updated_at)",
		"CREATE INDEX plugin_actions_entry_idx ON plugin_actions (entry_id)",
		// is_enabled is an installed plugin turned on: its code runs. Plugins
		// installed before this stay on; built-in ones arrive off.
		AddColumnSQL("plugins", Column{Name: "is_enabled", Type: Bool, Required: true, Default: "TRUE"}, tx.DB.Flavor))
}}

// formAccessRules replaces the profiles that see a form's entries with
// access rules, which share them with groups, all or some, read or edit.
var formAccessRules = Migration{Name: "0020_form_access_rules", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx,
		AddColumnSQL("forms", Column{Name: "access_rules", Type: JSON, Required: true, Default: "'[]'"}, tx.DB.Flavor),
		"ALTER TABLE forms DROP COLUMN entry_profiles")
}}

// userLanguage lets each person choose which language the interface is in.
// NULL is not choosing: the browser's own setting decides, which is what
// everyone did before this column existed. The words themselves are in the
// app, not the database, so nothing here refers to a row that could go away.
var userLanguage = Migration{Name: "0021_user_language", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx, AddColumnSQL("users", Column{Name: "language", Type: Text}, tx.DB.Flavor))
}}

// translations holds the words administrators write for each language, one
// row a word, so people saving different words never undo each other's.
// changes counts how often a row was saved; a language's total is its stamp.
var translations = Migration{Name: "0022_translations", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Create(ctx, Table{Name: "translations", Unique: [][]string{{"language", "word_key"}}, Columns: []Column{
		{Name: "language", Type: Text, Required: true},
		{Name: "word_key", Type: Text, Required: true},
		{Name: "word", Type: Text, Required: true},
		// source is the English the word was written from.
		{Name: "source", Type: Text, Required: true},
		{Name: "reviewed", Type: Bool, Required: true, Default: "FALSE"},
		{Name: "changes", Type: Int, Required: true},
		{Name: "updated_at", Type: DateTime},
	}})
}}

// pluginShipped keeps each plugin's objects as its release defined them, to
// tell its fields from those an administrator added. NULL is a plugin
// installed before this, until the next check for updates reads its release.
var pluginShipped = Migration{Name: "0023_plugin_shipped", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx, AddColumnSQL("plugins", Column{Name: "shipped", Type: JSON}, tx.DB.Flavor))
}}

// passwordResets holds each request to reset a password by email. The code
// and the link's secret are kept only as signatures made with the server's
// key, and are missing until the email that carries them is sent. A request
// that is used or cancelled is closed rather than deleted, because how many
// one account made in the last hour is limited.
//
// An email's kind marks one MissionFlow sends about someone's own account.
var passwordResets = Migration{Name: "0024_password_resets", Prepare: func(ctx context.Context, tx *Tx) error {
	err := tx.Create(ctx, Table{Name: "password_resets", Columns: []Column{
		IDColumn,
		{Name: "user_id", Type: UUID, Required: true, References: "users", OnDelete: "CASCADE"},
		{Name: "message_id", Type: UUID, Required: true},
		{Name: "code_hash", Type: Text},
		{Name: "link_hash", Type: Text},
		{Name: "wrong_tries", Type: Int, Required: true, Default: "0"},
		{Name: "expires_at", Type: DateTime},
		{Name: "closed_at", Type: DateTime},
		{Name: "created_at", Type: DateTime, Required: true},
	}})
	if err != nil {
		return err
	}
	return tx.Exec(ctx,
		"CREATE INDEX password_resets_user_idx ON password_resets (user_id, created_at)",
		"CREATE INDEX password_resets_message_idx ON password_resets (message_id)",
		"CREATE INDEX password_resets_link_idx ON password_resets (link_hash)",
		AddColumnSQL("email_messages", Column{Name: "kind", Type: Text}, tx.DB.Flavor))
}}

// pluginServices adds what plugins need to work with outside services: the
// webhook calls already handled, so one sent twice runs once; the accounts
// elsewhere people sign in with; and the token that ties a reply to the
// email it answers.
var pluginServices = Migration{Name: "0025_plugin_services", Prepare: func(ctx context.Context, tx *Tx) error {
	err := tx.Create(ctx, Table{Name: "webhook_calls", Unique: [][]string{{"plugin_id", "connection_id", "call_key"}}, Columns: []Column{
		IDColumn,
		{Name: "plugin_id", Type: Text, Required: true},
		{Name: "connection_id", Type: Text, Required: true},
		// call_key is a hash of the service's id for the call, or of what
		// the call said.
		{Name: "call_key", Type: Text, Required: true},
		// attempt goes up each time the call is run again.
		{Name: "attempt", Type: Int, Required: true},
		{Name: "started_at", Type: DateTime, Required: true},
		{Name: "finished_at", Type: DateTime},
	}}, Table{Name: "user_sign_ins", Unique: [][]string{{"plugin_id", "issuer", "subject"}, {"plugin_id", "user_id"}}, Columns: []Column{
		IDColumn,
		{Name: "user_id", Type: UUID, Required: true, References: "users", OnDelete: "CASCADE"},
		{Name: "plugin_id", Type: Text, Required: true},
		// issuer is the provider, and subject its permanent id for the
		// person there. Together they are who may sign in as this user.
		{Name: "issuer", Type: Text, Required: true},
		{Name: "subject", Type: Text, Required: true},
		// account is what the person calls it, such as their email there.
		{Name: "account", Type: Text},
		{Name: "created_at", Type: DateTime, Required: true},
	}})
	if err != nil {
		return err
	}
	return tx.Exec(ctx,
		"CREATE INDEX webhook_calls_started_idx ON webhook_calls (started_at)",
		"CREATE INDEX user_sign_ins_user_idx ON user_sign_ins (user_id)",
		AddColumnSQL("email_messages", Column{Name: "reply_token", Type: Text}, tx.DB.Flavor),
		AddColumnSQL("email_messages", Column{Name: "reply_plugin", Type: Text}, tx.DB.Flavor),
		"CREATE INDEX email_messages_reply_idx ON email_messages (reply_token)")
}}

// resetLanguage keeps the language of the page a password reset was asked
// from, because its email is written later. NULL is English.
var resetLanguage = Migration{Name: "0026_reset_language", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx, AddColumnSQL("password_resets", Column{Name: "language", Type: Text}, tx.DB.Flavor))
}}

// temporaryPasswords is when a password someone else chose, or the server
// made up, stops working. NULL is one the person chose, and every password
// from before this.
var temporaryPasswords = Migration{Name: "0027_temporary_passwords", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx, AddColumnSQL("users", Column{Name: "password_expires_at", Type: DateTime}, tx.DB.Flavor))
}}

// sitePages keeps the public pages an administrator turned on, at the
// addresses they chose. An address is the table's key, so two pages, of
// one plugin or two, can never share one. One page may be the front page,
// which visitors who aren't signed in see at /.
var sitePages = Migration{Name: "0028_site_pages", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Create(ctx, Table{Name: "site_pages", Unique: [][]string{{"address"}, {"plugin_id", "page_id"}}, Columns: []Column{
		IDColumn,
		{Name: "address", Type: Text, Required: true},
		{Name: "plugin_id", Type: Text, Required: true},
		{Name: "page_id", Type: Text, Required: true},
		{Name: "is_front", Type: Bool, Required: true, Default: "FALSE"},
		{Name: "created_at", Type: DateTime},
	}})
}}

// emailAddresses lets email go out from more than an account's own address.
// An account is what signs in and sends; an address is a From people pick,
// sent through an account that is allowed to send as it. Each account's own
// address becomes the first address, for the same profiles, so nobody's
// choices change. An account can also let people send as themselves.
// Messages gain copies, blind copies, a From name of their own, and a
// format: markdown is sent as HTML with the words beside it.
var emailAddresses = Migration{Name: "0029_email_addresses", Prepare: func(ctx context.Context, tx *Tx) error {
	err := tx.Create(ctx, Table{Name: "email_addresses", Unique: [][]string{{"address"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "address", Type: Text, Required: true},
		{Name: "name", Type: Text},
		{Name: "account_id", Type: UUID, Required: true, References: "email_accounts", OnDelete: "CASCADE"},
		// allowed_profiles may send from the address; administrators always may.
		{Name: "allowed_profiles", Type: JSON, Required: true},
		{Name: "is_active", Type: Bool, Required: true, Default: "TRUE"},
		{Name: "created_by", Type: UUID},
	}, timestamps())})
	if err != nil {
		return err
	}
	f := tx.DB.Flavor
	if err := tx.Exec(ctx,
		AddColumnSQL("email_accounts", Column{Name: "send_as_users", Type: Bool, Required: true, Default: "FALSE"}, f),
		AddColumnSQL("email_accounts", Column{Name: "send_as_profiles", Type: JSON}, f),
		AddColumnSQL("email_messages", Column{Name: "from_name", Type: Text}, f),
		AddColumnSQL("email_messages", Column{Name: "cc_addresses", Type: Text}, f),
		AddColumnSQL("email_messages", Column{Name: "bcc_addresses", Type: Text}, f),
		AddColumnSQL("email_messages", Column{Name: "body_format", Type: Text}, f),
		"CREATE INDEX email_addresses_account_idx ON email_addresses (account_id)"); err != nil {
		return err
	}
	type account struct {
		id, address string
		name        *string
		profiles    string
		active      bool
		createdBy   *string
	}
	rows, err := db.List(ctx, tx, func(scan db.Scan) (account, error) {
		var a account
		var id, by db.NullID
		var name sql.NullString
		err := scan(&id, &a.address, &name, &a.profiles, &a.active, &by)
		a.id, a.createdBy = id.ID, by.Ptr()
		if name.Valid {
			a.name = &name.String
		}
		return a, err
	}, `SELECT id, from_address, from_name, allowed_profiles, is_active, created_by FROM email_accounts ORDER BY created_at`)
	if err != nil {
		return err
	}
	now := f.Time(time.Now())
	seen := map[string]bool{}
	for _, a := range rows {
		// Two accounts sending as one address: the older keeps it.
		key := strings.ToLower(a.address)
		if seen[key] {
			continue
		}
		seen[key] = true
		if _, err := tx.ExecContext(ctx, `INSERT INTO email_addresses (id, address, name, account_id, allowed_profiles,
			is_active, created_by, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)`,
			f.ID(db.NewID()), a.address, a.name, f.ID(a.id), a.profiles, a.active, optionalID(f, a.createdBy), now); err != nil {
			return err
		}
	}
	return nil
}}

func optionalID(f db.Flavor, id *string) any {
	if id == nil {
		return nil
	}
	return f.ID(*id)
}

// pinnedViews keeps the view each person pinned on each object's list, so
// the list opens on it on any device. It maps an object's API name to a
// view's id; a view deleted since is passed over.
var pinnedViews = Migration{Name: "0030_pinned_views", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx, AddColumnSQL("users", Column{Name: "pinned_views", Type: JSON}, tx.DB.Flavor))
}}

// pinnedSidebar renames users.pins, the pages each person pinned above their
// sidebar, to say which pins they are, now that people pin views as well.
var pinnedSidebar = Migration{Name: "0031_pinned_sidebar", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx, "ALTER TABLE users RENAME COLUMN pins TO pinned_sidebar")
}}

// fileStores lets a file's bytes live outside the database, in a store a
// storage plugin reaches. store names it; NULL is the database, where every
// file was before this. A file kept elsewhere has empty bytes here: the
// column stays required, which spares SQLite rebuilding the table. sealed
// says the store holds the bytes encrypted.
var fileStores = Migration{Name: "0032_file_stores", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx,
		AddColumnSQL("files", Column{Name: "store", Type: Text}, tx.DB.Flavor),
		AddColumnSQL("files", Column{Name: "sealed", Type: Bool, Required: true, Default: "FALSE"}, tx.DB.Flavor),
		"CREATE INDEX files_store_idx ON files (store)")
}}

// noPluginSignIn takes away signing in through a plugin: the outside
// accounts people were linked to, and what administrators chose for each
// plugin's sign-in. Plugins and their connections stay.
var noPluginSignIn = Migration{Name: "0033_no_plugin_sign_in", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx,
		`DROP TABLE user_sign_ins`,
		`DELETE FROM settings WHERE name LIKE 'signIn.%'`)
}}

// userSSO is the single sign-on provider each person signs in with, if any,
// and that provider's permanent id for them. Empty for password-only people.
var userSSO = Migration{Name: "0034_user_sso", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx,
		AddColumnSQL("users", Column{Name: "sso_connection_id", Type: Text}, tx.DB.Flavor),
		AddColumnSQL("users", Column{Name: "sso_subject", Type: Text}, tx.DB.Flavor),
		"CREATE UNIQUE INDEX users_sso_idx ON users (sso_connection_id, sso_subject)")
}}
