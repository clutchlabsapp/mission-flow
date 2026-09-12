import Fluent
import Vapor

struct AuthController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let auth = routes.grouped("auth")
        auth.post("login", use: login)
        auth.post("logout", use: logout)
        auth.get("me", use: me)
    }

    struct LoginRequest: Content {
        let email: String
        let password: String
    }

    func login(req: Request) async throws -> Response {
        let input = try req.content.decode(LoginRequest.self)
        guard let user = try await User.query(on: req.db)
            .filter(\.$email == input.email.lowercased())
            .with(\.$profile)
            .first(),
            user.isActive,
            try Bcrypt.verify(input.password, created: user.passwordHash)
        else {
            // Deliberately vague to the caller, specific in the log: a run of
            // these against one address is what an admin needs to see.
            await req.audit(AuditAction.signInFailed, actorEmail: input.email.lowercased())
            throw Abort(.unauthorized, reason: "Invalid email or password")
        }

        // Nothing else removes expired sessions, so they would accumulate for
        // every user who simply stops coming back. Indexed, and usually a no-op.
        try? await UserSession.query(on: req.db).filter(\.$expiresAt < Date()).delete()

        let ttlDays = Int(Environment.get("SESSION_TTL_DAYS") ?? "14") ?? 14
        let token = [UInt8].random(count: 32).base64.replacingOccurrences(of: "/", with: "_")
        let expires = Date().addingTimeInterval(Double(ttlDays) * 86400)
        try await UserSession(token: token, userID: try user.requireID(), expiresAt: expires).save(on: req.db)

        let secureCookie = req.browserIsOnHTTPS

        // No target: the actor column already names who signed in.
        await req.audit(AuditAction.signIn, actorEmail: user.email)

        let response = Response(status: .ok)
        try response.content.encode(user.asPublic())
        response.cookies[sessionCookieName] = HTTPCookies.Value(
            string: token,
            expires: expires,
            isSecure: secureCookie,
            isHTTPOnly: true,
            sameSite: .lax
        )
        return response
    }

    func logout(req: Request) async throws -> Response {
        if let token = req.cookies[sessionCookieName]?.string {
            try await UserSession.query(on: req.db).filter(\.$token == token).delete()
            await req.audit(AuditAction.signOut)
        }
        let response = Response(status: .noContent)
        response.cookies[sessionCookieName] = .expired
        return response
    }

    struct MeResponse: Content {
        let user: User.Public
        let permissions: PermissionSet
    }

    func me(req: Request) async throws -> MeResponse {
        let ctx = try req.requireAuth()
        guard let user = try await User.query(on: req.db)
            .filter(\.$id == ctx.userID)
            .with(\.$profile)
            .first() else {
            throw Abort(.unauthorized)
        }
        return MeResponse(user: user.asPublic(), permissions: ctx.permissions)
    }
}

extension Request {
    /// Whether the browser reached us over HTTPS, which decides if the session
    /// cookie may be marked `Secure`.
    ///
    /// TLS is terminated in front, so the connection here is plain either way
    /// and the answer has to come from the proxy's `X-Forwarded-Proto` — and
    /// only when the deployment says a proxy sets it, since anyone can send
    /// that header.
    ///
    /// `SESSION_COOKIE_SECURE` still overrides, for a setup that forwards no
    /// such header. Without the override this is worked out per request rather
    /// than configured once, which matters because getting it wrong is quiet in
    /// both directions: too eager and sign-in fails on a plain-HTTP install,
    /// too lax and the cookie travels unencrypted on a real one.
    var browserIsOnHTTPS: Bool {
        if let configured = Environment.get("SESSION_COOKIE_SECURE") {
            return ["true", "1", "yes"].contains(configured.lowercased())
        }
        if TrustedProxy.isConfigured,
           let proto = headers.first(name: "X-Forwarded-Proto")?
               .split(separator: ",").first?
               .trimmingCharacters(in: .whitespaces) {
            return proto.lowercased() == "https"
        }
        return application.environment == .production
    }
}

extension HTTPCookies.Value {
    static var expired: HTTPCookies.Value {
        HTTPCookies.Value(string: "", expires: Date(timeIntervalSince1970: 0), isHTTPOnly: true)
    }
}
