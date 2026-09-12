import Fluent
import XCTest
@testable import App

/// A dashboard holds no data: each tile names a view, and a tile that cannot
/// be drawn has to say so without taking the page down.
final class DashboardTests: DualDriverTestCase {
    func testATileIsNotAWayToSeeSomeoneElsesView() {
        let owner = UUID()
        let stranger = AuthContext(userID: UUID(), name: "Someone", email: "s@example.org",
                                   isAdmin: false, profileID: nil, permissions: PermissionSet())
        let dashboard = Dashboard(name: "Board", visibility: .shared, createdBy: owner)

        XCTAssertTrue(dashboard.isVisible(to: stranger), "the dashboard itself is shared")
        XCTAssertFalse(dashboard.isEditable(by: stranger), "but it is not theirs to change")

        // The view behind a tile carries its own visibility, checked again for
        // whoever opens the dashboard.
        let hidden = SavedView(name: "Mine only", definition: ViewDef(objectApiName: "org", columns: ["name"]),
                               visibility: .private, createdBy: owner)
        XCTAssertFalse(hidden.isVisible(to: stranger))
    }

    func testTilesKeepTheirIdentityAcrossASave() async throws {
        try await forEachDatabase { harness in
            let view = SavedView(name: "All Orgs", definition: ViewDef(objectApiName: "org", columns: ["name"]),
                                 visibility: .shared)
            try await view.save(on: harness.db)

            let tile = DashboardTile(viewId: try view.requireID(), title: "Orgs", kind: .metric,
                                     measure: "count", width: 2)
            let dashboard = Dashboard(name: "Overview", tiles: [tile], visibility: .shared)
            try await dashboard.save(on: harness.db)

            let found = try await Dashboard.find(dashboard.id, on: harness.db)
            let reloaded = try XCTUnwrap(found)
            XCTAssertEqual(reloaded.tiles, [tile], "[\(harness.driver)] the tile round-trips unchanged")
            XCTAssertEqual(reloaded.tiles.first?.width, 2)
        }
    }

    func testAWidthIsClampedToTheGrid() throws {
        let json = #"{"viewId":"\#(UUID().uuidString)","kind":"bar","measure":"count","width":9}"#
        let tile = try JSONDecoder().decode(DashboardTile.self, from: Data(json.utf8))
        XCTAssertEqual(tile.width, 4, "nothing can be wider than the grid")
        XCTAssertNotNil(tile.id, "a tile added without an id gets one")
    }
}
