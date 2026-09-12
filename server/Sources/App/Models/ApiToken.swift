import Fluent
import Vapor

/// A bearer credential for integrations. A token acts as a user, so it inherits
/// that user's profile and every permission check in the app applies to it
/// unchanged — there is no second permission model to keep in step.
///
/// Only the hash is stored. The plaintext is shown once, at creation.
final class ApiToken: Model, @unchecked Sendable {
    static let schema = "api_tokens"

    @ID(key: .id) var id: UUID?
    @Field(key: "name") var name: String
    @Field(key: "token_hash") var tokenHash: String
    /// Leading characters of the plaintext, so a token is recognisable in a list.
    @Field(key: "prefix") var prefix: String
    @Parent(key: "user_id") var user: User
    @Field(key: "is_active") var isActive: Bool
    @OptionalField(key: "expires_at") var expiresAt: Date?
    @OptionalField(key: "last_used_at") var lastUsedAt: Date?
    @OptionalField(key: "created_by") var createdBy: UUID?
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?
    @Timestamp(key: "updated_at", on: .update) var updatedAt: Date?

    init() {}

    init(name: String, tokenHash: String, prefix: String, userID: UUID, expiresAt: Date? = nil, createdBy: UUID? = nil) {
        self.name = name
        self.tokenHash = tokenHash
        self.prefix = prefix
        self.$user.id = userID
        self.isActive = true
        self.expiresAt = expiresAt
        self.createdBy = createdBy
    }

    var isExpired: Bool {
        guard let expiresAt else { return false }
        return expiresAt < Date()
    }
}

enum ApiTokenGenerator {
    static let scheme = "mf_"

    /// Returns the plaintext to hand the caller once, and the hash to store.
    static func generate() -> (plaintext: String, hash: String, prefix: String) {
        let body = [UInt8].random(count: 32).base64
            .replacingOccurrences(of: "/", with: "_")
            .replacingOccurrences(of: "+", with: "-")
            .replacingOccurrences(of: "=", with: "")
        let plaintext = scheme + body
        return (plaintext, hash(plaintext), String(plaintext.prefix(11)))
    }

    /// SHA-256, not bcrypt: the token is 256 bits of entropy rather than a
    /// guessable password, and this runs on every API request.
    static func hash(_ plaintext: String) -> String {
        SHA256.hash(data: Data(plaintext.utf8)).map { String(format: "%02x", $0) }.joined()
    }
}
