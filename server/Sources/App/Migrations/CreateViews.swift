import Fluent
import SQLKit
import Vapor

/// Reports become views: the same saved definition now also drives an object's
/// list screen, so the table gains an object, a visibility and a default flag.
struct CreateViews: AsyncMigration {
    func prepare(on database: any Database) async throws {
        try await database.schema("views")
            .id()
            .field("name", .string, .required)
            .field("description", .string)
            .field("object_api_name", .string, .required)
            .field("definition", .json, .required)
            .field("visibility", .string, .required)
            .field("visible_to_profiles", .array(of: .uuid), .required)
            .field("is_default", .bool, .required, .sql(.default(false)))
            .field("created_by", .uuid)
            .field("created_at", .datetime)
            .field("updated_at", .datetime)
            .create()

        guard let sql = database as? SQLDatabase else { return }
        try await sql.raw("CREATE INDEX views_object_idx ON views (object_api_name)").run()

        // Saved reports keep working: each becomes a shared view of the object
        // it already named. Decoding in Swift rather than in SQL keeps this the
        // same on both engines.
        let rows = try await sql.raw("SELECT id, name, description, definition, created_by FROM reports").all()
        for row in rows {
            let definition = try row.decode(column: "definition", as: ViewDef.self)
            let view = SavedView(
                id: try row.decode(column: "id", as: UUID.self),
                name: try row.decode(column: "name", as: String.self),
                description: try? row.decode(column: "description", as: String.self),
                definition: definition,
                visibility: .shared,
                createdBy: try? row.decode(column: "created_by", as: UUID.self)
            )
            try await view.create(on: database)
        }
        try await database.schema("reports").delete()

        // Objects that already exist get the view their list screen now runs,
        // seeded with the columns their layout named.
        try await DefaultViewService.ensureAll(on: database)
    }

    func revert(on database: any Database) async throws {
        try await database.schema("views").delete()
    }
}
