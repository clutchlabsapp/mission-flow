import Fluent
import XCTest
@testable import App

/// Record writes, validation and deletion, run against every database.
final class RecordLifecycleTests: DualDriverTestCase {
    private func setUp(_ harness: DatabaseHarness) async throws -> (AuthContext, RecordService) {
        for schema in Fixture.all { try await harness.define(schema) }
        let user = try await harness.makeUser()
        return (user, harness.records(user))
    }

    func testCreateReadUpdateDelete() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)

            let created = try await records.create(schema: Fixture.org,
                                                   input: ["name": .string("Acme"), "city": .string("Austin")],
                                                   ownerID: nil)
            XCTAssertEqual(created.data["name"]?.stringValue, "Acme")

            let fetched = try await records.get(schema: Fixture.org, id: created.id)
            XCTAssertEqual(fetched.data["city"]?.stringValue, "Austin")

            let updated = try await records.update(schema: Fixture.org, id: created.id,
                                                   input: ["city": .string("Dallas")], ownerID: nil)
            XCTAssertEqual(updated.data["city"]?.stringValue, "Dallas")
            XCTAssertEqual(updated.data["name"]?.stringValue, "Acme", "untouched fields survive an update")

            try await records.delete(schema: Fixture.org, id: created.id)
            let page = try await records.list(schema: Fixture.org, query: RecordListQuery())
            XCTAssertEqual(page.total, 0)
        }
    }

    func testRequiredAndValidationRulesBlockSaves() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)

            await XCTAssertThrowsErrorAsync(
                try await records.create(schema: Fixture.deal, input: ["amount": .number(5)], ownerID: nil),
                "title is required")

            await XCTAssertThrowsErrorAsync(
                try await records.create(schema: Fixture.deal,
                                         input: ["title": .string("x"), "amount": .number(-1)], ownerID: nil),
                "the validation rule blocks a negative amount")
        }
    }

    func testUniqueFieldsAreEnforced() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)
            _ = try await records.create(schema: Fixture.org,
                                         input: ["name": .string("A"), "code": .string("ABC")], ownerID: nil)

            await XCTAssertThrowsErrorAsync(
                try await records.create(schema: Fixture.org,
                                         input: ["name": .string("B"), "code": .string("ABC")], ownerID: nil),
                "a duplicate code is refused")

            // The same value on the same record is not a duplicate of itself.
            let other = try await records.create(schema: Fixture.org,
                                                 input: ["name": .string("C"), "code": .string("XYZ")], ownerID: nil)
            let updated = try await records.update(schema: Fixture.org, id: other.id,
                                                   input: ["city": .string("Reno")], ownerID: nil)
            XCTAssertEqual(updated.data["code"]?.stringValue, "XYZ")
        }
    }

    func testAutoNumbersIncrementAndNeverRepeat() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)

            let first = try await records.create(schema: Fixture.deal, input: ["title": .string("One")], ownerID: nil)
            let second = try await records.create(schema: Fixture.deal, input: ["title": .string("Two")], ownerID: nil)
            XCTAssertEqual(first.data["number"]?.stringValue, "D-1")
            XCTAssertEqual(second.data["number"]?.stringValue, "D-2")

            try await records.delete(schema: Fixture.deal, id: second.id)
            let third = try await records.create(schema: Fixture.deal, input: ["title": .string("Three")], ownerID: nil)
            XCTAssertEqual(third.data["number"]?.stringValue, "D-3", "a deleted record's number is not reused")
        }
    }

    func testDeleteConstraints() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)
            let org = try await records.create(schema: Fixture.org, input: ["name": .string("Acme")], ownerID: nil)
            let deal = try await records.create(schema: Fixture.deal,
                                                input: ["title": .string("Deal"), "org": .string(org.id.uuidString)],
                                                ownerID: nil)
            _ = try await records.create(schema: Fixture.note,
                                         input: ["body": .string("hello"), "deal": .string(deal.id.uuidString),
                                                 "org": .string(org.id.uuidString)],
                                         ownerID: nil)

            // restrict: the org cannot go while a deal points at it
            await XCTAssertThrowsErrorAsync(
                try await records.delete(schema: Fixture.org, id: org.id),
                "restrict blocks the delete")

            // cascade: deleting the deal takes its notes, and setNull clears the
            // note's org lookup — but the whole thing rolls back above, so the
            // note is still here first
            var notes = try await records.list(schema: Fixture.note, query: RecordListQuery())
            XCTAssertEqual(notes.total, 1, "the blocked delete rolled everything back")

            try await records.delete(schema: Fixture.deal, id: deal.id)
            notes = try await records.list(schema: Fixture.note, query: RecordListQuery())
            XCTAssertEqual(notes.total, 0, "cascade removed the note with its deal")
        }
    }

    func testSetNullClearsTheLookup() async throws {
        try await forEachDatabase { harness in
            let (_, records) = try await setUp(harness)
            let org = try await records.create(schema: Fixture.org, input: ["name": .string("Acme")], ownerID: nil)
            let note = try await records.create(schema: Fixture.note,
                                                input: ["body": .string("hi"), "org": .string(org.id.uuidString)],
                                                ownerID: nil)

            try await records.delete(schema: Fixture.org, id: org.id)
            let after = try await records.get(schema: Fixture.note, id: note.id)
            XCTAssertTrue((after.data["org"] ?? .null).isBlank, "setNull cleared the lookup")
        }
    }
}

/// XCTAssertThrowsError has no async form.
func XCTAssertThrowsErrorAsync<T>(
    _ expression: @autoclosure () async throws -> T,
    _ message: String = "", file: StaticString = #filePath, line: UInt = #line
) async {
    do {
        _ = try await expression()
        XCTFail("expected an error: \(message)", file: file, line: line)
    } catch {
        // expected
    }
}
