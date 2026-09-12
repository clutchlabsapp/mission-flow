import Fluent
import SQLKit

/// The permanent audit trail of record changes. Unlike the event log this is
/// never pruned, and it is indexed for "what happened to this record" and "what
/// did this person change" rather than for a cursor scan.
struct AddFieldHistory: AsyncMigration {
    func prepare(on database: Database) async throws {
        try await database.schema("field_history")
            .field("id", .int64, .identifier(auto: true))
            .field("changed_at", .datetime, .required)
            .field("object_api_name", .string, .required)
            .field("record_id", .uuid, .required)
            .field("change_type", .string, .required)
            .field("field_api_name", .string)
            .field("delta", .json, .required)
            .field("actor_id", .uuid)
            .create()

        guard let sql = database as? SQLDatabase else { return }
        let dialect = RecordDialect(sql)

        if dialect.usesBinaryJSON {
            try await sql.raw("ALTER TABLE field_history ALTER COLUMN delta TYPE JSONB USING delta::jsonb").run()
        }
        // "Everything that happened to this record", newest first.
        try await sql.raw("""
            CREATE INDEX field_history_record_idx
            ON field_history (record_id, \(raw: dialect.descending("id")))
            """).run()
        // "Everything this person changed", and "when did this field last move".
        try await sql.raw("""
            CREATE INDEX field_history_actor_idx
            ON field_history (actor_id, \(raw: dialect.descending("changed_at")))
            """).run()
        try await sql.raw("""
            CREATE INDEX field_history_field_idx
            ON field_history (object_api_name, field_api_name, \(raw: dialect.descending("changed_at")))
            """).run()
    }

    func revert(on database: Database) async throws {
        try await database.schema("field_history").delete()
    }
}
