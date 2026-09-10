import Fluent
import Vapor

final class User: Model, @unchecked Sendable {
    static let schema = "users"

    @ID(key: .id) var id: UUID?
    @Field(key: "email") var email: String
    @Field(key: "password_hash") var passwordHash: String
    @Field(key: "name") var name: String
    @Field(key: "is_admin") var isAdmin: Bool
    @Field(key: "is_active") var isActive: Bool
    @OptionalParent(key: "profile_id") var profile: Profile?
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?
    @Timestamp(key: "updated_at", on: .update) var updatedAt: Date?

    init() {}

    init(id: UUID? = nil, email: String, passwordHash: String, name: String, isAdmin: Bool = false, isActive: Bool = true, profileID: UUID? = nil) {
        self.id = id
        self.email = email.lowercased()
        self.passwordHash = passwordHash
        self.name = name
        self.isAdmin = isAdmin
        self.isActive = isActive
        self.$profile.id = profileID
    }
}

extension User {
    struct Public: Content {
        let id: UUID
        let email: String
        let name: String
        let isAdmin: Bool
        let isActive: Bool
        let profileID: UUID?
        let profileName: String?
    }

    func asPublic() -> Public {
        Public(
            id: id!,
            email: email,
            name: name,
            isAdmin: isAdmin,
            isActive: isActive,
            profileID: $profile.id,
            profileName: $profile.value??.name
        )
    }
}
