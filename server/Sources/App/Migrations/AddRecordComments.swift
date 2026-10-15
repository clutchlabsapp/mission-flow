import Fluent
import SQLKit

/// A comment feed on every record, and the records each comment mentions.
///
/// Mentions get their own table so "what mentions this record" is an indexed
/// lookup rather than a scan of every comment body.
struct AddRecordComments: AsyncMigration {
    func prepare(on database: any Database) async throws {
        try await database.schema("record_comments")
            .id()
            .field("object_api_name", .string, .required)
            .field("record_id", .uuid, .required)
            .field("body", .string, .required)
            .field("author_id", .uuid)
            .field("created_at", .datetime)
            .create()

        try await database.schema("comment_mentions")
            .id()
            .field("comment_id", .uuid, .required, .references("record_comments", "id", onDelete: .cascade))
            .field("object_api_name", .string, .required)
            .field("record_id", .uuid, .required)
            .create()

        guard let sql = database as? SQLDatabase else { return }
        try await sql.raw("CREATE INDEX record_comments_record_idx ON record_comments (object_api_name, record_id, created_at)").run()
        try await sql.raw("CREATE INDEX comment_mentions_record_idx ON comment_mentions (object_api_name, record_id)").run()
        try await sql.raw("CREATE INDEX comment_mentions_comment_idx ON comment_mentions (comment_id)").run()
    }

    func revert(on database: any Database) async throws {
        try await database.schema("comment_mentions").delete()
        try await database.schema("record_comments").delete()
    }
}
