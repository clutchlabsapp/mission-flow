import Fluent
import Vapor

extension User: Authenticatable {}

let sessionCookieName = "mf_session"

/// Resolved identity for the current request.
struct AuthContext: Sendable {
    let userID: UUID
    let name: String
    let email: String
    let isAdmin: Bool
    /// Which profile the user carries, for views shared with named profiles.
    let profileID: UUID?
    let permissions: PermissionSet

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

/// Reads the opaque session cookie and loads the user + profile permissions.
struct SessionAuthMiddleware: AsyncMiddleware {
    func respond(to request: Request, chainingTo next: AsyncResponder) async throws -> Response {
        if let token = request.cookies[sessionCookieName]?.string,
           let session = try await UserSession.query(on: request.db)
               .filter(\.$token == token)
               .first() {
            if session.isExpired {
                try await session.delete(on: request.db)
            } else if let user = try await User.query(on: request.db)
                .filter(\.$id == session.$user.id)
                .with(\.$profile)
                .first(), user.isActive {
                request.storage[AuthContextKey.self] = AuthContext(
                    userID: try user.requireID(),
                    name: user.name,
                    email: user.email,
                    isAdmin: user.isAdmin,
                    profileID: user.$profile.id,
                    permissions: user.profile?.permissions ?? PermissionSet()
                )
            }
        }
        return try await next.respond(to: request)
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
