import Fluent
import SQLKit
import Vapor

/// The moment, according to the database.
///
/// The event feed withholds an event until it is older than a lag window, so a
/// consumer never steps over a row whose transaction had not yet committed.
/// That comparison only holds if the timestamp written and the cutoff read are
/// on the *same* clock.
///
/// With one server, `Date()` on both sides is that same clock. Behind a load
/// balancer it is not: a reader whose clock runs ahead of a writer's shortens
/// the window by the difference, and a difference larger than the window
/// removes it entirely — silently, because a skipped event looks exactly like
/// no event. NTP makes that unlikely, not impossible, and nothing would report
/// it if it happened.
///
/// So neither side uses its own clock. Every timestamp the feed depends on
/// comes from here, and the database is the only clock in the system.
enum DatabaseClock {
    /// Reads the database's current time.
    ///
    /// On Postgres this is `now()` — transaction start, so every row written in
    /// one transaction shares a moment, which is what they are. On SQLite it is
    /// the equivalent float; there is only ever one writer there anyway, and
    /// using the same path keeps the two engines from drifting apart in
    /// behaviour as well as in time.
    static func now(on db: any Database) async throws -> Date {
        guard let sql = db as? any SQLDatabase else {
            throw Abort(.internalServerError, reason: "SQL database required")
        }
        let dialect = RecordDialect(sql)
        guard let row = try await sql.raw("SELECT \(dialect.now) AS now").first(),
              let now = try? row.decode(column: "now", as: Date.self) else {
            throw Abort(.internalServerError, reason: "Could not read the database clock")
        }
        return now
    }
}
