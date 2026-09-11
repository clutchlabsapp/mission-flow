import Fluent
import Vapor

/// One entry in the permanent audit trail of record changes.
///
/// Separate from the event log on purpose: this is kept for years, read by
/// record rather than by cursor, and stores only the delta. Conflating the two
/// would mean either pruning the audit or never pruning the queue.
///
/// An update writes one row per changed field. A create or delete writes a
/// single row with no field and a whole-record snapshot instead, which keeps
/// "what did this look like when it was created" answerable without a row per
/// field on every insert.
final class FieldHistoryRow: Model, @unchecked Sendable {
    static let schema = "field_history"

    @ID(custom: "id", generatedBy: .database) var id: Int?
    @Field(key: "changed_at") var changedAt: Date
    @Field(key: "object_api_name") var objectApiName: String
    @Field(key: "record_id") var recordID: UUID
    @Field(key: "change_type") var changeType: String
    /// Nil on `created` and `deleted`, where the snapshot stands for the record.
    @OptionalField(key: "field_api_name") var fieldApiName: String?
    /// `old` and `new`, either of which may be absent. One JSONB document
    /// rather than two columns because Fluent binds a bare `JSONValue` to
    /// whatever primitive its single-value encoding produces — a checkbox
    /// would bind as BOOLEAN and the insert would fail against a JSONB column.
    /// A dictionary always takes the JSON path, the same as `RecordRow.data`.
    @Field(key: "delta") var delta: [String: JSONValue]
    @OptionalField(key: "actor_id") var actorID: UUID?

    var oldValue: JSONValue? { delta["old"] }
    var newValue: JSONValue? { delta["new"] }

    init() {}

    init(
        changedAt: Date,
        objectApiName: String,
        recordID: UUID,
        changeType: String,
        fieldApiName: String? = nil,
        oldValue: JSONValue? = nil,
        newValue: JSONValue? = nil,
        actorID: UUID?
    ) {
        var delta: [String: JSONValue] = [:]
        if let oldValue { delta["old"] = oldValue }
        if let newValue { delta["new"] = newValue }
        self.changedAt = changedAt
        self.objectApiName = objectApiName
        self.recordID = recordID
        self.changeType = changeType
        self.fieldApiName = fieldApiName
        self.delta = delta
        self.actorID = actorID
    }
}
