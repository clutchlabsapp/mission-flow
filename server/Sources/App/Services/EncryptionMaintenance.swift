import Fluent
import SQLKit
import Vapor

/// Rewrites stored values when encryption changes: a field switched on or off,
/// or everything moved onto a new key. Every place a field's value is kept is
/// rewritten — the records (deleted ones too, so a restore brings back the
/// right form), the field history and the event feed — so no copy is left
/// behind in the old form.
struct EncryptionMaintenance {
    let db: Database
    let cipher: FieldCipher

    /// Encrypts these fields' existing values.
    func encrypt(_ fields: [String], of schema: ObjectSchema) async throws -> Int {
        try await rewrite(fields, of: schema) { value, field in
            try cipher.seal(value, object: schema.apiName, field: field)
        }
    }

    /// Decrypts these fields' existing values. A value that will not open is
    /// left encrypted rather than lost.
    func decrypt(_ fields: [String], of schema: ObjectSchema) async throws -> Int {
        try await rewrite(fields, of: schema) { value, field in
            cipher.open(value, object: schema.apiName, field: field)
        }
    }

    /// Moves every encrypted value written under the previous key onto the
    /// current one, then the key check with them.
    func rekey(_ schemas: [ObjectSchema]) async throws -> Int {
        var changed = 0
        for schema in schemas where !schema.encryptedFields.isEmpty {
            changed += try await rewrite(schema.encryptedFields.map(\.apiName), of: schema) { value, field in
                guard FieldCipher.isSealed(value), !cipher.isCurrent(value) else { return value }
                let opened = cipher.open(value, object: schema.apiName, field: field)
                // Still sealed means no loaded key opens it: leave it be.
                guard !FieldCipher.isSealed(opened) else { return value }
                return try cipher.seal(opened, object: schema.apiName, field: field)
            }
        }
        try await cipher.writeCheck(on: db)
        return changed
    }

    // MARK: - The rewrite

    /// Applies `change` to these fields wherever the object's values are kept.
    /// - Returns: how many stored rows changed.
    private func rewrite(
        _ fields: [String],
        of schema: ObjectSchema,
        change: @escaping (JSONValue, String) throws -> JSONValue
    ) async throws -> Int {
        guard !fields.isEmpty else { return 0 }
        let wanted = Set(fields)

        func apply(_ data: [String: JSONValue]) throws -> [String: JSONValue]? {
            var result = data
            var touched = false
            for (key, value) in data where wanted.contains(key) {
                let next = try change(value, key)
                if next != value { result[key] = next; touched = true }
            }
            return touched ? result : nil
        }

        var changed = 0

        for row in try await RecordRow.query(on: db).withDeleted()
            .filter(\.$objectApiName == schema.apiName).all() {
            if let data = try apply(row.data), let id = row.id {
                try await writeData(data, recordID: id)
                changed += 1
            }
        }

        // Per-field rows keep a bare value under "old" and "new"; created and
        // deleted rows keep a snapshot of the record there instead.
        for row in try await FieldHistoryRow.query(on: db)
            .filter(\.$objectApiName == schema.apiName).all() {
            var delta = row.delta
            var touched = false
            for side in ["old", "new"] {
                guard let value = delta[side] else { continue }
                if let field = row.fieldApiName {
                    guard wanted.contains(field) else { continue }
                    let next = try change(value, field)
                    if next != value { delta[side] = next; touched = true }
                } else if case .object(let snapshot) = value, let next = try apply(snapshot) {
                    delta[side] = .object(next)
                    touched = true
                }
            }
            if touched {
                row.delta = delta
                try await row.save(on: db)
                changed += 1
            }
        }

        for row in try await EventRow.query(on: db)
            .filter(\.$objectApiName == schema.apiName).all() {
            let data = try apply(row.data)
            let prior = try row.prior.flatMap { try apply($0) }
            guard data != nil || prior != nil else { continue }
            if let data { row.data = data }
            if let prior { row.prior = prior }
            try await row.save(on: db)
            changed += 1
        }

        return changed
    }

    /// Straight to the column: saving the model would stamp `updated_at` on
    /// every record converted and reorder every list sorted by it.
    private func writeData(_ data: [String: JSONValue], recordID: UUID) async throws {
        guard let sql = db as? SQLDatabase else {
            throw Abort(.internalServerError, reason: "SQL database required")
        }
        let json = String(decoding: try JSONEncoder().encode(data), as: UTF8.self)
        let value: SQLQueryString = RecordDialect(sql).usesBinaryJSON
            ? "CAST(\(bind: json) AS jsonb)"
            : "\(bind: json)"
        try await sql.raw("UPDATE records SET data = \(value) WHERE id = \(bind: recordID)").run()
    }
}

extension Application {
    /// Run before serving. Encrypted fields with no key, or with a key that is
    /// not the one they were written with, stop the app here — before anyone
    /// saves a record that would be sealed under the wrong key.
    func verifyEncryption() async throws {
        let cipher = FieldCipher.shared
        let encrypted = try await MetadataService(db: db).allSchemas().flatMap { schema in
            schema.encryptedFields.map { "\(schema.label) › \($0.label)" }
        }
        guard !encrypted.isEmpty else { return }
        let list = encrypted.joined(separator: ", ")
        guard cipher.isConfigured else {
            throw StartupError(description: """
                These fields are encrypted: \(list). Set ENCRYPTION_KEY to the key they were \
                encrypted with; without it they cannot be read or saved.
                """)
        }
        switch try await cipher.verify(on: db) {
        case .matches:
            return
        case .missing:
            try await cipher.writeCheck(on: db)
        case .mismatch:
            throw StartupError(description: """
                ENCRYPTION_KEY is not the key the encrypted fields (\(list)) were written with. \
                Set the original key. To change keys, set the new one as ENCRYPTION_KEY, the old one \
                as ENCRYPTION_KEY_PREVIOUS, and run the rekey command.
                """)
        }
    }
}

/// `App rekey` — after setting a new ENCRYPTION_KEY with the old one as
/// ENCRYPTION_KEY_PREVIOUS, moves every encrypted value onto the new key.
/// Afterwards ENCRYPTION_KEY_PREVIOUS can be removed.
struct RekeyCommand: AsyncCommand {
    struct Signature: CommandSignature {}

    var help: String { "Re-encrypts every encrypted field with the current ENCRYPTION_KEY" }

    func run(using context: CommandContext, signature: Signature) async throws {
        let app = context.application
        guard FieldCipher.shared.isConfigured else {
            throw StartupError(description: "Set ENCRYPTION_KEY (and the old key as ENCRYPTION_KEY_PREVIOUS) first.")
        }
        try await app.verifyEncryption()
        let schemas = try await MetadataService(db: app.db).allSchemas()
        let changed = try await app.db.transaction { db in
            try await EncryptionMaintenance(db: db, cipher: FieldCipher.shared).rekey(schemas)
        }
        app.logger.notice("Re-encrypted \(changed) stored row(s) with the current key. ENCRYPTION_KEY_PREVIOUS can now be removed.")
    }
}

/// `App generate-key` — prints a random key suitable for ENCRYPTION_KEY, and
/// nothing else, so `KEY=$(App generate-key)` works. Run before the app boots:
/// it needs no database, and must work while a bad key is what stops startup.
enum GenerateKey {
    static let commandName = "generate-key"

    static func make() -> String {
        var bytes = [UInt8](repeating: 0, count: 32)
        var generator = SystemRandomNumberGenerator()
        for index in bytes.indices { bytes[index] = generator.next() }
        return Data(bytes).base64EncodedString()
    }
}
