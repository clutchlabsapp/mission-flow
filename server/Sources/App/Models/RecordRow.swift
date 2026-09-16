import Fluent
import Vapor

/// One CRM record. Field values live in the `data` JSONB column, keyed by
/// field apiName, so any object defined in metadata shares this table.
final class RecordRow: Model, @unchecked Sendable {
    static let schema = "records"

    @ID(key: .id) var id: UUID?
    @Field(key: "object_api_name") var objectApiName: String
    @Field(key: "data") var data: [String: JSONValue]
    @OptionalParent(key: "owner_id") var owner: User?
    @OptionalField(key: "created_by") var createdBy: UUID?
    @OptionalField(key: "updated_by") var updatedBy: UUID?
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?
    @Timestamp(key: "updated_at", on: .update) var updatedAt: Date?
    @Timestamp(key: "deleted_at", on: .delete) var deletedAt: Date?
    /// Which delete removed this row — the id of the record the delete was
    /// asked for, so a restore can undo exactly that delete and no more.
    @OptionalField(key: "delete_batch") var deleteBatch: UUID?

    init() {}

    init(id: UUID? = nil, objectApiName: String, data: [String: JSONValue], ownerID: UUID?, createdBy: UUID?) {
        self.id = id
        self.objectApiName = objectApiName
        self.data = data
        self.$owner.id = ownerID
        self.createdBy = createdBy
        self.updatedBy = createdBy
    }
}
