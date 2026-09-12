import Fluent

/// One row holding the app's name, logo and palettes.
struct CreateBranding: AsyncMigration {
    func prepare(on database: any Database) async throws {
        try await database.schema("branding")
            .id()
            .field("app_name", .string, .required)
            .field("default_mode", .string, .required)
            .field("light", .json, .required)
            .field("dark", .json, .required)
            .field("logo", .data)
            .field("logo_type", .string)
            .field("updated_at", .datetime)
            .create()
    }

    func revert(on database: any Database) async throws {
        try await database.schema("branding").delete()
    }
}
