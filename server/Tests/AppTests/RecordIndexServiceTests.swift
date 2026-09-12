import XCTest
@testable import App

final class RecordIndexServiceTests: XCTestCase {
    private let schema = ObjectSchema(
        apiName: "transaction", label: "Transaction", labelPlural: "Transactions",
        nameField: "name",
        fields: [
            FieldDef(apiName: "name", label: "Number", type: .autoNumber),
            FieldDef(apiName: "amount", label: "Amount", type: .currency),
            FieldDef(apiName: "stage", label: "Stage", type: .picklist,
                     picklistValues: [PicklistValue(value: "a", label: "A")]),
            FieldDef(apiName: "isRecurring", label: "Recurring", type: .checkbox),
            FieldDef(apiName: "transactionDate", label: "Date", type: .date),
            FieldDef(apiName: "person", label: "Person", type: .reference, referenceTo: "person"),
            FieldDef(apiName: "reference", label: "Reference", type: .text, unique: true),
            FieldDef(apiName: "notes", label: "Notes", type: .textarea),
            FieldDef(apiName: "tags", label: "Tags", type: .multipicklist, indexed: true,
                     picklistValues: [PicklistValue(value: "a", label: "A")]),
            FieldDef(apiName: "summary", label: "Summary", type: .formula, formula: "UPPER(stage)"),
        ]
    )

    private func field(_ apiName: String) -> FieldDef {
        schema.field(apiName)!
    }

    private let postgres = RecordDialect(flavor: .postgres)
    private let sqlite = RecordDialect(flavor: .sqlite)

    // MARK: - Which fields get an index

    func testLookupsUniquesAndAutoNumbersAreIndexedImplicitly() {
        XCTAssertTrue(field("person").needsIndex)
        XCTAssertTrue(field("reference").needsIndex)
        XCTAssertTrue(field("name").needsIndex)
    }

    func testOrdinaryFieldsAreNotIndexedUnlessAsked() {
        XCTAssertFalse(field("notes").needsIndex)
        var asked = field("notes")
        asked.indexed = true
        XCTAssertTrue(asked.needsIndex)
    }

    func testFormulaFieldsAreNeverIndexed() {
        var computed = field("summary")
        computed.indexed = true
        XCTAssertFalse(computed.needsIndex, "formula values are not stored, so there is nothing to index")
    }

    func testDesiredCoversExactlyTheIndexableFields() {
        let names = Set(RecordIndexService.desired(for: schema, dialect: postgres).keys)
        XCTAssertEqual(names.count, 4, "lookup, unique, auto-number and the ticked multi-select")
        XCTAssertEqual(Set(RecordIndexService.desired(for: schema, dialect: sqlite).keys).count, 3,
                       "the multi-select is skipped on SQLite")
    }

    // MARK: - Expressions

    func testExpressionsMatchHowQueriesCastEachType() {
        XCTAssertEqual(RecordIndexService.expression(for: field("amount"), dialect: postgres), "(NULLIF(data ->> 'amount', ''))::numeric")
        XCTAssertTrue(RecordIndexService.expression(for: field("isRecurring"), dialect: postgres).contains("CASE WHEN"))
        XCTAssertEqual(RecordIndexService.expression(for: field("stage"), dialect: postgres), "data ->> 'stage'")
        // Dates compare as text, because ::timestamptz is not immutable
        XCTAssertEqual(RecordIndexService.expression(for: field("transactionDate"), dialect: postgres), "data ->> 'transactionDate'")
        XCTAssertEqual(RecordIndexService.expression(for: field("name"), dialect: postgres), "data ->> 'name'")
    }

    // MARK: - Names

    func testNamesAreStableAndFitPostgresIdentifierLimit() {
        let first = RecordIndexService.indexName(object: "transaction", field: "person", expression: "(data ->> 'person')")
        let second = RecordIndexService.indexName(object: "transaction", field: "person", expression: "(data ->> 'person')")
        XCTAssertEqual(first, second)
        XCTAssertLessThanOrEqual(first.count, 63)
        XCTAssertTrue(first.hasPrefix(RecordIndexService.namePrefix))
    }

    func testLongNamesStayUniqueAndWithinTheLimit() {
        let long = String(repeating: "a", count: 60)
        let one = RecordIndexService.indexName(object: long, field: long + "1", expression: "x")
        let two = RecordIndexService.indexName(object: long, field: long + "2", expression: "x")
        XCTAssertLessThanOrEqual(one.count, 63)
        XCTAssertNotEqual(one, two, "truncated names must not collide")
    }

    func testChangingTheExpressionChangesTheName() {
        let text = RecordIndexService.indexName(object: "o", field: "f", expression: "(data ->> 'f')")
        let numeric = RecordIndexService.indexName(object: "o", field: "f", expression: "((data ->> 'f')::numeric)")
        XCTAssertNotEqual(text, numeric, "a redefined index must be rebuilt under a new name")
    }

    func testMultiSelectsGetAGinIndexOnTheArray() {
        // Containment is the only operator that works on a JSON array, and only
        // GIN can serve it; a btree on ->> would match nothing useful.
        XCTAssertEqual(RecordIndexService.method(for: field("tags"), dialect: postgres), "USING GIN ")
        XCTAssertEqual(RecordIndexService.expression(for: field("tags"), dialect: postgres), "(data -> 'tags') jsonb_path_ops")
        let sql = RecordIndexService.definition(object: "transaction", field: field("tags"), dialect: postgres)!.sql
        XCTAssertTrue(sql.contains("ON records USING GIN ((data -> 'tags') jsonb_path_ops)"))
    }

    func testOtherTypesGetAPlainBtree() {
        XCTAssertEqual(RecordIndexService.method(for: field("stage"), dialect: postgres), "")
    }

    func testEveryIndexIsPartialToLiveRecords() {
        XCTAssertEqual(RecordIndexService.predicate(object: "transaction", field: field("name")),
                       "object_api_name = 'transaction' AND deleted_at IS NULL")
    }

    func testSqliteGetsItsOwnExpressionsAndSkipsMultiSelects() {
        XCTAssertEqual(RecordIndexService.expression(for: field("stage"), dialect: sqlite),
                       "CAST(json_extract(data, '$.stage') AS TEXT)")
        XCTAssertEqual(RecordIndexService.expression(for: field("amount"), dialect: sqlite),
                       "CAST(json_extract(data, '$.amount') AS REAL)")
        XCTAssertNil(RecordIndexService.definition(object: "transaction", field: field("tags"), dialect: sqlite),
                     "SQLite has no inverted index, so a multi-select gets none rather than a useless one")
        let sql = RecordIndexService.definition(object: "transaction", field: field("person"), dialect: sqlite)!.sql
        XCTAssertFalse(sql.contains("CONCURRENTLY"), "SQLite has no concurrent index build")
    }

    func testDefinitionIsPartialToTheObjectAndSkipsDeleted() {
        let sql = RecordIndexService.definition(object: "transaction", field: field("person"), dialect: postgres)!.sql
        XCTAssertTrue(sql.contains("CONCURRENTLY"))
        XCTAssertTrue(sql.contains("ON records ((data ->> 'person'))"),
                      "an expression index needs its own parentheses inside the column list")
        XCTAssertTrue(sql.contains("WHERE object_api_name = 'transaction' AND deleted_at IS NULL"))
    }
}
