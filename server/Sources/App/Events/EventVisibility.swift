import Foundation
import Vapor

/// When a written event becomes readable on the feed.
///
/// The feed is ordered by an id the database hands out when a row is inserted,
/// but rows become visible to a reader when their transaction *commits*, and
/// those two orders are not the same. Without a delay a consumer could read
/// event 8, advance its cursor, and never see event 7 landing a moment later.
///
/// So an event is held back until it is older than this window. The window is
/// therefore a promise about writes: no transaction may take longer than this
/// between logging a change and committing it. `RecordService` measures every
/// write and says so when one does.
enum EventVisibility {
    static var lagSeconds: Double {
        max(Double(Environment.get("EVENT_LAG_SECONDS") ?? "5") ?? 5, 0)
    }

    /// Events stamped before this moment can be read.
    ///
    /// Takes the moment rather than reading a clock, because the only clock
    /// this may use is the database's — see `DatabaseClock`.
    static func readableBefore(now: Date) -> Date {
        now.addingTimeInterval(-lagSeconds)
    }
}
