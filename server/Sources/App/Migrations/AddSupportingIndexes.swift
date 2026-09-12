import Fluent
import SQLKit

/// Indexes for the lookups the app makes outside the records table, plus the
/// created_at counterpart of the list-view ordering index.
struct AddSupportingIndexes: AsyncMigration {
    private static func statements(for dialect: RecordDialect) -> [String] {
        [
        // Signing a user out everywhere, and deactivating them, delete by user.
        "CREATE INDEX IF NOT EXISTS user_sessions_user_idx ON user_sessions (user_id)",
        // Purging expired sessions, which nothing did before.
        "CREATE INDEX IF NOT EXISTS user_sessions_expires_idx ON user_sessions (expires_at)",
        // Read on nearly every metadata request.
        "CREATE INDEX IF NOT EXISTS page_layouts_object_idx ON page_layouts (object_api_name)",
        // The Profiles screen counts users per profile, and blocks deletion on it.
        "CREATE INDEX IF NOT EXISTS users_profile_idx ON users (profile_id)",
        // Sorting a list view by created date, mirroring records_object_updated_idx.
        """
        CREATE INDEX IF NOT EXISTS records_object_created_idx
        ON records (object_api_name, \(dialect.descending("created_at")))
        WHERE deleted_at IS NULL
        """,
        ]
    }

    private static let indexNames = [
        "user_sessions_user_idx", "user_sessions_expires_idx",
        "page_layouts_object_idx", "users_profile_idx", "records_object_created_idx",
    ]

    func prepare(on database: Database) async throws {
        guard let sql = database as? SQLDatabase else { return }
        for statement in Self.statements(for: RecordDialect(sql)) {
            try await sql.raw("\(raw: statement)").run()
        }
    }

    func revert(on database: Database) async throws {
        guard let sql = database as? SQLDatabase else { return }
        for name in Self.indexNames {
            try await sql.raw("DROP INDEX IF EXISTS \(raw: name)").run()
        }
    }
}
