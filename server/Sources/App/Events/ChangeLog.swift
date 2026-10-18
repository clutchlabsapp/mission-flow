import Foundation
import Fluent

/// Fans one record change out to every log that wants it. Callers pass the
/// transaction the record itself was written on, which is what makes the
/// outbox guarantee hold — and what stops the feed and the audit trail from
/// ever disagreeing about what happened.
struct ChangeLog {
    let db: Database
    let schema: ObjectSchema

    func record(_ change: RecordChange) async throws {
        // One timestamp for both logs: they describe the same moment.
        let at = Date()
        // Both logs keep encrypted fields encrypted, as the record does.
        let sealed = try sealing(change)
        try await EventRow(sealed, occurredAt: at).save(on: db)
        try await appendHistory(sealed, at: at)
    }

    private func sealing(_ change: RecordChange) throws -> RecordChange {
        guard !schema.encryptedFields.isEmpty else { return change }
        let cipher = FieldCipher.shared
        return RecordChange(
            kind: change.kind,
            objectApiName: change.objectApiName,
            recordID: change.recordID,
            actorID: change.actorID,
            ownerID: change.ownerID,
            priorOwnerID: change.priorOwnerID,
            data: try cipher.seal(change.data, schema: schema),
            prior: try change.prior.map { try cipher.seal($0, schema: schema) }
        )
    }

    func record(_ change: RecordChange?) async throws {
        guard let change else { return }
        try await record(change)
    }

    /// A file arriving on a record or leaving it is a change to that record, so
    /// it goes on the feed like any other — by name and size. The bytes never
    /// travel: a consumer that wants them asks for the file.
    func recordAttachment(_ kind: AttachmentChange, file: StoredFile, recordID: UUID, actorID: UUID?) async throws {
        try await EventRow(
            objectApiName: schema.apiName,
            type: kind.rawValue,
            recordID: recordID,
            actorID: actorID,
            data: [
                "filename": .string(file.filename),
                "contentType": .string(file.contentType),
                "size": .number(Double(file.size)),
                "sha256": .string(file.sha256),
                "fileId": .string(file.id?.uuidString ?? ""),
            ]
        ).save(on: db)
    }

    enum AttachmentChange: String {
        case attached = "fileAttached"
        case detached = "fileDetached"
    }

    // MARK: - Audit trail

    private func appendHistory(_ change: RecordChange, at: Date) async throws {
        for row in historyRows(change, at: at) {
            try await row.save(on: db)
        }
    }

    private func historyRows(_ change: RecordChange, at: Date) -> [FieldHistoryRow] {
        func row(
            _ changeType: String,
            field: String? = nil,
            old: JSONValue? = nil,
            new: JSONValue? = nil
        ) -> FieldHistoryRow {
            FieldHistoryRow(
                changedAt: at,
                objectApiName: change.objectApiName,
                recordID: change.recordID,
                changeType: changeType,
                fieldApiName: field,
                oldValue: old,
                newValue: new,
                actorID: change.actorID
            )
        }

        switch change.kind {
        case .created:
            // One row with a snapshot rather than a row per field: it keeps
            // "what was this when it was created" answerable without turning
            // every insert into a dozen audit writes.
            return [row("created", new: .object(snapshot(change.data)))]

        case .deleted:
            return [row("deleted", old: .object(snapshot(change.data)))]

        case .updated:
            var rows: [FieldHistoryRow] = []
            for (field, oldValue) in (change.prior ?? [:]).sorted(by: { $0.key < $1.key }) {
                guard schema.field(field)?.tracksHistory == true else { continue }
                rows.append(row(
                    "updated",
                    field: field,
                    old: oldValue,
                    new: change.data[field] ?? .null
                ))
            }
            if let priorOwnerID = change.priorOwnerID {
                rows.append(row(
                    "ownerChanged",
                    old: .string(priorOwnerID.uuidString),
                    new: change.ownerID.map { .string($0.uuidString) } ?? .null
                ))
            }
            return rows
        }
    }

    /// Tracked fields that actually hold a value. Blanks are left out so a
    /// snapshot reads as "these were set", not as a schema dump.
    private func snapshot(_ data: [String: JSONValue]) -> [String: JSONValue] {
        var result: [String: JSONValue] = [:]
        for field in schema.trackedFields {
            let value = data[field.apiName] ?? .null
            guard !value.isBlank else { continue }
            result[field.apiName] = value
        }
        return result
    }
}
