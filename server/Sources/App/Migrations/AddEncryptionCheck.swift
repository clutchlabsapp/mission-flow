import Fluent

/// One row: a known value sealed with the encryption key, so startup can tell
/// whether ENCRYPTION_KEY is the key the encrypted fields were written with.
struct AddEncryptionCheck: AsyncMigration {
    func prepare(on database: any Database) async throws {
        try await database.schema("encryption_check")
            .id()
            .field("value", .string, .required)
            .field("created_at", .datetime)
            .create()
    }

    func revert(on database: any Database) async throws {
        try await database.schema("encryption_check").delete()
    }
}
