package migrate

import "context"

// addEventLog makes the feed of record changes integrations poll by cursor.
// It is pruned, so it is a delivery queue, not the audit trail.
var addEventLog = Migration{Name: "App.AddEventLog", Prepare: func(ctx context.Context, tx *Tx) error {
	err := tx.Create(ctx, Table{Name: "events", Columns: []Column{
		{Name: "id", Type: Identity},
		{Name: "occurred_at", Type: DateTime, Required: true},
		{Name: "object_api_name", Type: Text, Required: true},
		{Name: "type", Type: Text, Required: true},
		{Name: "record_id", Type: UUID, Required: true},
		{Name: "actor_id", Type: UUID},
		{Name: "owner_id", Type: UUID},
		{Name: "data", Type: JSON, Required: true},
		{Name: "prior", Type: JSON},
	}})
	if err != nil {
		return err
	}
	return tx.Exec(ctx,
		// Consumers page by id, narrowed to the objects they follow.
		"CREATE INDEX events_object_id_idx ON events (object_api_name, id)",
		// Pruning scans by age.
		"CREATE INDEX events_occurred_idx ON events (occurred_at)")
}}

// addAPITokens makes the bearer credentials integrations use.
var addAPITokens = Migration{Name: "App.AddApiTokens", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Create(ctx, Table{Name: "api_tokens", Unique: [][]string{{"token_hash"}}, Columns: columns([]Column{
		IDColumn,
		{Name: "name", Type: Text, Required: true},
		{Name: "token_hash", Type: Text, Required: true},
		{Name: "prefix", Type: Text, Required: true},
		{Name: "user_id", Type: UUID, Required: true, References: "users", OnDelete: "CASCADE"},
		{Name: "is_active", Type: Bool, Required: true, Default: "TRUE"},
		{Name: "expires_at", Type: DateTime},
		{Name: "last_used_at", Type: DateTime},
		{Name: "created_by", Type: UUID},
	}, timestamps())})
}}

// addFieldHistory makes the permanent trail of record changes, indexed for
// "what happened to this record" and "what did this person change".
var addFieldHistory = Migration{Name: "App.AddFieldHistory", Prepare: func(ctx context.Context, tx *Tx) error {
	err := tx.Create(ctx, Table{Name: "field_history", Columns: []Column{
		{Name: "id", Type: Identity},
		{Name: "changed_at", Type: DateTime, Required: true},
		{Name: "object_api_name", Type: Text, Required: true},
		{Name: "record_id", Type: UUID, Required: true},
		{Name: "change_type", Type: Text, Required: true},
		{Name: "field_api_name", Type: Text},
		{Name: "delta", Type: JSON, Required: true},
		{Name: "actor_id", Type: UUID},
	}})
	if err != nil {
		return err
	}
	flavor := tx.DB.Flavor
	return tx.Exec(ctx,
		"CREATE INDEX field_history_record_idx\nON field_history (record_id, "+Descending("id", flavor)+")",
		"CREATE INDEX field_history_actor_idx\nON field_history (actor_id, "+Descending("changed_at", flavor)+")",
		"CREATE INDEX field_history_field_idx\nON field_history (object_api_name, field_api_name, "+Descending("changed_at", flavor)+")")
}}

// addAuditLog makes the administrative and security trail. Never pruned.
var addAuditLog = Migration{Name: "App.AddAuditLog", Prepare: func(ctx context.Context, tx *Tx) error {
	err := tx.Create(ctx, Table{Name: "audit_log", Columns: []Column{
		{Name: "id", Type: Identity},
		{Name: "at", Type: DateTime, Required: true},
		{Name: "actor_id", Type: UUID},
		{Name: "actor_email", Type: Text},
		{Name: "action", Type: Text, Required: true},
		{Name: "target_type", Type: Text},
		{Name: "target_id", Type: Text},
		{Name: "detail", Type: JSON, Required: true},
		{Name: "ip", Type: Text},
	}})
	if err != nil {
		return err
	}
	// Read newest first, usually narrowed to one person or action.
	newest := Descending("id", tx.DB.Flavor)
	return tx.Exec(ctx,
		"CREATE INDEX audit_log_at_idx ON audit_log ("+newest+")",
		"CREATE INDEX audit_log_actor_idx ON audit_log (actor_id, "+newest+")",
		"CREATE INDEX audit_log_action_idx ON audit_log (action, "+newest+")")
}}
