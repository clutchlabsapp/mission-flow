import Fluent
import Vapor

/// Uploaded bytes, kept in the database so a file travels with a backup and
/// needs no shared folder when the app runs on more than one server.
///
/// Identified by the hash of its content: uploading the same file twice stores
/// it once. That means a file row is shared, so nothing about *who* uploaded it
/// or *why* belongs here — that lives on the attachment.
final class StoredFile: Model, @unchecked Sendable {
    static let schema = "files"

    @ID(key: .id) var id: UUID?
    @Field(key: "sha256") var sha256: String
    @Field(key: "bytes") var bytes: Data
    @Field(key: "content_type") var contentType: String
    @Field(key: "size") var size: Int
    /// The name it was uploaded under. A shared file keeps the first one.
    @Field(key: "filename") var filename: String
    @OptionalField(key: "uploaded_by") var uploadedBy: UUID?
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?

    init() {}

    init(sha256: String, bytes: Data, contentType: String, filename: String, uploadedBy: UUID?) {
        self.sha256 = sha256
        self.bytes = bytes
        self.contentType = contentType
        self.size = bytes.count
        self.filename = filename
        self.uploadedBy = uploadedBy
    }
}

/// One file, attached to one record.
final class Attachment: Model, @unchecked Sendable {
    static let schema = "attachments"

    /// Why the file is on the record.
    enum Role: String, Codable, Sendable {
        /// Hung off the record, listed on its page.
        case attachment
        /// Referred to from inside the record's own content — an image in a
        /// page body. Listed separately, because removing it breaks something.
        case inline
    }

    @ID(key: .id) var id: UUID?
    @Parent(key: "file_id") var file: StoredFile
    @Field(key: "object_api_name") var objectApiName: String
    @Field(key: "record_id") var recordID: UUID
    @Field(key: "role") var role: Role
    @Field(key: "position") var position: Int
    @OptionalField(key: "attached_by") var attachedBy: UUID?
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?

    init() {}

    init(fileID: UUID, objectApiName: String, recordID: UUID, role: Role = .attachment,
         position: Int = 0, attachedBy: UUID?) {
        self.$file.id = fileID
        self.objectApiName = objectApiName
        self.recordID = recordID
        self.role = role
        self.position = position
        self.attachedBy = attachedBy
    }
}
