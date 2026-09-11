import Fluent
import SQLKit

/// The administrative and security audit trail. Like field history this is
/// never pruned.
struct AddAuditLog: AsyncMigration {
    func prepare(on database: Database) async throws {
        try await database.schema("audit_log")
            .field("id", .int64, .identifier(auto: true))
            .field("at", .datetime, .required)
            .field("actor_id", .uuid)
            .field("actor_email", .string)
            .field("action", .string, .required)
            .field("target_type", .string)
            .field("target_id", .string)
            .field("detail", .json, .required)
            .field("ip", .string)
            .create()

        guard let sql = database as? SQLDatabase else { return }
        try await sql.raw("ALTER TABLE audit_log ALTER COLUMN detail TYPE JSONB USING detail::jsonb").run()
        // The log is read newest-first, usually narrowed to one actor or action.
        try await sql.raw("CREATE INDEX audit_log_at_idx ON audit_log (id DESC)").run()
        try await sql.raw("CREATE INDEX audit_log_actor_idx ON audit_log (actor_id, id DESC)").run()
        try await sql.raw("CREATE INDEX audit_log_action_idx ON audit_log (action, id DESC)").run()
    }

    func revert(on database: Database) async throws {
        try await database.schema("audit_log").delete()
    }
}
