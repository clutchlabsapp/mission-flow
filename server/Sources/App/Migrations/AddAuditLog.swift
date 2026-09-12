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
        let dialect = RecordDialect(sql)

        if dialect.usesBinaryJSON {
            try await sql.raw("ALTER TABLE audit_log ALTER COLUMN detail TYPE JSONB USING detail::jsonb").run()
        }
        // The log is read newest-first, usually narrowed to one actor or action.
        for (name, columns) in [
            ("audit_log_at_idx", dialect.descending("id")),
            ("audit_log_actor_idx", "actor_id, \(dialect.descending("id"))"),
            ("audit_log_action_idx", "action, \(dialect.descending("id"))"),
        ] {
            try await sql.raw("CREATE INDEX \(raw: name) ON audit_log (\(raw: columns))").run()
        }
    }

    func revert(on database: Database) async throws {
        try await database.schema("audit_log").delete()
    }
}
