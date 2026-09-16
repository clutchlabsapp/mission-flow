import Fluent
import XCTest
@testable import App

/// Reading a file people actually export from a spreadsheet, and turning its
/// rows into records without trusting any of them.
final class ImportTests: DualDriverTestCase {
    private func seed(_ harness: DatabaseHarness) async throws -> (RecordService, AuthContext) {
        for schema in Fixture.all { try await harness.define(schema) }
        let user = try await harness.makeUser()
        return (harness.records(user), user)
    }

    private func importer(_ harness: DatabaseHarness, _ user: AuthContext,
                          _ schema: ObjectSchema = Fixture.org) -> ImportService {
        ImportService(db: harness.db, user: user, schema: schema)
    }

    private func mapping(_ columns: [Int: String], header: Bool = true, match: String? = nil) -> ImportService.Mapping {
        ImportService.Mapping(columns: columns, hasHeader: header, matchField: match)
    }

    // MARK: - The file

    func testQuotedFieldsSurviveCommasQuotesAndNewlines() {
        let text = """
        name,note
        "Smith, Ada","She said ""yes"" twice"
        "Two
        lines",plain
        """
        let rows = DelimitedFile.rows(from: text)
        XCTAssertEqual(rows.count, 3)
        XCTAssertEqual(rows[1], ["Smith, Ada", "She said \"yes\" twice"])
        XCTAssertEqual(rows[2], ["Two\nlines", "plain"])
    }

    func testWindowsLineEndingsAndABOMAreHandled() throws {
        let data = Data([0xEF, 0xBB, 0xBF]) + Data("name,city\r\nAda,Lagos\r\n".utf8)
        let text = try XCTUnwrap(DelimitedFile.text(from: data))
        XCTAssertEqual(DelimitedFile.rows(from: text), [["name", "city"], ["Ada", "Lagos"]])
    }

    func testSemicolonFilesAreRecognised() {
        let text = "name;city\nAda;Lagos"
        XCTAssertEqual(DelimitedFile.guessSeparator(in: text), ";")
        XCTAssertEqual(DelimitedFile.rows(from: text, separator: ";"), [["name", "city"], ["Ada", "Lagos"]])
    }

    // MARK: - The mapping

    func testHeadingsAreMatchedToFieldsLoosely() {
        let preview = ImportService.preview(
            rows: [["Name", "city", "Post Code"], ["Northside", "Lagos", "x"]],
            hasHeader: true, schema: Fixture.org
        )
        XCTAssertEqual(preview.columns, ["Name", "city", "Post Code"])
        XCTAssertEqual(preview.suggested[0], "name", "label match, ignoring case")
        XCTAssertEqual(preview.suggested[1], "city")
        XCTAssertNil(preview.suggested[2], "and nothing is invented for a column that matches nothing")
        XCTAssertEqual(preview.totalRows, 1)
    }

    func testAFileWithoutAHeaderGetsSpreadsheetColumnNames() {
        let preview = ImportService.preview(rows: [["Northside", "Lagos"]], hasHeader: false, schema: Fixture.org)
        XCTAssertEqual(preview.columns, ["A", "B"])
        XCTAssertEqual(preview.totalRows, 1, "the first row is data, not headings")
        XCTAssertTrue(preview.suggested.isEmpty)
    }

    // MARK: - Running it

    func testRowsBecomeRecords() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let rows = [["name", "city"], ["Northside", "Lagos"], ["Riverside", "Accra"]]

            let result = try await importer(harness, user)
                .run(rows: rows, mapping: mapping([0: "name", 1: "city"]), dryRun: false)
            XCTAssertEqual(result.created, 2, "[\(harness.driver)]")
            XCTAssertEqual(result.failed, 0)

