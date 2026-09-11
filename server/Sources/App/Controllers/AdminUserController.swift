import Fluent
import Vapor

struct AdminUserController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let users = routes.grouped("users")
        users.get(use: index)
        users.post(use: create)
        users.patch(":id", use: update)

        let profiles = routes.grouped("profiles")
        profiles.get(use: listProfiles)
        profiles.post(use: createProfile)
        profiles.get(":id", use: showProfile)
        profiles.put(":id", use: updateProfile)
        profiles.delete(":id", use: deleteProfile)
    }

    // MARK: - Users

    func index(req: Request) async throws -> [User.Public] {
        try await User.query(on: req.db).with(\.$profile).sort(\.$email).all().map { $0.asPublic() }
    }

    struct CreateUserInput: Content {
        let email: String
        let name: String
        let password: String
        let isAdmin: Bool?
        let profileId: UUID?
    }

    func create(req: Request) async throws -> User.Public {
        let input = try req.content.decode(CreateUserInput.self)

        guard input.password.count >= 10 else {
            throw Abort(.badRequest, reason: "Password must be at least 10 characters")
        }
        guard try await User.query(on: req.db).filter(\.$email == input.email.lowercased()).count() == 0 else {
            throw Abort(.conflict, reason: "A user with that email already exists")
        }
        let user = User(
            email: input.email,
            passwordHash: try Bcrypt.hash(input.password),
            name: input.name,
            isAdmin: input.isAdmin ?? false,
            profileID: input.profileId
        )
        try await user.save(on: req.db)
        try await user.$profile.load(on: req.db)
        await req.audit(
            AuditAction.userCreated,
            target: "user",
            targetID: try user.requireID().uuidString,
            detail: [
                "email": .string(user.email),
                "isAdmin": .bool(user.isAdmin),
                "profile": .string(user.$profile.value??.name ?? "None"),
            ]
        )
        return user.asPublic()
    }

    struct UpdateUserInput: Content {
        let name: String?
        let password: String?
        let isAdmin: Bool?
        let isActive: Bool?
        let profileId: UUID?
    }

    func update(req: Request) async throws -> User.Public {
        let ctx = try req.requireAuth()
        let id = try req.parameters.require("id", as: UUID.self)
        guard let user = try await User.find(id, on: req.db) else {
            throw Abort(.notFound, reason: "User not found")
        }
        let input = try req.content.decode(UpdateUserInput.self)
        var changed: [String: JSONValue] = [:]
        if let name = input.name { user.name = name; changed["name"] = .string(name) }
        if let password = input.password {
            guard password.count >= 10 else {
                throw Abort(.badRequest, reason: "Password must be at least 10 characters")
            }
            user.passwordHash = try Bcrypt.hash(password)
            try await UserSession.query(on: req.db).filter(\.$user.$id == id).delete()
            // The fact of a reset is auditable; the password is never stored.
            changed["passwordReset"] = .bool(true)
        }
        if let profileId = input.profileId {
            user.$profile.id = profileId
            changed["profile"] = .string(
                try await Profile.find(profileId, on: req.db)?.name ?? profileId.uuidString
            )
        }
        // An admin cannot lock themselves out.
        if let isAdmin = input.isAdmin {
            guard id != ctx.userID || isAdmin else {
                throw Abort(.badRequest, reason: "You cannot remove your own admin access")
            }
            user.isAdmin = isAdmin
            changed["isAdmin"] = .bool(isAdmin)
        }
        if let isActive = input.isActive {
            guard id != ctx.userID || isActive else {
                throw Abort(.badRequest, reason: "You cannot deactivate yourself")
            }
            user.isActive = isActive
            changed["isActive"] = .bool(isActive)
            if !isActive {
                try await UserSession.query(on: req.db).filter(\.$user.$id == id).delete()
            }
        }
        try await user.save(on: req.db)
        try await user.$profile.load(on: req.db)
        await req.audit(
            AuditAction.userUpdated,
            target: "user",
            targetID: id.uuidString,
            detail: changed.merging(["email": .string(user.email)]) { current, _ in current }
        )
        return user.asPublic()
    }

    // MARK: - Profiles

    struct ProfileDTO: Content {
        let id: UUID
        let name: String
        let description: String?
        let permissions: PermissionSet
        let userCount: Int
    }

    func listProfiles(req: Request) async throws -> [ProfileDTO] {
        let profiles = try await Profile.query(on: req.db).sort(\.$name).all()
        var result: [ProfileDTO] = []
        for profile in profiles {
            let id = try profile.requireID()
            let count = try await User.query(on: req.db).filter(\.$profile.$id == id).count()
            result.append(ProfileDTO(id: id, name: profile.name, description: profile.description, permissions: profile.permissions, userCount: count))
        }
        return result
    }

    func showProfile(req: Request) async throws -> ProfileDTO {
        let profile = try await findProfile(req: req)
        let id = try profile.requireID()
        let count = try await User.query(on: req.db).filter(\.$profile.$id == id).count()
        return ProfileDTO(id: id, name: profile.name, description: profile.description, permissions: profile.permissions, userCount: count)
    }

    struct ProfileInput: Content {
        let name: String
        let description: String?
        let permissions: PermissionSet
    }

    func createProfile(req: Request) async throws -> ProfileDTO {
        let input = try req.content.decode(ProfileInput.self)
        let profile = Profile(name: input.name, description: input.description, permissions: input.permissions)
        try await profile.save(on: req.db)
        await req.audit(
            AuditAction.profileCreated,
            target: "profile",
            targetID: try profile.requireID().uuidString,
            detail: ["name": .string(profile.name)]
        )
        return ProfileDTO(id: try profile.requireID(), name: profile.name, description: profile.description, permissions: profile.permissions, userCount: 0)
    }

    func updateProfile(req: Request) async throws -> ProfileDTO {
        let profile = try await findProfile(req: req)
        let input = try req.content.decode(ProfileInput.self)
        profile.name = input.name
        profile.description = input.description
        profile.permissions = input.permissions
        try await profile.save(on: req.db)
        // The whole permission set, not a diff: "what could this profile do
        // after the change" is the question asked of a permissions audit, and
        // profile edits are rare enough to afford it.
        await req.audit(
            AuditAction.profileUpdated,
            target: "profile",
            targetID: try profile.requireID().uuidString,
            detail: [
                "name": .string(profile.name),
                "permissions": permissionDetail(profile.permissions),
            ]
        )
        return try await showProfile(req: req)
    }

    func deleteProfile(req: Request) async throws -> HTTPStatus {
        let profile = try await findProfile(req: req)
        let id = try profile.requireID()
        guard try await User.query(on: req.db).filter(\.$profile.$id == id).count() == 0 else {
            throw Abort(.conflict, reason: "Reassign this profile's users before deleting it")
        }
        try await profile.delete(on: req.db)
        await req.audit(
            AuditAction.profileDeleted,
            target: "profile",
            targetID: id.uuidString,
            detail: ["name": .string(profile.name)]
        )
        return .noContent
    }

    /// Renders a permission set as plain JSON for the audit detail.
    private func permissionDetail(_ permissions: PermissionSet) -> JSONValue {
        var objects: [String: JSONValue] = [:]
        for (apiName, permission) in permissions.objects {
            var granted: [JSONValue] = []
            if permission.create { granted.append(.string("create")) }
            if permission.read { granted.append(.string("read")) }
            if permission.edit { granted.append(.string("edit")) }
            if permission.delete { granted.append(.string("delete")) }
            if permission.viewAll { granted.append(.string("viewAll")) }
            if permission.modifyAll { granted.append(.string("modifyAll")) }
            guard !granted.isEmpty else { continue }
            objects[apiName] = .array(granted)
        }
        var detail: [String: JSONValue] = ["objects": .object(objects)]
        let restricted = permissions.fields.filter { $0.value != .edit }
        if !restricted.isEmpty {
            detail["fields"] = .object(restricted.mapValues { .string($0.rawValue) })
        }
        return .object(detail)
    }

    private func findProfile(req: Request) async throws -> Profile {
        let id = try req.parameters.require("id", as: UUID.self)
        guard let profile = try await Profile.find(id, on: req.db) else {
            throw Abort(.notFound, reason: "Profile not found")
        }
        return profile
    }
}
