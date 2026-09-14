import Fluent
import Vapor

/// One entry in the append-only event log. Written in the same transaction as
/// the record it describes, so an event can never exist for a save that rolled
/// back — and a save can never happen without its event.
///
/// The id is a database sequence, not a UUID: consumers page through the log by
/// remembering the last id they processed.
final class EventRow: Model, @unchecked Sendable {
    static let schema = "events"

    @ID(custom: "id", generatedBy: .database) var id: Int?
    @Field(key: "occurred_at") var occurredAt: Date
    @Field(key: "object_api_name") var objectApiName: String
    @Field(key: "type") var type: String
    @Field(key: "record_id") var recordID: UUID
    @OptionalField(key: "actor_id") var actorID: UUID?
    @OptionalField(key: "owner_id") var ownerID: UUID?
    @Field(key: "data") var data: [String: JSONValue]
    @OptionalField(key: "prior") var prior: [String: JSONValue]?

    init() {}

    /// For a change that is about a record without being a change to its
    /// fields — a file attached to it, say.
    init(objectApiName: String, type: String, recordID: UUID, actorID: UUID?,
         ownerID: UUID? = nil, data: [String: JSONValue], occurredAt: Date = Date()) {
        self.occurredAt = occurredAt
        self.objectApiName = objectApiName
        self.type = type
        self.recordID = recordID
        self.actorID = actorID
        self.ownerID = ownerID
        self.data = data
        self.prior = nil
    }

    init(_ change: RecordChange, occurredAt: Date = Date()) {
        self.occurredAt = occurredAt
        self.objectApiName = change.objectApiName
        self.type = change.kind.rawValue
        self.recordID = change.recordID
        self.actorID = change.actorID
        self.ownerID = change.ownerID
        self.data = change.data
        self.prior = change.prior
    }
}
