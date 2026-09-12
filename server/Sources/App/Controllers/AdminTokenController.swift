import Fluent
import Vapor

/// Managing the bearer credentials integrations use to poll the event feed.
struct AdminTokenController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let tokens = routes.grouped("tokens")
        tokens.get(use: index)
        tokens.post(use: create)
        tokens.patch(":id", use: update)
        tokens.delete(":id", use: revoke)
    }

    struct TokenDTO: Content {
        let id: UUID
        let name: String
        let prefix: String
        let userId: UUID
        let userName: String?
        let userIsAdmin: Bool
        let isActive: Bool
        let expiresAt: Date?
        let lastUsedAt: Date?
        let createdAt: Date?
    }

    /// Returned once, at creation. The plaintext is not recoverable afterwards.
    struct CreatedTokenDTO: Content {
        let token: TokenDTO
        let plaintext: String
    }

    private func dto(_ token: ApiToken) throws -> TokenDTO {
        TokenDTO(
            id: try token.requireID(),
            name: token.name,
            prefix: token.prefix,
            userId: token.$user.id,
            userName: token.$user.value?.name,
            userIsAdmin: token.$user.value?.isAdmin ?? false,
            isActive: token.isActive,
            expiresAt: token.expiresAt,
            lastUsedAt: token.lastUsedAt,
            createdAt: token.createdAt
        )
    }

    func index(req: Request) async throws -> [TokenDTO] {
        try await ApiToken.query(on: req.db)
            .with(\.$user)
            .sort(\.$createdAt, .descending)
            .all()
            .map(dto)
    }

    struct CreateTokenInput: Content {
        let name: String
        /// The token acts as this user and inherits their profile.
        let userId: UUID
        let expiresAt: Date?
    }

    func create(req: Request) async throws -> CreatedTokenDTO {
        let ctx = try req.requireAdmin()
        let input = try req.content.decode(CreateTokenInput.self)
        let name = input.name.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !name.isEmpty else {
            throw Abort(.badRequest, reason: "Give the token a name so you can tell it apart later")
        }
        guard let user = try await User.query(on: req.db).filter(\.$id == input.userId).first() else {
            throw Abort(.badRequest, reason: "Unknown user")
        }
        guard user.isActive else {
            throw Abort(.badRequest, reason: "Cannot issue a token for a deactivated user")
        }

        let generated = ApiTokenGenerator.generate()
        let token = ApiToken(
            name: name,
            tokenHash: generated.hash,
            prefix: generated.prefix,
            userID: try user.requireID(),
            expiresAt: input.expiresAt,
            createdBy: ctx.userID
        )
        try await token.save(on: req.db)
        token.$user.value = user
        await req.audit(
            AuditAction.tokenCreated,
            target: "apiToken",
            targetID: try token.requireID().uuidString,
            detail: [
                "name": .string(token.name),
                "actsAs": .string(user.email),
                "actsAsIsAdmin": .bool(user.isAdmin),
            ]
        )
        return CreatedTokenDTO(token: try dto(token), plaintext: generated.plaintext)
    }

    struct UpdateTokenInput: Content {
        let name: String?
        let isActive: Bool?
        let expiresAt: Date?
    }

    func update(req: Request) async throws -> TokenDTO {
        let id = try req.parameters.require("id", as: UUID.self)
        guard let token = try await ApiToken.query(on: req.db).filter(\.$id == id).with(\.$user).first() else {
            throw Abort(.notFound, reason: "Token not found")
        }
        let input = try req.content.decode(UpdateTokenInput.self)
        if let name = input.name?.trimmingCharacters(in: .whitespacesAndNewlines), !name.isEmpty {
            token.name = name
        }
        if let isActive = input.isActive { token.isActive = isActive }
        if let expiresAt = input.expiresAt { token.expiresAt = expiresAt }
        try await token.save(on: req.db)
        await req.audit(
            AuditAction.tokenUpdated,
            target: "apiToken",
            targetID: id.uuidString,
            detail: ["name": .string(token.name), "isActive": .bool(token.isActive)]
        )
        return try dto(token)
    }

    func revoke(req: Request) async throws -> HTTPStatus {
        let id = try req.parameters.require("id", as: UUID.self)
        let name = try await ApiToken.find(id, on: req.db)?.name
        try await ApiToken.query(on: req.db).filter(\.$id == id).delete()
        await req.audit(
            AuditAction.tokenRevoked,
            target: "apiToken",
            targetID: id.uuidString,
            detail: name.map { ["name": .string($0)] } ?? [:]
        )
        return .noContent
    }
}
