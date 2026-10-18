import Crypto
import Fluent
import Foundation
import Vapor

/// Encrypts the values of fields marked `encrypted`, so the database never
/// holds them in the clear — in records, in field history or in the event feed.
///
/// AES-256-GCM, with the key derived from `ENCRYPTION_KEY`. Values are
/// encrypted at the storage boundary and decrypted as they are read, so
/// everything in between — validation, formulas, the API — sees plain values.
///
/// A stored value is a string:
///
///     enc:v1:<key id>:<base64 of nonce + ciphertext + tag>
///
/// The key id names which key sealed it, so a value written under the previous
/// key still opens during a rotation, and the object and field are bound in as
/// associated data, so a value copied into another field will not open there.
/// Each value gets a fresh random nonce: the same plain value never encrypts to
/// the same text twice, which is exactly why these fields cannot be searched,
/// filtered, sorted, grouped or kept unique.
struct FieldCipher: Sendable {
    /// Characters, not bytes: a passphrase this long, or the output of
    /// `App generate-key`, carries enough entropy for the derived key.
    static let minimumKeyLength = 32
    static let prefix = "enc:v1:"

    struct Key: Sendable {
        let id: String
        let key: SymmetricKey
    }

    let current: Key?
    let previous: Key?

    var isConfigured: Bool { current != nil }

    // MARK: - The configured cipher

    /// Read from the environment once at startup by `configure`; tests replace it.
    nonisolated(unsafe) static var shared = FieldCipher(current: nil, previous: nil)

    /// `ENCRYPTION_KEY` and, during a rotation, `ENCRYPTION_KEY_PREVIOUS`. A key
    /// that is set but too short stops the app rather than being ignored.
    static func fromEnvironment() throws -> FieldCipher {
        func key(_ name: String) throws -> Key? {
            guard let secret = Environment.get(name), !secret.isEmpty else { return nil }
            guard secret.count >= minimumKeyLength else {
                throw StartupError(description: """
                    \(name) is \(secret.count) characters; it must be at least \(minimumKeyLength). \
                    Generate one with: docker run --rm clutchlabsapp/mission-flow generate-key \
                    (or openssl rand -base64 32).
                    """)
            }
            return derive(secret)
        }
        let current = try key("ENCRYPTION_KEY")
        let previous = try key("ENCRYPTION_KEY_PREVIOUS")
        if previous != nil, current == nil {
            throw StartupError(description: "ENCRYPTION_KEY_PREVIOUS is set without ENCRYPTION_KEY; set the new key too.")
        }
        return FieldCipher(current: current, previous: previous?.id == current?.id ? nil : previous)
    }

    /// HKDF stretches the secret into exactly 256 bits whatever its length, and
    /// the id is a short fingerprint of the result — enough to tell two keys
    /// apart, useless for recovering either.
    static func derive(_ secret: String) -> Key {
        let key = HKDF<SHA256>.deriveKey(
            inputKeyMaterial: SymmetricKey(data: Data(secret.utf8)),
            salt: Data("mission-flow".utf8),
            info: Data("field-encryption-v1".utf8),
            outputByteCount: 32
        )
        let fingerprint = key.withUnsafeBytes { SHA256.hash(data: Data($0)) }
        let id = fingerprint.prefix(4).map { String(format: "%02x", $0) }.joined()
        return Key(id: id, key: key)
    }

    // MARK: - One value

    static func isSealed(_ value: JSONValue) -> Bool {
        keyID(of: value) != nil
    }

    /// The key id a sealed value names, or nil for anything else.
    static func keyID(of value: JSONValue) -> String? {
        guard case .string(let text) = value, text.hasPrefix(prefix) else { return nil }
        let rest = text.dropFirst(prefix.count)
        guard let colon = rest.firstIndex(of: ":"), colon > rest.startIndex else { return nil }
        return String(rest[..<colon])
    }

