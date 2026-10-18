import XCTest
@testable import App

/// A column header clicked on a list screen reorders that run of the view,
/// but only by something the database can order.
final class ColumnSortTests: XCTestCase {
    static let schema = ObjectSchema(
        apiName: "client", label: "Client", labelPlural: "Clients", nameField: "name",
        sharingModel: .publicReadWrite,
        fields: [
            FieldDef(apiName: "name", label: "Name", type: .text),
            FieldDef(apiName: "taxId", label: "Tax ID", type: .text, encrypted: true),
            FieldDef(apiName: "label", label: "Label", type: .formula),
        ]
    )

    let viewOrder = RecordListQuery().withSorts([ViewSort(field: "name", direction: .desc)])

    func testAClickedColumnReplacesTheViewsOrder() {
        let query = viewOrder.withClickedSort(field: "createdAt", direction: .desc, schema: Self.schema)
        XCTAssertEqual(query.sortField, "createdAt")
        XCTAssertEqual(query.sortDirection, .desc)
        let byName = viewOrder.withClickedSort(field: "name", direction: nil, schema: Self.schema)
        XCTAssertEqual(byName.sortDirection, .asc, "ascending unless told otherwise")
    }

    func testColumnsTheDatabaseCannotOrderLeaveTheViewsOrder() {
        for field in ["taxId", "label", "primaryGroup.name", "nonsense", nil] {
            let query = viewOrder.withClickedSort(field: field, direction: .asc, schema: Self.schema)
            XCTAssertEqual(query.sortField, "name", "\(field ?? "nil")")
            XCTAssertEqual(query.sortDirection, .desc)
        }
    }
}
