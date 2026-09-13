import Fluent
import SQLKit
import Vapor

/// Prunes the event log on a retention window. The log is a delivery queue, not
/// the audit trail — a consumer that has been down longer than this needs a full
/// resync rather than a catch-up.
enum EventRetention {
    static var days: Int {
        max(Int(Environment.get("EVENT_RETENTION_DAYS") ?? "7") ?? 7, 1)
    }

    /// Identifies this job to Postgres' advisory lock table. An arbitrary
    /// constant; it only has to differ from any other advisory lock the
    /// application takes.
    private static let lockKey = 8_471_022

    /// Deletes events past the retention window, if this server is the one
    /// doing it.
    ///
    /// Every server runs the timer, so behind a load balancer they would all
    /// wake at the hour and delete the same rows — correct, since the delete is
    /// idempotent, but they would contend on every row for no reason. A
    /// transaction-scoped advisory lock lets exactly one of them through and
    /// the rest return immediately; it is released by the commit, so a server
    /// that dies mid-prune cannot leave the lock held.
    ///
    /// Returns the number of events deleted, or nil when another server was
    /// already pruning.
    static func prune(on db: any Database) async throws -> Int? {
        try await db.transaction { transaction in
            guard try await claim(on: transaction) else { return nil }

            // The cutoff comes from the database's clock, like every other
            // moment the feed depends on — see `DatabaseClock`.
            let now = try await DatabaseClock.now(on: transaction)
            let cutoff = now.addingTimeInterval(-Double(days) * 86_400)

            let stale = try await EventRow.query(on: transaction).filter(\.$occurredAt < cutoff).count()
            guard stale > 0 else { return 0 }
            try await EventRow.query(on: transaction).filter(\.$occurredAt < cutoff).delete()
            return stale
        }
    }

    /// True when this server may prune. SQLite has no advisory locks and no
    /// second server to race with, so it always may.
    private static func claim(on db: any Database) async throws -> Bool {
        guard let sql = db as? any SQLDatabase, RecordDialect(sql).flavor == .postgres else {
            return true
        }
        let row = try await sql.raw("SELECT pg_try_advisory_xact_lock(\(bind: lockKey)) AS claimed").first()
        return (try? row?.decode(column: "claimed", as: Bool.self)) ?? false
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
                    if let deleted = try await prune(on: app.db), deleted > 0 {
                        app.logger.info("Pruned \(deleted) events older than \(days) days")
                    }
                } catch {
                    app.logger.warning("Event pruning failed: \(String(reflecting: error))")
                }
            }
        }
    }
}
