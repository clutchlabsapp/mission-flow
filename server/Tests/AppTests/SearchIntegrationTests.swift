import Fluent
import SQLKit
import XCTest
@testable import App

/// Search has to behave the same on both engines even though one uses FTS5 and
/// the other a trigram index.
final class SearchIntegrationTests: DualDriverTestCase {
    private func seed(_ harness: DatabaseHarness) async throws -> RecordService {
        for schema in Fixture.all { try await harness.define(schema) }
        let user = try await harness.makeUser()
        let records = harness.records(user)
        for (name, city, code) in [
            ("Bright Futures Foundation", "Austin", "BFF"),
            ("The Chen Family", "Austin", "CHEN"),
            ("Riverside Community School", "Dallas", "RIVER"),
            ("Northside Mutual", "Reno", "NORTH"),
        ] {
            _ = try await records.create(schema: Fixture.org,
                                         input: ["name": .string(name), "city": .string(city), "code": .string(code)],
                                         ownerID: nil)
        }
        return records
    }

    /// XCTAssertEqual's autoclosure cannot await, so comparisons bind first.
    private func assertFound(_ actual: [String], _ expected: [String], _ message: String = "",
                             file: StaticString = #filePath, line: UInt = #line) {
        XCTAssertEqual(actual, expected, message, file: file, line: line)
    }

    private func found(_ records: RecordService, _ term: String) async throws -> [String] {
        let page = try await records.list(schema: Fixture.org, query: RecordListQuery(search: term))
        return page.records.compactMap { $0.data["name"]?.stringValue }.sorted()
    }

    func testSubstringAndCaseInsensitiveMatching() async throws {
        try await forEachDatabase { harness in
            let records = try await seed(harness)

            let prefix = try await found(records, "Bright")
            XCTAssertEqual(prefix, ["Bright Futures Foundation"])

            // mid-word, which is what an ordinary index cannot do
            let middle = try await found(records, "side")
            XCTAssertEqual(middle, ["Northside Mutual", "Riverside Community School"])

            let mixedCase = try await found(records, "cHeN")
            XCTAssertEqual(mixedCase, ["The Chen Family"])

            let acrossWords = try await found(records, "Futures Found")
            XCTAssertEqual(acrossWords, ["Bright Futures Foundation"])

            let none = try await found(records, "zzzz")
            XCTAssertEqual(none, [])
        }
    }

    func testShortTermsStillWork() async throws {
        try await forEachDatabase { harness in
            let records = try await seed(harness)
            // Under three characters no trigram index applies, on either engine,
            // so this falls back to scanning — but it must still return the
            // right rows.
            assertFound(try await found(records, "sc"), ["Riverside Community School"])
            // and a two-character term matches mid-word, as substring search should
            assertFound(try await found(records, "ut"), ["Bright Futures Foundation", "Northside Mutual"])
        }
    }

    func testEditsAndDeletesAreReflected() async throws {
        try await forEachDatabase { harness in
            let records = try await seed(harness)
            let page = try await records.list(schema: Fixture.org, query: RecordListQuery(search: "Chen"))
            let chen = try XCTUnwrap(page.records.first)

            _ = try await records.update(schema: Fixture.org, id: chen.id,
                                         input: ["name": .string("The Okafor Family")], ownerID: nil)
            assertFound(try await found(records, "Chen"), [], "the old text stops matching")
            assertFound(try await found(records, "Okafor"), ["The Okafor Family"], "the new text matches")

            try await records.delete(schema: Fixture.org, id: chen.id)
            assertFound(try await found(records, "Okafor"), [], "a deleted record stops matching")
        }
    }

    func testSearchingAnObjectWhoseNameIsCalculated() async throws {
        try await forEachDatabase { harness in
            for schema in Fixture.all { try await harness.define(schema) }
            let user = try await harness.makeUser()
            let records = harness.records(user)
            // Deal's name field is `title`, but searching also has to work for
            // objects whose name is a formula, where every text field is covered.
            _ = try await records.create(schema: Fixture.deal,
                                         input: ["title": .string("Spring Appeal"), "stage": .string("won")],
                                         ownerID: nil)
            let page = try await records.list(schema: Fixture.deal, query: RecordListQuery(search: "ring App"))
            XCTAssertEqual(page.records.count, 1)
        }
    }

    func testRebuildRestoresTheIndex() async throws {
        try await forEachDatabase { harness in
            let records = try await seed(harness)
            guard let sql = harness.db as? SQLDatabase else { return XCTFail("no SQL database") }

            // Simulate an index that fell behind — a restore, or an interrupted write.
            if DatabaseFlavor(sql) == .sqlite {
                try await sql.raw("DELETE FROM \(raw: SearchIndexService.table)").run()
                assertFound(try await found(records, "Chen"), [], "with the index emptied, nothing matches")
            }

            try await SearchIndexService(db: harness.db).rebuild(schema: Fixture.org)
            assertFound(try await found(records, "Chen"), ["The Chen Family"])
        }
    }
}
