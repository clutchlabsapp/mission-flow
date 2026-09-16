import Fluent
import SQLKit

/// One delete, one batch.
///
/// Deleting a record can take children with it, and an undo that brought back
/// only the record you clicked would hand back a group stripped of its
/// memberships. Every row a single delete removes carries the same
/// `delete_batch`, and the batch is the id of the record the delete was asked
/// for — so the row where `delete_batch = id` is the one a person deleted, and
/// the rest are what went with it.
struct AddDeleteBatches: AsyncMigration {
    func prepare(on database: Database) async throws {
        try await database.schema("records").field("delete_batch", .uuid).update()

        guard let sql = database as? SQLDatabase else { return }
        // The recycle bin reads the opposite half of the table from everything
        // else, so it gets the opposite partial index.
        try await sql.raw("""
            CREATE INDEX records_deleted_idx ON records (deleted_at DESC, object_api_name)
            WHERE deleted_at IS NOT NULL
            """).run()
    }

    func revert(on database: Database) async throws {
        if let sql = database as? SQLDatabase {
            try await sql.raw("DROP INDEX IF EXISTS records_deleted_idx").run()
        }
        try await database.schema("records").deleteField("delete_batch").update()
    }
}
