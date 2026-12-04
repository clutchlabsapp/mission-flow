package migrate

import "context"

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

// createSchema makes the fixed system tables. Custom objects never add
// tables: their records live in the shared records table as JSON.
var createSchema = Migration{Name: "App.CreateSchema", Prepare: func(ctx context.Context, tx *Tx) error {
	err := tx.Create(ctx,
		Table{Name: "profiles", Unique: [][]string{{"name"}}, Columns: columns([]Column{
			IDColumn,
			{Name: "name", Type: Text, Required: true},
			{Name: "description", Type: Text},
			{Name: "permissions", Type: JSON, Required: true},
		}, timestamps())},
		Table{Name: "users", Unique: [][]string{{"email"}}, Columns: columns([]Column{
			IDColumn,
			{Name: "email", Type: Text, Required: true},
			{Name: "password_hash", Type: Text, Required: true},
			{Name: "name", Type: Text, Required: true},
			{Name: "is_admin", Type: Bool, Required: true, Default: "FALSE"},
			{Name: "is_active", Type: Bool, Required: true, Default: "TRUE"},
			{Name: "profile_id", Type: UUID, References: "profiles", OnDelete: "SET NULL"},
		}, timestamps())},
		Table{Name: "user_sessions", Unique: [][]string{{"token"}}, Columns: []Column{
			IDColumn,
			{Name: "token", Type: Text, Required: true},
			{Name: "user_id", Type: UUID, Required: true, References: "users", OnDelete: "CASCADE"},
			{Name: "expires_at", Type: DateTime, Required: true},
			{Name: "created_at", Type: DateTime},
		}},
		Table{Name: "object_definitions", Unique: [][]string{{"api_name"}}, Columns: columns([]Column{
			IDColumn,
			{Name: "api_name", Type: Text, Required: true},
			{Name: "schema", Type: JSON, Required: true},
			{Name: "is_active", Type: Bool, Required: true, Default: "TRUE"},
		}, timestamps())},
		Table{Name: "records", Columns: []Column{
			IDColumn,
			{Name: "object_api_name", Type: Text, Required: true},
			{Name: "data", Type: JSON, Required: true},
			{Name: "owner_id", Type: UUID, References: "users", OnDelete: "SET NULL"},
			{Name: "created_by", Type: UUID},
			{Name: "updated_by", Type: UUID},
			{Name: "created_at", Type: DateTime},
			{Name: "updated_at", Type: DateTime},
			{Name: "deleted_at", Type: DateTime},
		}},
		Table{Name: "page_layouts", Columns: columns([]Column{
			IDColumn,
			{Name: "object_api_name", Type: Text, Required: true},
			{Name: "name", Type: Text, Required: true},
			{Name: "is_default", Type: Bool, Required: true, Default: "FALSE"},
			{Name: "definition", Type: JSON, Required: true},
		}, timestamps())},
		// Reports became views; CreateViews moves any rows over and drops it.
		Table{Name: "reports", Columns: columns([]Column{
			IDColumn,
			{Name: "name", Type: Text, Required: true},
			{Name: "description", Type: Text},
			{Name: "definition", Type: JSON, Required: true},
			{Name: "created_by", Type: UUID},
		}, timestamps())},
	)
	if err != nil {
		return err
	}
	// AddRecordIndexes replaces both straight away; they are made so the
	// steps stay the same as the Swift server's.
	return tx.Exec(ctx,
		"CREATE INDEX records_object_idx ON records (object_api_name) WHERE deleted_at IS NULL",
		"CREATE INDEX records_owner_idx ON records (owner_id)")
}}

// addRecordIndexes indexes the record lists as the app reads them.
var addRecordIndexes = Migration{Name: "App.AddRecordIndexes", Prepare: func(ctx context.Context, tx *Tx) error {
	flavor := tx.DB.Flavor
	return tx.Exec(ctx,
		// List views order by updated_at within an object.
		"CREATE INDEX IF NOT EXISTS records_object_updated_idx\n"+
			"ON records (object_api_name, "+Descending("updated_at", flavor)+")\n"+
			"WHERE deleted_at IS NULL",
		// Private objects add owner_id = me to every read.
		"CREATE INDEX IF NOT EXISTS records_object_owner_idx\n"+
			"ON records (object_api_name, owner_id)\n"+
			"WHERE deleted_at IS NULL",
		// An index only old Postgres databases had, which no query used.
		"DROP INDEX IF EXISTS records_data_gin",
		"DROP INDEX IF EXISTS records_object_idx",
		"DROP INDEX IF EXISTS records_owner_idx")
}}

// addSupportingIndexes indexes lookups outside the records table.
var addSupportingIndexes = Migration{Name: "App.AddSupportingIndexes", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx,
		"CREATE INDEX IF NOT EXISTS user_sessions_user_idx ON user_sessions (user_id)",
		"CREATE INDEX IF NOT EXISTS user_sessions_expires_idx ON user_sessions (expires_at)",
		"CREATE INDEX IF NOT EXISTS page_layouts_object_idx ON page_layouts (object_api_name)",
		"CREATE INDEX IF NOT EXISTS users_profile_idx ON users (profile_id)",
		"CREATE INDEX IF NOT EXISTS records_object_created_idx\n"+
			"ON records (object_api_name, "+Descending("created_at", tx.DB.Flavor)+")\n"+
			"WHERE deleted_at IS NULL")
}}
