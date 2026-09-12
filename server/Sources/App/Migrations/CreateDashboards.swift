import Fluent

/// Dashboards: a page of tiles, each one a saved view drawn as a figure.
struct CreateDashboards: AsyncMigration {
    func prepare(on database: any Database) async throws {
        try await database.schema("dashboards")
            .id()
            .field("name", .string, .required)
            .field("description", .string)
            .field("tiles", .json, .required)
            .field("visibility", .string, .required)
            .field("visible_to_profiles", .array(of: .uuid), .required)
            .field("created_by", .uuid)
            .field("created_at", .datetime)
            .field("updated_at", .datetime)
            .create()
    }

    func revert(on database: any Database) async throws {
        try await database.schema("dashboards").delete()
    }
}
