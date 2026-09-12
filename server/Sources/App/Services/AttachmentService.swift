import Crypto
import Fluent
import SQLKit
import Vapor

/// Files attached to records: storing them, listing them, and deciding who may
/// read them.
///
/// A file is visible to anyone who can read a record it is attached to. That is
/// deliberately the loosest of the reasonable rules — a file on ten records is
/// readable by anyone who can see any one of them — and it is why attaching a
/// file to a record is an act worth auditing.
struct AttachmentService {
    let db: any Database
    let user: AuthContext

    /// Big enough for a scan or a deck, small enough that a request holds one
    /// in memory without thought. Raising it means streaming, not a bigger
    /// number.
    static let maximumBytes = 10 * 1024 * 1024

    private var sql: any SQLDatabase {
        get throws {
            guard let sql = db as? SQLDatabase else {
                throw Abort(.internalServerError, reason: "SQL database required")
            }
            return sql
        }
    }

    // MARK: - Storing

    /// Stores bytes, or finds them already stored. The hash is the identity, so
    /// the same file uploaded twice is one row with two attachments.
    func store(_ bytes: Data, filename: String, declaredType: String?) async throws -> StoredFile {
        guard !bytes.isEmpty else { throw Abort(.badRequest, reason: "The file is empty") }
        guard bytes.count <= Self.maximumBytes else {
            throw Abort(.payloadTooLarge, reason: "A file must be under \(Self.maximumBytes / 1024 / 1024) MB")
        }

        let digest = Self.digest(of: bytes)
        if let existing = try await StoredFile.query(on: db).filter(\.$sha256 == digest).first() {
            return existing
        }

        let file = StoredFile(
            sha256: digest,
            bytes: bytes,
            contentType: Self.contentType(of: bytes, filename: filename, declared: declaredType),
            filename: Self.safeName(filename),
            uploadedBy: user.userID
        )
        do {
            try await file.create(on: db)
            return file
        } catch {
            // Two uploads of the same bytes at the same moment: whoever lost
            // the race reads the row the winner wrote.
            guard let existing = try await StoredFile.query(on: db).filter(\.$sha256 == digest).first() else {
                throw error
            }
            return existing
        }
    }

    /// The content's identity, used to find bytes already stored.
    static func digest(of bytes: Data) -> String {
        SHA256.hash(data: bytes).map { String(format: "%02x", $0) }.joined()
    }

    // MARK: - Attaching

    @discardableResult
    func attach(file: StoredFile, to schema: ObjectSchema, record: UUID,
                role: Attachment.Role = .attachment) async throws -> Attachment {
        let owner = try await recordOwner(schema: schema, id: record)
        guard RecordService(db: db, user: user).canEdit(schema, ownerID: owner) else {
            throw Abort(.forbidden, reason: "You cannot change this record")
        }
        let fileID = try file.requireID()
        if let existing = try await Attachment.query(on: db)
            .filter(\.$file.$id == fileID)
            .filter(\.$recordID == record)
            .first() {
            return existing
        }

        let next = try await Attachment.query(on: db)
            .filter(\.$objectApiName == schema.apiName)
            .filter(\.$recordID == record)
            .count()
        let attachment = Attachment(fileID: fileID, objectApiName: schema.apiName, recordID: record,
                                    role: role, position: next, attachedBy: user.userID)
        try await attachment.create(on: db)
        return attachment
    }

    /// Removes the link. The bytes go when the last link to them does — there
    /// is no orphan to collect later, and no file kept alive by a record nobody
    /// can reach.
    func detach(_ attachment: Attachment, schema: ObjectSchema) async throws {
        let owner = try await recordOwner(schema: schema, id: attachment.recordID)
        guard RecordService(db: db, user: user).canEdit(schema, ownerID: owner) else {
            throw Abort(.forbidden, reason: "You cannot change this record")
        }
        let fileID = attachment.$file.id
        try await attachment.delete(on: db)
        try await deleteIfUnused(fileID: fileID)
    }

    /// Called when a record itself goes, inside the delete's own transaction.
    func removeAll(objectApiName: String, recordID: UUID) async throws {
        let links = try await Attachment.query(on: db)
            .filter(\.$objectApiName == objectApiName)
            .filter(\.$recordID == recordID)
            .all()
        guard !links.isEmpty else { return }
        try await Attachment.query(on: db)
            .filter(\.$objectApiName == objectApiName)
            .filter(\.$recordID == recordID)
            .delete()
        for fileID in Set(links.map(\.$file.id)) {
            try await deleteIfUnused(fileID: fileID)
        }
    }

    private func deleteIfUnused(fileID: UUID) async throws {
        let remaining = try await Attachment.query(on: db).filter(\.$file.$id == fileID).count()
        guard remaining == 0 else { return }
        try await StoredFile.query(on: db).filter(\.$id == fileID).delete()
    }

    // MARK: - Reading

    struct Listed: Content {
        let id: UUID
        let fileId: UUID
        let filename: String
        let contentType: String
        let size: Int
        let role: Attachment.Role
        let attachedBy: UUID?
        let attachedByName: String?
        let createdAt: Date?
        /// How many records this file is on, so removing it from one is an
        /// informed choice.
        let attachedElsewhere: Int
    }

