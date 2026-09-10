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
        if let name = input.name { user.name = name }
        if let password = input.password {
            guard password.count >= 10 else {
                throw Abort(.badRequest, reason: "Password must be at least 10 characters")
            }
            user.passwordHash = try Bcrypt.hash(password)
            try await UserSession.query(on: req.db).filter(\.$user.$id == id).delete()
        }
        if let profileId = input.profileId { user.$profile.id = profileId }
        // An admin cannot lock themselves out.
        if let isAdmin = input.isAdmin {
            guard id != ctx.userID || isAdmin else {
                throw Abort(.badRequest, reason: "You cannot remove your own admin access")
            }
            user.isAdmin = isAdmin
        }
        if let isActive = input.isActive {
            guard id != ctx.userID || isActive else {
                throw Abort(.badRequest, reason: "You cannot deactivate yourself")
            }
            user.isActive = isActive
            if !isActive {
                try await UserSession.query(on: req.db).filter(\.$user.$id == id).delete()
            }
        }
        try await user.save(on: req.db)
        try await user.$profile.load(on: req.db)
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
        return ProfileDTO(id: try profile.requireID(), name: profile.name, description: profile.description, permissions: profile.permissions, userCount: 0)
    }

    func updateProfile(req: Request) async throws -> ProfileDTO {
        let profile = try await findProfile(req: req)
        let input = try req.content.decode(ProfileInput.self)
        profile.name = input.name
        profile.description = input.description
        profile.permissions = input.permissions
        try await profile.save(on: req.db)
        return try await showProfile(req: req)
    }

    func deleteProfile(req: Request) async throws -> HTTPStatus {
        let profile = try await findProfile(req: req)
        let id = try profile.requireID()
        guard try await User.query(on: req.db).filter(\.$profile.$id == id).count() == 0 else {
            throw Abort(.conflict, reason: "Reassign this profile's users before deleting it")
        }
        try await profile.delete(on: req.db)
        return .noContent
    }

    private func findProfile(req: Request) async throws -> Profile {
        let id = try req.parameters.require("id", as: UUID.self)
        guard let profile = try await Profile.find(id, on: req.db) else {
            throw Abort(.notFound, reason: "Profile not found")
        }
        return profile
    }
}
