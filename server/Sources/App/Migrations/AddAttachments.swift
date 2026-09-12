import Fluent
import SQLKit

/// Files, and what they are attached to.
///
/// Two tables rather than one. A file is bytes with a hash; an attachment is a
/// link between those bytes and a record. The same policy PDF attached to forty
/// transactions is stored once and linked forty times, which is why the hash is
/// unique.
struct AddAttachments: AsyncMigration {
    func prepare(on database: any Database) async throws {
        try await database.schema("files")
            .id()
            // The content's own identity: two uploads of the same bytes are one
            // row, whoever uploaded them.
            .field("sha256", .string, .required)
            .field("bytes", .data, .required)
            .field("content_type", .string, .required)
            .field("size", .int, .required)
            .field("filename", .string, .required)
            .field("uploaded_by", .uuid)
            .field("created_at", .datetime)
            .unique(on: "sha256")
            .create()

        try await database.schema("attachments")
            .id()
            .field("file_id", .uuid, .required, .references("files", "id", onDelete: .cascade))
            .field("object_api_name", .string, .required)
            .field("record_id", .uuid, .required)
            // What the file is doing there: hung off the record, or referred to
            // from inside its content.
            .field("role", .string, .required)
            .field("position", .int, .required, .sql(.default(0)))
            .field("attached_by", .uuid)
            .field("created_at", .datetime)
            // The same file twice on the same record is a mistake, not a wish.
            .unique(on: "file_id", "record_id")
            .create()

        guard let sql = database as? SQLDatabase else { return }
        // Every read starts from a record: "what is attached to this one".
        try await sql.raw("CREATE INDEX attachments_record_idx ON attachments (object_api_name, record_id)").run()
        // And the reverse, for deciding who may download a file.
        try await sql.raw("CREATE INDEX attachments_file_idx ON attachments (file_id)").run()
    }

    func revert(on database: any Database) async throws {
        try await database.schema("attachments").delete()
        try await database.schema("files").delete()
    }
}