    func list(schema: ObjectSchema, record: UUID) async throws -> [Listed] {
        try RecordService(db: db, user: user).requireRead(schema)
        guard try await visible(schema: schema, record: record) else {
            throw Abort(.notFound, reason: "Record not found")
        }

        let links = try await Attachment.query(on: db)
            .filter(\.$objectApiName == schema.apiName)
            .filter(\.$recordID == record)
            .with(\.$file)
            .sort(\.$position)
            .all()
        guard !links.isEmpty else { return [] }

        let names = try await userNames(for: links.compactMap(\.attachedBy))
        var elsewhere: [UUID: Int] = [:]
        for fileID in Set(links.map(\.$file.id)) {
            elsewhere[fileID] = try await Attachment.query(on: db).filter(\.$file.$id == fileID).count()
        }

        return try links.map { link in
            Listed(
                id: try link.requireID(),
                fileId: link.$file.id,
                filename: link.file.filename,
                contentType: link.file.contentType,
                size: link.file.size,
                role: link.role,
                attachedBy: link.attachedBy,
                attachedByName: link.attachedBy.flatMap { names[$0] },
                createdAt: link.createdAt,
                attachedElsewhere: (elsewhere[link.$file.id] ?? 1) - 1
            )
        }
    }

    /// A file is readable if any record it is attached to is readable. A file
    /// attached to nothing is readable by nobody but an administrator, which is
    /// what an upload that never landed looks like.
    func readable(_ file: StoredFile) async throws -> Bool {
        if user.isAdmin { return true }
        let fileID = try file.requireID()
        let links = try await Attachment.query(on: db).filter(\.$file.$id == fileID).all()
        for link in links {
            guard let schema = try? await MetadataService(db: db).schema(link.objectApiName),
                  user.object(schema.apiName).read else { continue }
            if try await visible(schema: schema, record: link.recordID) { return true }
        }
        return false
    }

    // MARK: - Records

    /// Whether the caller can see a particular record, by the same rule the
    /// list screens use.
    private func visible(schema: ObjectSchema, record: UUID) async throws -> Bool {
        guard user.object(schema.apiName).read else { return false }
        guard let row = try await RecordRow.query(on: db)
            .filter(\.$id == record)
            .filter(\.$objectApiName == schema.apiName)
            .first() else { return false }
        let perm = user.object(schema.apiName)
        if user.isAdmin || perm.viewAll || perm.modifyAll { return true }
        if schema.sharingModel == .privateAccess { return row.$owner.id == user.userID }
        return true
    }

    private func recordOwner(schema: ObjectSchema, id: UUID) async throws -> UUID? {
        guard let row = try await RecordRow.query(on: db)
            .filter(\.$id == id)
            .filter(\.$objectApiName == schema.apiName)
            .first() else {
            throw Abort(.notFound, reason: "Record not found")
        }
        return row.$owner.id
    }

    private func userNames(for ids: [UUID]) async throws -> [UUID: String] {
        let unique = Set(ids)
        guard !unique.isEmpty else { return [:] }
        let users = try await User.query(on: db).filter(\.$id ~~ Array(unique)).all()
        return Dictionary(uniqueKeysWithValues: users.compactMap { user in user.id.map { ($0, user.name) } })
    }

    // MARK: - Content

    /// The bytes decide the type, not the name and not the browser's header —
    /// the same rule the branding logo follows, for the same reason.
    static func contentType(of bytes: Data, filename: String, declared: String?) -> String {
        func starts(_ magic: [UInt8], at offset: Int = 0) -> Bool {
            guard bytes.count >= offset + magic.count else { return false }
            let start = bytes.index(bytes.startIndex, offsetBy: offset)
            return Array(bytes[start..<bytes.index(start, offsetBy: magic.count)]) == magic
        }
        if starts([0x25, 0x50, 0x44, 0x46]) { return "application/pdf" }
        if starts([0x89, 0x50, 0x4E, 0x47]) { return "image/png" }
        if starts([0xFF, 0xD8, 0xFF]) { return "image/jpeg" }
        if starts([0x47, 0x49, 0x46, 0x38]) { return "image/gif" }
        if starts([0x52, 0x49, 0x46, 0x46]), starts([0x57, 0x45, 0x42, 0x50], at: 8) { return "image/webp" }
        // Office documents and anything else zipped look identical here, so the
        // extension decides between them — it cannot make them dangerous, since
        // nothing is served as markup.
        if starts([0x50, 0x4B, 0x03, 0x04]) { return zipType(filename: filename) }
        let head = String(decoding: bytes.prefix(1024), as: UTF8.self).lowercased()
        if head.contains("<svg") { return "image/svg+xml" }
        if let declared, declared.hasPrefix("text/") { return declared }
        return "application/octet-stream"
    }

    private static func zipType(filename: String) -> String {
        switch filename.lowercased().split(separator: ".").last ?? "" {
        case "docx": return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
        case "xlsx": return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
        case "pptx": return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
        default: return "application/zip"
        }
    }

    /// A name safe to put in a header and on a disk: no path, no control
    /// characters, and never empty.
    static func safeName(_ filename: String) -> String {
        let base = filename.split(separator: "/").last.map(String.init) ?? filename
        let cleaned = base.unicodeScalars.filter { !$0.properties.isDefaultIgnorableCodePoint && $0.value >= 32 && $0 != "\"" }
        let trimmed = String(String.UnicodeScalarView(cleaned)).trimmingCharacters(in: .whitespaces)
        return trimmed.isEmpty ? "file" : String(trimmed.prefix(200))
    }
}
