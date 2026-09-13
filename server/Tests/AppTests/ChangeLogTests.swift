import Fluent
import XCTest
@testable import App

/// The event feed and the audit trail, against every database.
///
/// Both are written from one `RecordChange` on the record's own transaction, so
/// these assert the two together: what one says happened, the other has to
/// agree with.
final class ChangeLogTests: DualDriverTestCase {
    private func setUp(_ harness: DatabaseHarness) async throws -> (AuthContext, RecordService) {
        for schema in Fixture.all { try await harness.define(schema) }
        let user = try await harness.makeUser()
        return (user, harness.records(user))
    }

    private func events(_ harness: DatabaseHarness) async throws -> [EventRow] {
        try await EventRow.query(on: harness.db).sort(\.$id).all()
    }

    private func history(_ harness: DatabaseHarness) async throws -> [FieldHistoryRow] {
        try await FieldHistoryRow.query(on: harness.db).sort(\.$id).all()
    }

    func testEveryWriteAppendsAnEvent() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)

            let org = try await records.create(schema: Fixture.org,
                                               input: ["name": .string("Acme"), "city": .string("Austin")],
                                               ownerID: nil)
            _ = try await records.update(schema: Fixture.org, id: org.id,
                                         input: ["city": .string("Dallas")], ownerID: nil)
            try await records.delete(schema: Fixture.org, id: org.id)

            let rows = try await events(harness)
            XCTAssertEqual(rows.map(\.type), ["created", "updated", "deleted"])
            XCTAssertEqual(rows.map(\.recordID), [org.id, org.id, org.id])

            // An update carries only what changed, against the whole record.
            XCTAssertEqual(rows[1].prior?["city"]?.stringValue, "Austin")
            XCTAssertNil(rows[1].prior?["name"], "an unchanged field is not in prior")
            XCTAssertEqual(rows[1].data["city"]?.stringValue, "Dallas")
            XCTAssertEqual(rows[1].data["name"]?.stringValue, "Acme")

            // The delete carries the record's final state, not an empty blob.
            XCTAssertEqual(rows[2].data["city"]?.stringValue, "Dallas")
        }
    }

    func testASaveThatChangesNothingRecordsNothing() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)

            let org = try await records.create(schema: Fixture.org, input: ["name": .string("Acme")], ownerID: nil)
            let after = try await events(harness)
            _ = try await records.update(schema: Fixture.org, id: org.id,
                                         input: ["name": .string("Acme")], ownerID: nil)

            let eventCount = try await events(harness).count
            let historyCount = try await history(harness).count
            XCTAssertEqual(eventCount, after.count, "a no-op save emits nothing")
            XCTAssertEqual(historyCount, 1, "and records no history")
        }
    }

    func testHistoryRecordsOneRowPerChangedField() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)

            let org = try await records.create(schema: Fixture.org,
                                               input: ["name": .string("Acme"), "city": .string("Austin")],
                                               ownerID: nil)
            _ = try await records.update(schema: Fixture.org, id: org.id,
                                         input: ["name": .string("Acme Corp"), "city": .string("Dallas")],
                                         ownerID: nil)

            let rows = try await history(harness)
            XCTAssertEqual(rows.first?.changeType, "created")
            XCTAssertNil(rows.first?.fieldApiName, "a create is one snapshot, not a row per field")
            XCTAssertEqual(rows.first?.newValue?.objectValue?["name"]?.stringValue, "Acme")

            let updates = rows.filter { $0.changeType == "updated" }
            XCTAssertEqual(updates.compactMap(\.fieldApiName).sorted(), ["city", "name"])
            let city = updates.first { $0.fieldApiName == "city" }
            XCTAssertEqual(city?.oldValue?.stringValue, "Austin")
            XCTAssertEqual(city?.newValue?.stringValue, "Dallas")
        }
    }

    /// A checkbox is the case that first broke: Fluent binds a bare JSONValue to
    /// whatever primitive it encodes as, which a JSON column rejects.
    func testHistoryStoresEveryValueTypeItIsGiven() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)

            let org = try await records.create(schema: Fixture.org, input: ["name": .string("Acme")], ownerID: nil)
            let deal = try await records.create(schema: Fixture.deal,
                                                input: ["title": .string("Renewal"),
                                                        "amount": .number(100),
                                                        "closed": .bool(false),
                                                        "org": .string(org.id.uuidString)],
                                                ownerID: nil)
            _ = try await records.update(schema: Fixture.deal, id: deal.id,
                                         input: ["closed": .bool(true), "amount": .number(250)], ownerID: nil)

            let updates = try await history(harness).filter { $0.changeType == "updated" }
            let closed = updates.first { $0.fieldApiName == "closed" }
            XCTAssertEqual(closed?.oldValue?.boolValue, false)
            XCTAssertEqual(closed?.newValue?.boolValue, true)
            let amount = updates.first { $0.fieldApiName == "amount" }
            XCTAssertEqual(amount?.newValue?.doubleValue, 250)
        }
    }

    func testUntrackedFieldsAreLeftOutOfHistoryButStillPublished() async throws {
        try await forEachDatabase { harness in
            var schema = Fixture.org
            schema.fields = schema.fields.map { field in
                var copy = field
                if copy.apiName == "city" { copy.trackHistory = false }
                return copy
            }
            try await harness.define(schema)
            let user = try await harness.makeUser()
            let records = harness.records(user)

            let org = try await records.create(schema: schema, input: ["name": .string("Acme")], ownerID: nil)
            let before = try await history(harness).count
            _ = try await records.update(schema: schema, id: org.id, input: ["city": .string("Dallas")], ownerID: nil)

            let afterCount = try await history(harness).count
            XCTAssertEqual(afterCount, before, "an untracked field records no history")
            // Tracking is an audit setting, not a publishing one: integrations
            // still need the change to stay in sync.
            let published = try await events(harness).last?.prior?.keys.contains("city")
            XCTAssertEqual(published, true)
        }
    }

    func testACascadeIsPublishedForEveryRecordItTouches() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)

            // `note.deal` cascades and `note.org` clears, so one delete of each
            // parent covers both branches.
            let org = try await records.create(schema: Fixture.org, input: ["name": .string("Acme")], ownerID: nil)
            let deal = try await records.create(schema: Fixture.deal,
                                                input: ["title": .string("Renewal"), "org": .string(org.id.uuidString)],
                                                ownerID: nil)
            let note = try await records.create(schema: Fixture.note,
                                                input: ["body": .string("Called"), "deal": .string(deal.id.uuidString)],
                                                ownerID: nil)
            let orphan = try await records.create(schema: Fixture.org, input: ["name": .string("Beta")], ownerID: nil)
            let clearing = try await records.create(schema: Fixture.note,
                                                    input: ["body": .string("Intro"), "org": .string(orphan.id.uuidString)],
                                                    ownerID: nil)

            try await records.delete(schema: Fixture.deal, id: deal.id)
            try await records.delete(schema: Fixture.org, id: orphan.id)

            let rows = try await events(harness)
            XCTAssertNotNil(rows.first { $0.recordID == note.id && $0.type == "deleted" },
                            "a cascaded child is published, not silently dropped")
            XCTAssertNotNil(rows.first { $0.recordID == deal.id && $0.type == "deleted" })

            let cleared = rows.first { $0.recordID == clearing.id && $0.type == "updated" }
            XCTAssertNotNil(cleared, "clearing a child's lookup is published")
            XCTAssertEqual(cleared?.prior?["org"]?.stringValue, orphan.id.uuidString)
            XCTAssertNil(cleared?.data["org"], "and the lookup is gone from the record")
        }
    }

    /// The feed's lag window only means anything if the timestamp written and
    /// the cutoff read come from one clock. Behind a load balancer the servers'
    /// own clocks are not that clock, so neither side may use them.
    func testTimestampsComeFromTheDatabaseNotTheServer() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)

            let before = try await DatabaseClock.now(on: harness.db)
            _ = try await records.create(schema: Fixture.org, input: ["name": .string("Acme")], ownerID: nil)
            let after = try await DatabaseClock.now(on: harness.db)

            let stamped = try await events(harness).first?.occurredAt
            let unwrapped = try XCTUnwrap(stamped)
            XCTAssertGreaterThanOrEqual(unwrapped, before.addingTimeInterval(-1))
            XCTAssertLessThanOrEqual(unwrapped, after.addingTimeInterval(1))
        }
    }

    /// One write is one moment. A cascade writes many rows across several
    /// objects, and they describe a single atomic change — so they carry a
    /// single timestamp, not one per row.
    func testEverythingOneWriteTouchesSharesATimestamp() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)

            let org = try await records.create(schema: Fixture.org, input: ["name": .string("Acme")], ownerID: nil)
            let deal = try await records.create(schema: Fixture.deal,
                                                input: ["title": .string("Renewal"), "org": .string(org.id.uuidString)],
                                                ownerID: nil)
            _ = try await records.create(schema: Fixture.note,
                                         input: ["body": .string("Called"), "deal": .string(deal.id.uuidString)],
                                         ownerID: nil)

            let mark = try await events(harness).count
            try await records.delete(schema: Fixture.deal, id: deal.id)

            let cascade = try await events(harness).dropFirst(mark)
            XCTAssertGreaterThan(cascade.count, 1, "the cascade should touch more than one record")
            XCTAssertEqual(Set(cascade.map(\.occurredAt)).count, 1,
                           "every row of one cascade carries the same moment")
        }
    }

    /// Pruning takes a lock so that one server does it rather than all of them.
    /// The lock is transaction-scoped, so the commit releases it — a
    /// session-scoped one would be held by whichever pooled connection ran the
    /// first prune and would wedge every prune after it.
    func testPruningCanRunAgainAfterwards() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)
            _ = try await records.create(schema: Fixture.org, input: ["name": .string("Acme")], ownerID: nil)

            let first = try await EventRetention.prune(on: harness.db)
            let second = try await EventRetention.prune(on: harness.db)
            XCTAssertNotNil(first, "the first prune claims the lock")
            XCTAssertNotNil(second, "and the commit releases it for the next one")
        }
    }

    func testPruningKeepsWhatIsInsideTheWindow() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)
            _ = try await records.create(schema: Fixture.org, input: ["name": .string("Acme")], ownerID: nil)

            let prunedFresh = try await EventRetention.prune(on: harness.db)
            let keptCount = try await events(harness).count
            XCTAssertEqual(prunedFresh, 0, "a fresh event is not pruned")
            XCTAssertEqual(keptCount, 1)

            // Age the event past the retention window.
            let stale = Date().addingTimeInterval(-Double(EventRetention.days) * 86_400 - 60)
            for row in try await events(harness) {
                row.occurredAt = stale
                try await row.save(on: harness.db)
            }

            let pruned = try await EventRetention.prune(on: harness.db)
            let remaining = try await events(harness).count
            let historyKept = try await history(harness).isEmpty
            XCTAssertEqual(pruned, 1)
            XCTAssertEqual(remaining, 0)
            XCTAssertEqual(historyKept, false, "history is never pruned with it")
        }
    }
}
