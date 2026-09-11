import Fluent
import XCTest
@testable import App

/// Filtering, sorting, paging and search must behave identically on either
/// engine — this is where their JSON syntax diverges most.
final class RecordQueryIntegrationTests: DualDriverTestCase {
    private func seed(_ harness: DatabaseHarness) async throws -> (AuthContext, RecordService, UUID) {
        for schema in Fixture.all { try await harness.define(schema) }
        let user = try await harness.makeUser()
        let records = harness.records(user)

        let org = try await records.create(schema: Fixture.org,
                                           input: ["name": .string("Acme"), "city": .string("Austin")],
                                           ownerID: nil)

        for (title, amount, stage, closed, date, tags) in [
            ("Alpha", 100.0, "open", false, "2026-01-15", ["urgent"]),
            ("Bravo", 2500.5, "won", true, "2026-03-01", ["renewal", "grant"]),
            ("Charlie", 50.0, "lost", false, "2026-06-30", ["grant"]),
            ("Delta", 900.0, "won", true, "2026-02-20", [String]()),
        ] {
            _ = try await records.create(schema: Fixture.deal, input: [
                "title": .string(title), "amount": .number(amount), "stage": .string(stage),
                "closed": .bool(closed), "closeDate": .string(date),
                "tags": .array(tags.map { .string($0) }),
                "org": .string(org.id.uuidString),
            ], ownerID: nil)
        }
        return (user, records, org.id)
    }

    private func assertMatches(_ actual: [String], _ expected: [String],
                               file: StaticString = #filePath, line: UInt = #line) {
        XCTAssertEqual(actual, expected, file: file, line: line)
    }

    private func titles(_ page: RecordPage) -> [String] {
        page.records.compactMap { $0.data["title"]?.stringValue }
    }

    func testFiltersAcrossEveryFieldType() async throws {
        try await forEachDatabase { harness in
            let (_, records, orgID) = try await seed(harness)

            func filtered(_ filters: [ReportFilter], logic: String? = nil) async throws -> [String] {
                let page = try await records.list(schema: Fixture.deal,
                                                  query: RecordListQuery(filters: filters, filterLogic: logic))
                return titles(page).sorted()
            }

            // text
            assertMatches(try await filtered([.init(field: "title", op: .eq, value: .string("Alpha"))]), ["Alpha"])
            assertMatches(try await filtered([.init(field: "title", op: .contains, value: .string("ravo"))]), ["Bravo"])
            assertMatches(try await filtered([.init(field: "title", op: .startsWith, value: .string("Char"))]), ["Charlie"])
            // case-insensitivity is a dialect difference worth pinning down
            assertMatches(try await filtered([.init(field: "title", op: .contains, value: .string("ALPHA"))]), ["Alpha"])

            // number
            assertMatches(try await filtered([.init(field: "amount", op: .gte, value: .number(900))]), ["Bravo", "Delta"])
            assertMatches(try await filtered([.init(field: "amount", op: .lt, value: .number(100))]), ["Charlie"])

            // checkbox — stored as a JSON boolean, read back as text on one
            // engine and as an integer on the other
            assertMatches(try await filtered([.init(field: "closed", op: .eq, value: .bool(true))]), ["Bravo", "Delta"])
            assertMatches(try await filtered([.init(field: "closed", op: .eq, value: .bool(false))]), ["Alpha", "Charlie"])

            // date, compared as text
            assertMatches(try await filtered([.init(field: "closeDate", op: .gte, value: .string("2026-03-01"))]),
                           ["Bravo", "Charlie"])

            // picklist
            assertMatches(try await filtered([.init(field: "stage", op: .eq, value: .string("won"))]), ["Bravo", "Delta"])

            // multi-select containment
            assertMatches(try await filtered([.init(field: "tags", op: .includes, value: .string("grant"))]),
                           ["Bravo", "Charlie"])
            assertMatches(try await filtered([.init(field: "tags", op: .includes,
                                                     value: .array([.string("urgent"), .string("renewal")]))]),
                           ["Alpha", "Bravo"])

            // blank and not blank
            assertMatches(try await filtered([.init(field: "tags", op: .isNull)]), ["Delta"])

            // lookup, which is what a related list runs
            let byLookup = try await filtered([.init(field: "org", op: .eq, value: .string(orgID.uuidString))])
            XCTAssertEqual(byLookup.count, 4)

            // filter logic
            assertMatches(try await filtered([
                .init(field: "stage", op: .eq, value: .string("won")),
                .init(field: "amount", op: .gte, value: .number(2000)),
                .init(field: "title", op: .eq, value: .string("Alpha")),
            ], logic: "(1 AND 2) OR 3"), ["Alpha", "Bravo"])
        }
    }

    func testSortingPagingAndSearch() async throws {
        try await forEachDatabase { harness in
            let (_, records, _) = try await seed(harness)

            let byAmount = try await records.list(schema: Fixture.deal,
                                                  query: RecordListQuery(sortField: "amount", sortDirection: .desc))
            XCTAssertEqual(titles(byAmount), ["Bravo", "Delta", "Alpha", "Charlie"],
                           "numbers sort numerically, not as text")

            let byTitle = try await records.list(schema: Fixture.deal,
                                                 query: RecordListQuery(sortField: "title", sortDirection: .asc))
            XCTAssertEqual(titles(byTitle), ["Alpha", "Bravo", "Charlie", "Delta"])

            let firstPage = try await records.list(schema: Fixture.deal,
                                                   query: RecordListQuery(page: 1, pageSize: 2,
                                                                          sortField: "title", sortDirection: .asc))
            let secondPage = try await records.list(schema: Fixture.deal,
                                                    query: RecordListQuery(page: 2, pageSize: 2,
                                                                           sortField: "title", sortDirection: .asc))
            XCTAssertEqual(titles(firstPage), ["Alpha", "Bravo"])
            XCTAssertEqual(titles(secondPage), ["Charlie", "Delta"])
            XCTAssertEqual(firstPage.total, 4, "the total counts every match, not just the page")

            let searched = try await records.list(schema: Fixture.deal, query: RecordListQuery(search: "brav"))
            XCTAssertEqual(titles(searched), ["Bravo"], "search ignores case on both engines")
        }
    }
}
