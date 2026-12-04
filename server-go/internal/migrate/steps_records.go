package migrate

import "context"

// addAttachments makes files and the links to what they are attached to. A
// file is bytes with a hash, stored once however often it is attached.
var addAttachments = Migration{Name: "App.AddAttachments", Prepare: func(ctx context.Context, tx *Tx) error {
	err := tx.Create(ctx,
		Table{Name: "files", Unique: [][]string{{"sha256"}}, Columns: []Column{
			IDColumn,
			{Name: "sha256", Type: Text, Required: true},
			{Name: "bytes", Type: Bytes, Required: true},
			{Name: "content_type", Type: Text, Required: true},
			{Name: "size", Type: Int, Required: true},
			{Name: "filename", Type: Text, Required: true},
			{Name: "uploaded_by", Type: UUID},
			{Name: "created_at", Type: DateTime},
		}},
		Table{Name: "attachments", Unique: [][]string{{"file_id", "record_id"}}, Columns: []Column{
			IDColumn,
			{Name: "file_id", Type: UUID, Required: true, References: "files", OnDelete: "CASCADE"},
			{Name: "object_api_name", Type: Text, Required: true},
			{Name: "record_id", Type: UUID, Required: true},
			{Name: "role", Type: Text, Required: true},
			{Name: "position", Type: Int, Required: true, Default: "0"},
			{Name: "attached_by", Type: UUID},
			{Name: "created_at", Type: DateTime},
		}},
	)
	if err != nil {
		return err
	}
	return tx.Exec(ctx,
		"CREATE INDEX attachments_record_idx ON attachments (object_api_name, record_id)",
		"CREATE INDEX attachments_file_idx ON attachments (file_id)")
}}

// addDeleteBatches marks every row one delete removed with the same batch,
// the id of the record that was asked for, so an undo restores them together.
var addDeleteBatches = Migration{Name: "App.AddDeleteBatches", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Exec(ctx,
		AddColumnSQL("records", Column{Name: "delete_batch", Type: UUID}, tx.DB.Flavor),
		// The recycle bin reads the deleted half of the table.
		"CREATE INDEX records_deleted_idx ON records (deleted_at DESC, object_api_name)\n"+
			"WHERE deleted_at IS NOT NULL")
}}

// addRecordComments makes comments on records, and the records each mentions.
var addRecordComments = Migration{Name: "App.AddRecordComments", Prepare: func(ctx context.Context, tx *Tx) error {
	err := tx.Create(ctx,
		Table{Name: "record_comments", Columns: []Column{
			IDColumn,
			{Name: "object_api_name", Type: Text, Required: true},
			{Name: "record_id", Type: UUID, Required: true},
			{Name: "body", Type: Text, Required: true},
			{Name: "author_id", Type: UUID},
			{Name: "created_at", Type: DateTime},
		}},
		Table{Name: "comment_mentions", Columns: []Column{
			IDColumn,
			{Name: "comment_id", Type: UUID, Required: true, References: "record_comments", OnDelete: "CASCADE"},
			{Name: "object_api_name", Type: Text, Required: true},
			{Name: "record_id", Type: UUID, Required: true},
		}},
	)
	if err != nil {
		return err
	}
	return tx.Exec(ctx,
		"CREATE INDEX record_comments_record_idx ON record_comments (object_api_name, record_id, created_at)",
		"CREATE INDEX comment_mentions_record_idx ON comment_mentions (object_api_name, record_id)",
		"CREATE INDEX comment_mentions_comment_idx ON comment_mentions (comment_id)")
}}

// addEncryptionCheck holds one known value sealed with the encryption key, so
// startup can tell whether ENCRYPTION_KEY is the key fields were written with.
var addEncryptionCheck = Migration{Name: "App.AddEncryptionCheck", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Create(ctx, Table{Name: "encryption_check", Columns: []Column{
		IDColumn,
		{Name: "value", Type: Text, Required: true},
		{Name: "created_at", Type: DateTime},
	}})
}}
