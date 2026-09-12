import Fluent
import Vapor

extension User: Authenticatable {}

let sessionCookieName = "mf_session"

/// Resolved identity for the current request, whether it arrived on a browser
/// cookie or an API token. A token acts as its bound user, so everything
/// downstream treats the two identically.
struct AuthContext: Sendable {
    let userID: UUID
    let name: String
    let email: String
    let isAdmin: Bool
    /// Which profile the user carries, for views shared with named profiles.
    let profileID: UUID?
    let permissions: PermissionSet
    /// Set when the caller authenticated with an API token rather than a session.
    var tokenID: UUID? = nil

    var isToken: Bool { tokenID != nil }

    /// Admins bypass the permission set entirely.
    func object(_ apiName: String) -> ObjectPermission {
        isAdmin ? .full : permissions.object(apiName)
    }

    func fieldAccess(object: String, field: String) -> FieldAccess {
        isAdmin ? .edit : permissions.fieldAccess(object: object, field: field)
    }
}

private struct AuthContextKey: StorageKey {
    typealias Value = AuthContext
}

extension Request {
    var authContext: AuthContext? {
        get { storage[AuthContextKey.self] }
        set { storage[AuthContextKey.self] = newValue }
    }

    /// The signed-in user, or a 401.
    func requireAuth() throws -> AuthContext {
        guard let ctx = storage[AuthContextKey.self] else {
            throw Abort(.unauthorized, reason: "Not signed in")
        }
        return ctx
    }

    func requireAdmin() throws -> AuthContext {
        let ctx = try requireAuth()
        guard ctx.isAdmin else {
            throw Abort(.forbidden, reason: "Administrator access required")
        }
        return ctx
    }
}

/// Establishes the caller's identity from either a session cookie or an
/// `Authorization: Bearer` API token. Neither is required here — the
/// `RequireAuth` middleware decides which routes insist on one.
struct AuthenticationMiddleware: AsyncMiddleware {
    func respond(to request: Request, chainingTo next: AsyncResponder) async throws -> Response {
        if let context = try await tokenContext(request) {
            request.storage[AuthContextKey.self] = context
        } else if let context = try await sessionContext(request) {
            request.storage[AuthContextKey.self] = context
        }
        return try await next.respond(to: request)
    }

    private func sessionContext(_ request: Request) async throws -> AuthContext? {
        guard let token = request.cookies[sessionCookieName]?.string,
              let session = try await UserSession.query(on: request.db)
                  .filter(\.$token == token)
                  .first() else {
            return nil
        }
        if session.isExpired {
            try await session.delete(on: request.db)
            return nil
        }
        guard let user = try await User.query(on: request.db)
            .filter(\.$id == session.$user.id)
            .with(\.$profile)
            .first(), user.isActive else {
            return nil
        }
        return context(for: user, tokenID: nil)
    }

    private func tokenContext(_ request: Request) async throws -> AuthContext? {
        guard let bearer = request.headers.bearerAuthorization?.token,
              bearer.hasPrefix(ApiTokenGenerator.scheme) else {
            return nil
        }
        guard let token = try await ApiToken.query(on: request.db)
            .filter(\.$tokenHash == ApiTokenGenerator.hash(bearer))
            .first(), token.isActive, !token.isExpired else {
            return nil
        }
        guard let user = try await User.query(on: request.db)
            .filter(\.$id == token.$user.id)
            .with(\.$profile)
            .first(), user.isActive else {
            return nil
        }
        try await touch(token, on: request.db)
        return context(for: user, tokenID: try token.requireID())
    }

    private func context(for user: User, tokenID: UUID?) -> AuthContext {
        AuthContext(
            userID: user.id!,
            name: user.name,
            email: user.email,
            isAdmin: user.isAdmin,
            profileID: user.$profile.id,
            permissions: user.profile?.permissions ?? PermissionSet(),
            tokenID: tokenID
        )
    }

    /// Stamped at most every few minutes: "last used" only needs to be accurate
    /// enough to spot a token nobody calls any more.
    private func touch(_ token: ApiToken, on db: Database) async throws {
        let staleness: TimeInterval = 300
        if let last = token.lastUsedAt, Date().timeIntervalSince(last) < staleness { return }
        token.lastUsedAt = Date()
        try await token.save(on: db)
    }
}

/// Rejects unauthenticated requests before the route handler runs.
struct RequireAuthMiddleware: AsyncMiddleware {
    func respond(to request: Request, chainingTo next: AsyncResponder) async throws -> Response {
        _ = try request.requireAuth()
        return try await next.respond(to: request)
    }
}

/// Rejects non-admins; guards every /api/admin route.
struct RequireAdminMiddleware: AsyncMiddleware {
    func respond(to request: Request, chainingTo next: AsyncResponder) async throws -> Response {
        _ = try request.requireAdmin()
        return try await next.respond(to: request)
    }
}