    /// Blank stays blank, so required checks and "is this set" still work, and
    /// a value already sealed for this field is left alone, so sealing twice is
    /// safe. So is one sealed under a key that is not loaded: it cannot be
    /// checked, and wrapping it again would only bury it. Text that merely looks
    /// sealed under a loaded key — typed in by hand — is encrypted like any
    /// other value.
    func seal(_ value: JSONValue, object: String, field: String) throws -> JSONValue {
        guard !value.isBlank else { return value }
        if let id = Self.keyID(of: value) {
            let loaded = [current, previous].compactMap { $0 }.contains { $0.id == id }
            if !loaded || open(value, object: object, field: field) != value { return value }
        }
        guard let current else {
            throw Abort(.serviceUnavailable, reason: "This field is encrypted, and ENCRYPTION_KEY is not set on the server")
        }
        let plain = try JSONEncoder().encode(value)
        let box = try AES.GCM.seal(plain, using: current.key, authenticating: Data("\(object).\(field)".utf8))
        guard let combined = box.combined else {
            throw Abort(.internalServerError, reason: "Encryption produced no output")
        }
        return .string("\(Self.prefix)\(current.id):\(combined.base64EncodedString())")
    }

    /// A value that is not sealed comes back as it is. One sealed under a key
    /// that is not set, or that fails to open, also comes back as it is —
    /// still encrypted — rather than as a blank that a later save could write
    /// over the only copy with.
    func open(_ value: JSONValue, object: String, field: String) -> JSONValue {
        guard case .string(let text) = value, text.hasPrefix(Self.prefix) else { return value }
        let rest = text.dropFirst(Self.prefix.count)
        guard let colon = rest.firstIndex(of: ":") else { return value }
        let id = String(rest[..<colon])
        guard let key = [current, previous].compactMap({ $0 }).first(where: { $0.id == id }),
              let combined = Data(base64Encoded: String(rest[rest.index(after: colon)...])),
              let box = try? AES.GCM.SealedBox(combined: combined),
              let plain = try? AES.GCM.open(box, using: key.key, authenticating: Data("\(object).\(field)".utf8)),
              let decoded = try? JSONDecoder().decode(JSONValue.self, from: plain) else {
            return value
        }
        return decoded
    }

    /// Whether a sealed value was written under the current key. A rekey only
    /// rewrites the ones that were not.
    func isCurrent(_ value: JSONValue) -> Bool {
        guard case .string(let text) = value, let current else { return false }
        return text.hasPrefix("\(Self.prefix)\(current.id):")
    }

    // MARK: - A record's data

    /// Seals the schema's encrypted fields in a record's data.
    func seal(_ data: [String: JSONValue], schema: ObjectSchema) throws -> [String: JSONValue] {
        var result = data
        for field in schema.fields where field.encrypted {
            if let value = data[field.apiName] {
                result[field.apiName] = try seal(value, object: schema.apiName, field: field.apiName)
            }
        }
        return result
    }

    /// Opens the schema's encrypted fields in a record's data.
    func open(_ data: [String: JSONValue], schema: ObjectSchema) -> [String: JSONValue] {
        var result = data
        for field in schema.fields where field.encrypted {
            if let value = data[field.apiName] {
                result[field.apiName] = open(value, object: schema.apiName, field: field.apiName)
            }
        }
        return result
    }

    // MARK: - The key check

    /// A known value sealed with the key, kept in the database. Opening it at
    /// startup proves the configured key is the one the data was written with,
    /// before anyone saves a record under the wrong one.
    static let checkPlaintext = JSONValue.string("mission-flow encryption check")
    static let checkScope = (object: "_system", field: "encryptionCheck")

    enum CheckResult {
        case matches, missing, mismatch
    }

    func verify(on db: Database) async throws -> CheckResult {
        guard let row = try await EncryptionCheck.query(on: db).first() else { return .missing }
        let opened = open(.string(row.value), object: Self.checkScope.object, field: Self.checkScope.field)
        return opened == Self.checkPlaintext ? .matches : .mismatch
    }

    /// Writes the check value under the current key, replacing any older one.
    func writeCheck(on db: Database) async throws {
        guard case .string(let sealed) = try seal(
            Self.checkPlaintext, object: Self.checkScope.object, field: Self.checkScope.field
        ) else { return }
        try await EncryptionCheck.query(on: db).delete()
        try await EncryptionCheck(value: sealed).create(on: db)
    }
}

/// The single row holding the key check.
final class EncryptionCheck: Model, @unchecked Sendable {
    static let schema = "encryption_check"

    @ID(key: .id) var id: UUID?
    @Field(key: "value") var value: String
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?

    init() {}

    init(value: String) {
        self.value = value
    }
}

extension FieldDef {
    /// Text-like fields only: their value is something to keep secret and to
    /// read, never something to count, total or sort by.
    public static let encryptableTypes: Set<FieldType> = [.text, .textarea, .email, .phone, .url]
}

extension ObjectSchema {
    public var encryptedFields: [FieldDef] { fields.filter(\.encrypted) }
}
