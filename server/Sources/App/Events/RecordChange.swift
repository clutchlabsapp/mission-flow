import Foundation

/// One record mutation, computed once at the write and fanned out to every
/// interested log inside the same transaction. Keeping it in one value is what
/// stops the event feed and the audit trail from ever disagreeing.
struct RecordChange: Sendable {
    enum Kind: String, Sendable {
        case created, updated, deleted
    }

    let kind: Kind
    let objectApiName: String
    let recordID: UUID
    let actorID: UUID?
    /// Record owner at the time of the change, so a consumer on a `private`
    /// object can be held to the same row-level visibility as a user.
    let ownerID: UUID?
    /// Owner before the change, when it moved. Nil unless ownership changed.
    let priorOwnerID: UUID?
    /// The record after the write. For a delete, its final state.
    let data: [String: JSONValue]
    /// Previous values of the fields that actually changed. Nil unless `updated`.
    let prior: [String: JSONValue]?

    static func created(
        objectApiName: String,
        recordID: UUID,
        actorID: UUID?,
        ownerID: UUID?,
        data: [String: JSONValue]
    ) -> RecordChange {
        RecordChange(kind: .created, objectApiName: objectApiName, recordID: recordID, actorID: actorID, ownerID: ownerID, priorOwnerID: nil, data: data, prior: nil)
    }

    static func deleted(
        objectApiName: String,
        recordID: UUID,
        actorID: UUID?,
        ownerID: UUID?,
        data: [String: JSONValue]
    ) -> RecordChange {
        RecordChange(kind: .deleted, objectApiName: objectApiName, recordID: recordID, actorID: actorID, ownerID: ownerID, priorOwnerID: nil, data: data, prior: nil)
    }

    /// Returns nil when nothing actually changed, so a no-op save emits nothing.
    /// A reassignment counts as a change even when no field moved.
    static func updated(
        objectApiName: String,
        recordID: UUID,
        actorID: UUID?,
        ownerID: UUID?,
        priorOwnerID: UUID?,
        before: [String: JSONValue],
        after: [String: JSONValue]
    ) -> RecordChange? {
        let changed = changedKeys(before: before, after: after)
        let ownerMoved = ownerID != priorOwnerID
        guard !changed.isEmpty || ownerMoved else { return nil }
        var prior: [String: JSONValue] = [:]
        for key in changed {
            prior[key] = before[key] ?? .null
        }
        return RecordChange(
            kind: .updated,
            objectApiName: objectApiName,
            recordID: recordID,
            actorID: actorID,
            ownerID: ownerID,
            priorOwnerID: ownerMoved ? priorOwnerID : nil,
            data: after,
            prior: prior
        )
    }

    /// Keys whose value differs, treating a missing key and an explicit null as
    /// the same thing — the JSONB blob uses both to mean "no value".
    static func changedKeys(before: [String: JSONValue], after: [String: JSONValue]) -> [String] {
        Set(before.keys).union(after.keys)
            .filter { (before[$0] ?? .null) != (after[$0] ?? .null) }
            .sorted()
    }
}
