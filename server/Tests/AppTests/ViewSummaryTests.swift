import Fluent
import XCTest
@testable import App

/// Summarizing happens in SQL, so both engines have to agree on the groups,
/// the totals, and what is refused.
final class ViewSummaryTests: DualDriverTestCase {
    private func seed(_ harness: DatabaseHarness) async throws -> RecordService {
        for schema in Fixture.all { try await harness.define(schema) }
        let user = try await harness.makeUser()
        let records = harness.records(user)
        for (title, stage, amount) in [
            ("Spring Appeal", "won", 500.0),
            ("Summer Drive", "won", 250.0),
            ("Autumn Gala", "open", 1000.0),
            ("Winter Fund", "lost", 75.0),
            ("Quiet Ask", "open", 0.0),
        ] {
            _ = try await records.create(schema: Fixture.deal,
                                         input: ["title": .string(title), "stage": .string(stage),
                                                 "amount": .number(amount)],
                                         ownerID: nil)
        }
        return records
    }

    private func definition(summarizeBy: [String] = ["stage"],
                            aggregates: [ViewAggregate] = [ViewAggregate(function: .sum, field: "amount")]) -> ViewDef {
        ViewDef(objectApiName: "deal", columns: ["title", "stage", "amount"],
                summarizeBy: summarizeBy, aggregates: aggregates)
    }

    func testGroupsCarryTheirCountAndTotals() async throws {
        try await forEachDatabase { harness in
            let records = try await seed(harness)
            let result = try await records.summarize(schema: Fixture.deal, query: RecordListQuery(),
                                                     definition: definition())

            XCTAssertEqual(result.groups.map(\.keys), [["lost"], ["open"], ["won"]], "grouped and ordered by the key")
            XCTAssertEqual(result.groups.map(\.count), [1, 2, 2])
            XCTAssertEqual(result.groups.map { $0.values["sum:amount"] ?? nil }, [75, 1000, 750])

            XCTAssertEqual(result.total.count, 5, "the totals row spans every matching record")
            XCTAssertEqual(result.total.values["sum:amount"] ?? nil, 1825)
        }
    }

    func testFiltersNarrowTheSummaryToo() async throws {
        try await forEachDatabase { harness in
            let records = try await seed(harness)
            let query = RecordListQuery(filters: [ViewFilter(field: "stage", op: .ne, value: .string("lost"))])
            let result = try await records.summarize(schema: Fixture.deal, query: query, definition: definition())

            XCTAssertEqual(result.groups.map(\.keys), [["open"], ["won"]], "the filtered-out group disappears")
            XCTAssertEqual(result.total.count, 4)
            XCTAssertEqual(result.total.values["sum:amount"] ?? nil, 1750)
        }
    }

    func testEveryAggregateFunction() async throws {
        try await forEachDatabase { harness in
            let records = try await seed(harness)
            let aggregates = [
                ViewAggregate(function: .count),
                ViewAggregate(function: .avg, field: "amount"),
                ViewAggregate(function: .min, field: "amount"),
                ViewAggregate(function: .max, field: "amount"),
            ]
            let result = try await records.summarize(
                schema: Fixture.deal, query: RecordListQuery(),
                definition: definition(summarizeBy: ["stage"], aggregates: aggregates))

            let won = try XCTUnwrap(result.groups.first { $0.keys == ["won"] })
            XCTAssertEqual(won.values["count"] ?? nil, 2)
            XCTAssertEqual(won.values["avg:amount"] ?? nil, 375)
            XCTAssertEqual(won.values["min:amount"] ?? nil, 250)
            XCTAssertEqual(won.values["max:amount"] ?? nil, 500)
        }
    }

    func testTwoLevelsOfGrouping() async throws {
        try await forEachDatabase { harness in
            let records = try await seed(harness)
            _ = try await records.create(schema: Fixture.deal,
                                         input: ["title": .string("Repeat Gift"), "stage": .string("won"),
                                                 "amount": .number(500), "closed": .bool(true)],
                                         ownerID: nil)
            let result = try await records.summarize(
                schema: Fixture.deal, query: RecordListQuery(),
                definition: definition(summarizeBy: ["stage", "closed"]))

            XCTAssertEqual(result.groups.count, 4, "three stages, one of them split by closed")
            let closedWon = try XCTUnwrap(result.groups.last)
            XCTAssertEqual(closedWon.keys.first, "won")
            XCTAssertEqual(closedWon.count, 1)
        }
    }

