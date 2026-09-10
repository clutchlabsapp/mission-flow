import Fluent
import Vapor

/// A named bundle of permissions assigned to users.
final class Profile: Model, @unchecked Sendable {
    static let schema = "profiles"

    @ID(key: .id) var id: UUID?
    @Field(key: "name") var name: String
    @OptionalField(key: "description") var description: String?
    @Field(key: "permissions") var permissions: PermissionSet
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?
    @Timestamp(key: "updated_at", on: .update) var updatedAt: Date?

    init() {}

    init(id: UUID? = nil, name: String, description: String? = nil, permissions: PermissionSet = PermissionSet()) {
        self.id = id
        self.name = name
        self.description = description
        self.permissions = permissions
    }
}
