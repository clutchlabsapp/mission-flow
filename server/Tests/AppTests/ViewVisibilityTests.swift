import Fluent
import XCTest
@testable import App

/// Who can see and change a saved view. Views are metadata rather than
/// records, so this is decided on the view itself rather than by the record
/// sharing rules.
final class ViewVisibilityTests: DualDriverTestCase {
    private func context(userID: UUID = UUID(), isAdmin: Bool = false, profileID: UUID? = nil) -> AuthContext {
        AuthContext(userID: userID, name: "Tester", email: "t@example.org",
                    isAdmin: isAdmin, profileID: profileID, permissions: PermissionSet())
    }

    private func view(_ visibility: ViewVisibility, owner: UUID, profiles: [UUID] = []) -> SavedView {
        SavedView(name: "Mine", definition: ViewDef(objectApiName: "org", columns: ["name"]),
                  visibility: visibility, visibleToProfiles: profiles, createdBy: owner)
    }

    func testPrivateViewsStayWithTheirOwner() {
        let owner = UUID()
        let subject = view(.private, owner: owner)

        XCTAssertTrue(subject.isVisible(to: context(userID: owner)))
        XCTAssertFalse(subject.isVisible(to: context()), "someone else cannot see it")
        XCTAssertTrue(subject.isVisible(to: context(isAdmin: true)), "an administrator sees everything")
    }

    func testSharedViewsAreVisibleToAnyoneWhoCanReadTheObject() {
        let subject = view(.shared, owner: UUID())
        XCTAssertTrue(subject.isVisible(to: context()))
    }

    func testProfileViewsReachTheNamedProfilesOnly() {
        let fundraisers = UUID()
        let volunteers = UUID()
        let subject = view(.profiles, owner: UUID(), profiles: [fundraisers])

        XCTAssertTrue(subject.isVisible(to: context(profileID: fundraisers)))
        XCTAssertFalse(subject.isVisible(to: context(profileID: volunteers)))
        XCTAssertFalse(subject.isVisible(to: context(profileID: nil)), "no profile, no view")
    }

    func testOnlyTheOwnerOrAnAdministratorCanChangeAView() {
        let owner = UUID()
        let subject = view(.shared, owner: owner)

        XCTAssertTrue(subject.isEditable(by: context(userID: owner)))
        XCTAssertTrue(subject.isEditable(by: context(isAdmin: true)))
        XCTAssertFalse(subject.isEditable(by: context()), "sharing a view does not hand it over")
    }

    func testEveryObjectGetsADefaultViewToOpenOn() async throws {
        try await forEachDatabase { harness in
            try await harness.define(Fixture.org)
            try await PageLayout(objectApiName: "org", name: "Org Layout", isDefault: true,
                                 definition: LayoutDef(sections: [], listViewColumns: ["name", "city"]))
                .save(on: harness.db)

            try await DefaultViewService.ensureAll(on: harness.db)
            let created = try await SavedView.query(on: harness.db).all()
            XCTAssertEqual(created.count, 1)
            let first = try XCTUnwrap(created.first)
            XCTAssertEqual(first.name, "All Orgs")
            XCTAssertTrue(first.isDefault)
            XCTAssertEqual(first.visibility, .shared, "a default nobody else can see would be useless")
            XCTAssertEqual(first.definition.columns, ["name", "city"], "seeded from the layout's columns")

            // Running it again must not pile up duplicates.
            try await DefaultViewService.ensureAll(on: harness.db)
            let after = try await SavedView.query(on: harness.db).count()
            XCTAssertEqual(after, 1)
        }
    }
}
