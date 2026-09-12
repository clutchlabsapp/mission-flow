import Fluent
import SQLKit
import XCTest
@testable import App

/// Index syncing against a real database: what it creates, that re-running
/// changes nothing, and that unticking a field removes its index.
final class RecordIndexIntegrationTests: DualDriverTestCase {
    /// Postgres also gets a trigram index per searchable field — `name` on the
    /// org fixture — so every count here depends on the engine under test.
    private func trigramCount(_ harness: DatabaseHarness) async throws -> Int {
        guard let sql = harness.db as? SQLDatabase, DatabaseFlavor(sql) == .postgres else { return 0 }
        return await RecordIndexService.trigramAvailable(on: sql) ? Fixture.org.searchableFields.count : 0
    }

    func testSyncCreatesIndexesAndIsIdempotent() async throws {
        try await forEachDatabase { harness in
            try await harness.define(Fixture.org)
            let service = RecordIndexService(db: harness.db)
            // name (ticked) and code (unique) — city is neither
            let expected = try await 2 + self.trigramCount(harness)

            let first = try await service.sync(schema: Fixture.org)
            XCTAssertTrue(first.failed.isEmpty, "[\(harness.driver)] \(first.failed)")
            XCTAssertEqual(first.created.count, expected)

            let second = try await service.sync(schema: Fixture.org)
            XCTAssertTrue(second.created.isEmpty, "a second run creates nothing")
            XCTAssertTrue(second.dropped.isEmpty, "a second run drops nothing")
            XCTAssertEqual(second.unchanged.count, expected)
        }
    }

    func testUntickingAFieldDropsItsIndex() async throws {
        try await forEachDatabase { harness in
            try await harness.define(Fixture.org)
            let service = RecordIndexService(db: harness.db)
            _ = try await service.sync(schema: Fixture.org)

            var reduced = Fixture.org
            reduced.fields = reduced.fields.map { field in
                var copy = field
                if copy.apiName == "name" { copy.indexed = false }
                return copy
            }

            let expected = try await self.trigramCount(harness)
            let report = try await service.sync(schema: reduced)
            XCTAssertEqual(report.dropped.count, 1)
            XCTAssertEqual(report.unchanged.count, 1 + expected,
                           "the unique field keeps its index, and search keeps its own")
        }
    }

    func testDeactivatingAnObjectRemovesAllOfItsIndexes() async throws {
        try await forEachDatabase { harness in
            try await harness.define(Fixture.org)
            let service = RecordIndexService(db: harness.db)
            _ = try await service.sync(schema: Fixture.org)

            let expected = try await 2 + self.trigramCount(harness)
            let report = try await service.sync(schema: Fixture.org, isActive: false)
            XCTAssertEqual(report.dropped.count, expected)
            XCTAssertTrue(report.created.isEmpty)
        }
    }

    /// The point of the whole exercise: an index the engine will actually use.
    func testTheEngineUsesTheIndexItWasGiven() async throws {
        try await forEachDatabase { harness in
            try await harness.define(Fixture.org)
            _ = try await RecordIndexService(db: harness.db).sync(schema: Fixture.org)

            guard let sql = harness.db as? SQLDatabase else { return XCTFail("no SQL database") }

            let dialect = RecordDialect(sql)
            // Postgres stores the blob as jsonb, so a text bind needs a cast;
            // SQLite keeps JSON as text and takes it as-is.
            let jsonCast: SQLQueryString = dialect.usesBinaryJSON ? "::jsonb" : ""

            // Enough rows, and enough distinct values, that an index is clearly
            // the cheaper plan — then statistics, which both engines need before
            // they will believe it.
            for index in 1...2000 {
                try await sql.raw("""
                    INSERT INTO records (id, object_api_name, data, created_at, updated_at)
                    VALUES (\(bind: UUID()), \(bind: "org"),
                            \(bind: #"{"name":"Org \#(index)","code":"C\#(index)"}"#)\(jsonCast),
                            \(bind: Date()), \(bind: Date()))
                    """).run()
            }
            try await sql.raw("ANALYZE").run()
            let plan = try await explain(
                "SELECT id FROM records WHERE object_api_name = 'org' AND deleted_at IS NULL AND \(try dialect.textSQL("name")) = 'Org 42'",
                on: sql, flavor: dialect.flavor)
            XCTAssertTrue(plan.lowercased().contains("mfidx_"),
                          "[\(harness.driver)] expected an index scan, got:\n\(plan)")
        }
    }

    /// Postgres reports its plan in a column called "QUERY PLAN"; SQLite puts
    /// it in "detail".
    private func explain(_ statement: String, on sql: SQLDatabase, flavor: DatabaseFlavor) async throws -> String {
        let prefix = flavor == .postgres ? "EXPLAIN " : "EXPLAIN QUERY PLAN "
        let column = flavor == .postgres ? "QUERY PLAN" : "detail"
        let rows = try await sql.raw("\(raw: prefix + statement)").all()
        return rows.compactMap { try? $0.decode(column: column, as: String.self) }.joined(separator: "\n")
    }
}
