import Fluent

/// Fans one record change out to every log that wants it. Callers pass the
/// transaction the record itself was written on, which is what makes the
/// outbox guarantee hold.
struct ChangeLog {
    let db: Database

    func record(_ change: RecordChange) async throws {
        try await EventRow(change).save(on: db)
    }

    func record(_ change: RecordChange?) async throws {
        guard let change else { return }
        try await record(change)
    }
}
