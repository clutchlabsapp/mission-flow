import Fluent
import SQLKit

/// Creates the fixed system tables. Custom objects never add tables — their
/// records live in the shared `records` table as JSONB.
struct CreateSchema: AsyncMigration {
    func prepare(on database: Database) async throws {
        try await database.schema("profiles")
            .id()
            .field("name", .string, .required)
            .field("description", .string)
            .field("permissions", .json, .required)
            .field("created_at", .datetime)
            .field("updated_at", .datetime)
            .unique(on: "name")
            .create()

        try await database.schema("users")
            .id()
            .field("email", .string, .required)
            .field("password_hash", .string, .required)
            .field("name", .string, .required)
            .field("is_admin", .bool, .required, .sql(.default(false)))
            .field("is_active", .bool, .required, .sql(.default(true)))
            .field("profile_id", .uuid, .references("profiles", "id", onDelete: .setNull))
            .field("created_at", .datetime)
            .field("updated_at", .datetime)
            .unique(on: "email")
            .create()

        try await database.schema("user_sessions")
            .id()
            .field("token", .string, .required)
            .field("user_id", .uuid, .required, .references("users", "id", onDelete: .cascade))
            .field("expires_at", .datetime, .required)
            .field("created_at", .datetime)
            .unique(on: "token")
            .create()

        try await database.schema("object_definitions")
            .id()
            .field("api_name", .string, .required)
            .field("schema", .json, .required)
            .field("is_active", .bool, .required, .sql(.default(true)))
            .field("created_at", .datetime)
            .field("updated_at", .datetime)
            .unique(on: "api_name")
            .create()

        try await database.schema("records")
            .id()
            .field("object_api_name", .string, .required)
            .field("data", .json, .required)
            .field("owner_id", .uuid, .references("users", "id", onDelete: .setNull))
            .field("created_by", .uuid)
            .field("updated_by", .uuid)
            .field("created_at", .datetime)
            .field("updated_at", .datetime)
            .field("deleted_at", .datetime)
            .create()

        try await database.schema("page_layouts")
            .id()
            .field("object_api_name", .string, .required)
            .field("name", .string, .required)
            .field("is_default", .bool, .required, .sql(.default(false)))
            .field("definition", .json, .required)
            .field("created_at", .datetime)
            .field("updated_at", .datetime)
            .create()

        try await database.schema("reports")
            .id()
            .field("name", .string, .required)
            .field("description", .string)
            .field("definition", .json, .required)
            .field("created_by", .uuid)
            .field("created_at", .datetime)
            .field("updated_at", .datetime)
            .create()

        guard let sql = database as? SQLDatabase else { return }
        let dialect = RecordDialect(sql)

        // Postgres stores the blob as JSONB; SQLite keeps JSON as text, which
        // its JSON functions read natively.
        if dialect.usesBinaryJSON {
            try await sql.raw("ALTER TABLE records ALTER COLUMN data TYPE JSONB USING data::jsonb").run()
        }
        try await sql.raw("CREATE INDEX records_object_idx ON records (object_api_name) WHERE deleted_at IS NULL").run()
        try await sql.raw("CREATE INDEX records_owner_idx ON records (owner_id)").run()
    }

    func revert(on database: Database) async throws {
        // `reports` is gone once CreateViews has run, and a later migration
        // may have taken others with it, so a missing table is not a failure.
        for table in ["reports", "page_layouts", "records", "object_definitions", "user_sessions", "users", "profiles"] {
            if let sql = database as? SQLDatabase {
                try await sql.raw("DROP TABLE IF EXISTS \(raw: table)").run()
            } else {
                try await database.schema(table).delete()
            }
        }
    }
}
