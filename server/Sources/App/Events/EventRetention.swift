import Fluent
import Vapor

/// Prunes the event log on a retention window. The log is a delivery queue, not
/// the audit trail — a consumer that has been down longer than this needs a full
/// resync rather than a catch-up.
enum EventRetention {
    static var days: Int {
        max(Int(Environment.get("EVENT_RETENTION_DAYS") ?? "7") ?? 7, 1)
    }

    static func prune(on db: Database) async throws -> Int {
        // A bound cutoff rather than the database's own date arithmetic, which
        // differs between the two engines — and `occurred_at` is stamped by the
        // app anyway, so this compares like with like.
        let cutoff = Date().addingTimeInterval(-Double(days) * 86_400)
        let stale = try await EventRow.query(on: db).filter(\.$occurredAt < cutoff).count()
        guard stale > 0 else { return 0 }
        try await EventRow.query(on: db).filter(\.$occurredAt < cutoff).delete()
        return stale
    }

    /// Runs hourly. The first pass is deliberately delayed so the one-shot
    /// `migrate` and `seed` commands exit before it would ever fire.
    static func schedule(on app: Application) {
        app.eventLoopGroup.next().scheduleRepeatedAsyncTask(
            initialDelay: .minutes(10),
            delay: .hours(1)
        ) { _ in
            app.eventLoopGroup.next().makeFutureWithTask {
                do {
                    let deleted = try await prune(on: app.db)
                    if deleted > 0 {
                        app.logger.info("Pruned \(deleted) events older than \(days) days")
                    }
                } catch {
                    app.logger.warning("Event pruning failed: \(String(reflecting: error))")
                }
            }
        }
    }
}