            let page = try await records.list(schema: Fixture.org, query: RecordListQuery())
            XCTAssertEqual(page.records.compactMap { $0.data["city"]?.displayString }.sorted(), ["Accra", "Lagos"])
        }
    }

    func testAMatchFieldUpdatesInsteadOfDuplicating() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            _ = try await records.create(schema: Fixture.org,
                                         input: ["name": .string("Northside"), "code": .string("NS"),
                                                 "city": .string("Lagos")],
                                         ownerID: nil)
            // Name is required, so a file that updates has to carry it too.
            let rows = [["code", "name", "city"], ["NS", "Northside", "Abuja"], ["RS", "Riverside", "Accra"]]

            let result = try await importer(harness, user)
                .run(rows: rows, mapping: mapping([0: "code", 1: "name", 2: "city"], match: "code"), dryRun: false)
            XCTAssertEqual(result.updated, 1, "[\(harness.driver)] the one that matched")
            XCTAssertEqual(result.created, 1, "and the one that did not")

            let page = try await records.list(schema: Fixture.org, query: RecordListQuery())
            XCTAssertEqual(page.total, 2, "no duplicate of Northside")
            let northside = page.records.first { $0.data["code"]?.displayString == "NS" }
            XCTAssertEqual(northside?.data["city"]?.displayString, "Abuja", "and it took the new value")
        }
    }

    func testABadRowIsReportedAndTheRestGoIn() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            // `amount` has a minimum of 0, and the second row breaks it.
            let rows = [["title", "amount"], ["Good", "10"], ["Bad", "-5"], ["Also good", "20"]]

            let result = try await importer(harness, user, Fixture.deal)
                .run(rows: rows, mapping: mapping([0: "title", 1: "amount"]), dryRun: false)
            XCTAssertEqual(result.created, 2, "[\(harness.driver)]")
            XCTAssertEqual(result.failed, 1)
            XCTAssertEqual(result.problems.first?.line, 3, "the line number a spreadsheet would show")
            XCTAssertTrue(result.problems.first?.message?.contains("Amount") ?? false,
                          "and the reason names the field: \(result.problems.first?.message ?? "")")

            let page = try await records.list(schema: Fixture.deal, query: RecordListQuery())
            XCTAssertEqual(page.total, 2)
        }
    }

    func testACheckLeavesNothingBehind() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let rows = [["name", "city"], ["Northside", "Lagos"], ["", ""], ["Riverside", "Accra"]]

            let result = try await importer(harness, user)
                .run(rows: rows, mapping: mapping([0: "name", 1: "city"]), dryRun: true)
            XCTAssertEqual(result.created, 2, "[\(harness.driver)] it says what would happen")
            XCTAssertEqual(result.skipped, 1, "and counts the blank line")
            XCTAssertTrue(result.dryRun)

            let page = try await records.list(schema: Fixture.org, query: RecordListQuery())
            XCTAssertEqual(page.total, 0, "but the database is untouched")
        }
    }

    func testAReferenceColumnCanHoldANameInsteadOfAnId() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let org = try await records.create(schema: Fixture.org,
                                               input: ["name": .string("Northside"), "code": .string("NS")],
                                               ownerID: nil).id
            let rows = [["title", "org"], ["Spring appeal", "Northside"], ["Autumn appeal", "Nowhere"]]

            let result = try await importer(harness, user, Fixture.deal)
                .run(rows: rows, mapping: mapping([0: "title", 1: "org"]), dryRun: false)
            XCTAssertEqual(result.created, 1, "[\(harness.driver)]")
            XCTAssertEqual(result.failed, 1, "a name nothing answers to is an error, not an empty field")
            XCTAssertTrue(result.problems.first?.message?.contains("Nowhere") ?? false)

            let page = try await records.list(schema: Fixture.deal, query: RecordListQuery())
            XCTAssertEqual(page.records.first?.data["org"]?.displayString, org.uuidString)
        }
    }

    func testAmbiguityIsRefusedRatherThanGuessed() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            for code in ["A1", "A2"] {
                _ = try await records.create(schema: Fixture.org,
                                             input: ["name": .string("Twin"), "code": .string(code)],
                                             ownerID: nil)
            }
            // Two orgs share a name, so a deal that names one cannot be placed…
            var result = try await importer(harness, user, Fixture.deal)
                .run(rows: [["title", "org"], ["Spring", "Twin"]], mapping: mapping([0: "title", 1: "org"]), dryRun: false)
            XCTAssertEqual(result.failed, 1, "[\(harness.driver)]")
            XCTAssertTrue(result.problems.first?.message?.contains("more than one") ?? false)

            // …and neither can a row that matches two records on its match field.
            result = try await importer(harness, user)
                .run(rows: [["name", "city"], ["Twin", "Lagos"]],
                     mapping: mapping([0: "name", 1: "city"], match: "name"), dryRun: false)
            XCTAssertEqual(result.failed, 1)
            XCTAssertTrue(result.problems.first?.message?.contains("more than one") ?? false)
        }
    }

    func testAMappingThatMakesNoSenseIsRefused() async throws {
        try await forEachDatabase { harness in
            let (_, user) = try await seed(harness)
            let service = importer(harness, user)
            let rows = [["name"], ["Northside"]]

            // A formula field is computed, never written.
            await XCTAssertThrowsErrorAsync(
                try await service.run(rows: rows, mapping: mapping([0: "shoutTitle"]), dryRun: true)
            )
            // A match field has to be one of the columns being imported.
            await XCTAssertThrowsErrorAsync(
                try await service.run(rows: rows, mapping: mapping([0: "name"], match: "code"), dryRun: true)
            )
            // And a mapping with nothing in it imports nothing.
            await XCTAssertThrowsErrorAsync(
                try await service.run(rows: rows, mapping: mapping([:]), dryRun: true)
            )
        }
    }
}
