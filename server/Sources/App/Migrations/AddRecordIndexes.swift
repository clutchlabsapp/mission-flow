import Fluent
import SQLKit

/// Indexes for the access patterns the app actually emits, and removal of one
/// that served none of them.
///
/// Measured on 370k records (300k in a single object): the list-view page went
/// from 40 ms to 0.09 ms, and the GIN index — the largest on the table — had
/// taken zero scans while paying write cost on every insert.
struct AddRecordIndexes: AsyncMigration {
    func prepare(on database: Database) async throws {
        guard let sql = database as? SQLDatabase else { return }
        let dialect = RecordDialect(sql)

        // List views order by updated_at within an object. On Postgres the
        // NULLS LAST has to match the query's or the index is ignored; SQLite
        // rejects NULLS LAST in an index and sorts NULLs last under DESC anyway.
        try await sql.raw("""
            CREATE INDEX IF NOT EXISTS records_object_updated_idx
            ON records (object_api_name, \(raw: dialect.descending("updated_at")))
            WHERE deleted_at IS NULL
            """).run()

        // Private objects add `owner_id = $me` to every read.
        try await sql.raw("""
            CREATE INDEX IF NOT EXISTS records_object_owner_idx
            ON records (object_api_name, owner_id)
            WHERE deleted_at IS NULL
            """).run()

        // Only the multi-select `includes` filter emits containment, and even
        // that plans as a scan once object_api_name is in the predicate. The
        // index only ever existed on Postgres.
        if dialect.usesBinaryJSON {
            try await sql.raw("DROP INDEX IF EXISTS records_data_gin").run()
        }

        // Superseded by records_object_updated_idx, which leads on the same column.
        try await sql.raw("DROP INDEX IF EXISTS records_object_idx").run()
        try await sql.raw("DROP INDEX IF EXISTS records_owner_idx").run()
    }

    func revert(on database: Database) async throws {
        guard let sql = database as? SQLDatabase else { return }
        let dialect = RecordDialect(sql)
        try await sql.raw("CREATE INDEX IF NOT EXISTS records_object_idx ON records (object_api_name) WHERE deleted_at IS NULL").run()
        try await sql.raw("CREATE INDEX IF NOT EXISTS records_owner_idx ON records (owner_id)").run()
        if dialect.usesBinaryJSON {
            try await sql.raw("CREATE INDEX IF NOT EXISTS records_data_gin ON records USING GIN (data jsonb_path_ops)").run()
        }
        try await sql.raw("DROP INDEX IF EXISTS records_object_updated_idx").run()
        try await sql.raw("DROP INDEX IF EXISTS records_object_owner_idx").run()
    }
}
