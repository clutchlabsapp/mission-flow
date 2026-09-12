import Fluent
import SQLKit

/// The event log: an append-only feed of record changes that integrations poll
/// by cursor. Pruned on a retention window, so it is a delivery queue and not
/// the audit trail.
struct AddEventLog: AsyncMigration {
    func prepare(on database: Database) async throws {
        try await database.schema("events")
            .field("id", .int64, .identifier(auto: true))
            .field("occurred_at", .datetime, .required)
            .field("object_api_name", .string, .required)
            .field("type", .string, .required)
            .field("record_id", .uuid, .required)
            .field("actor_id", .uuid)
            .field("owner_id", .uuid)
            .field("data", .json, .required)
            .field("prior", .json)
            .create()

        guard let sql = database as? SQLDatabase else { return }
        let dialect = RecordDialect(sql)

        // Postgres stores the blobs as JSONB; SQLite keeps JSON as text.
        if dialect.usesBinaryJSON {
            try await sql.raw("ALTER TABLE events ALTER COLUMN data TYPE JSONB USING data::jsonb").run()
            try await sql.raw("ALTER TABLE events ALTER COLUMN prior TYPE JSONB USING prior::jsonb").run()
        }
        // Consumers page by id filtered to the objects they care about.
        try await sql.raw("CREATE INDEX events_object_id_idx ON events (object_api_name, id)").run()
        // Pruning scans by age.
        try await sql.raw("CREATE INDEX events_occurred_idx ON events (occurred_at)").run()
    }

    func revert(on database: Database) async throws {
        try await database.schema("events").delete()
    }
}