    func testWhatCannotBeSummarized() async throws {
        try await forEachDatabase { harness in
            let records = try await seed(harness)

            // A formula is worked out per record after the read, so there is
            // nothing in the table to group on.
            XCTAssertThrowsError(try records.validateSummary(
                schema: Fixture.deal, definition: definition(summarizeBy: ["shoutTitle"])))

            // Summing text is meaningless; the view is refused when it is saved.
            XCTAssertThrowsError(try records.validateSummary(
                schema: Fixture.deal,
                definition: definition(aggregates: [ViewAggregate(function: .sum, field: "title")])))

            // Three levels is more than the display supports.
            XCTAssertThrowsError(try records.validateSummary(
                schema: Fixture.deal, definition: definition(summarizeBy: ["stage", "closed", "title"])))

            XCTAssertNoThrow(try records.validateSummary(schema: Fixture.deal, definition: definition()))
        }
    }

    func testRowsLandUnderTheirOwnGroupHeading() async throws {
        try await forEachDatabase { harness in
            let records = try await seed(harness)
            // Grouping by a checkbox is where the engines disagree most: one
            // returns "true", the other 1.
            let definition = ViewDef(objectApiName: "deal", columns: ["title", "closed"],
                                     summarizeBy: ["closed"],
                                     aggregates: [ViewAggregate(function: .sum, field: "amount")],
                                     showRows: true)
            let run = try await records.run(schema: Fixture.deal, query: RecordListQuery(), definition: definition)
            let summary = try XCTUnwrap(run.summary)

            XCTAssertEqual(summary.groups.map(\.keys), [["false"]], "every seeded deal is open")
            XCTAssertEqual(summary.groups.first?.records.count, 5, "[\(harness.driver)] rows found their group")
            XCTAssertEqual(summary.groups.first?.count, 5)

            // A number groups the same way whether it arrives as 500 or 500.0.
            let byAmount = ViewDef(objectApiName: "deal", columns: ["title"], summarizeBy: ["amount"],
                                   aggregates: [ViewAggregate(function: .count)], showRows: true)
            let amounts = try await records.run(schema: Fixture.deal, query: RecordListQuery(), definition: byAmount)
            let groups = try XCTUnwrap(amounts.summary).groups
            XCTAssertEqual(groups.map(\.keys), [["0"], ["75"], ["250"], ["500"], ["1000"]])
            XCTAssertTrue(groups.allSatisfy { $0.records.count == 1 },
                          "[\(harness.driver)] every row placed: \(groups.map { ($0.keys, $0.records.count) })")
        }
    }

    func testAViewOfGroupsAloneReadsNoRecords() async throws {
        try await forEachDatabase { harness in
            let records = try await seed(harness)
            let definition = ViewDef(objectApiName: "deal", columns: ["title"], summarizeBy: ["stage"],
                                     aggregates: [ViewAggregate(function: .count)], showRows: false)
            let run = try await records.run(schema: Fixture.deal, query: RecordListQuery(), definition: definition)
            XCTAssertTrue(run.page.records.isEmpty, "no records were read")
            XCTAssertEqual(run.page.total, 5, "but the total still counts them")
            XCTAssertEqual(try XCTUnwrap(run.summary).groups.count, 3)
        }
    }

    func testHiddenFieldsCannotBeGrouped() async throws {
        try await forEachDatabase { harness in
            for schema in Fixture.all { try await harness.define(schema) }
            var permissions = PermissionSet()
            permissions.objects["deal"] = ObjectPermission(read: true, viewAll: true)
            permissions.fields["deal.amount"] = .hidden
            let limited = harness.records(try await harness.makeUser(isAdmin: false, permissions: permissions))

            XCTAssertThrowsError(try limited.validateSummary(
                schema: Fixture.deal,
                definition: definition(aggregates: [ViewAggregate(function: .sum, field: "amount")])),
                "a total would reveal a field the profile cannot see")
        }
    }
}
