import Fluent
import XCTest
@testable import App

/// Formula evaluation, including reads through lookups and the permission
/// checks that blank them out.
final class FormulaIntegrationTests: DualDriverTestCase {
    func testFormulasComputeOnReadIncludingThroughALookup() async throws {
        try await forEachDatabase { harness in
            for schema in Fixture.all { try await harness.define(schema) }
            let user = try await harness.makeUser()
            let records = harness.records(user)

            let org = try await records.create(schema: Fixture.org,
                                               input: ["name": .string("Acme"), "city": .string("Austin")],
                                               ownerID: nil)
            let deal = try await records.create(schema: Fixture.deal,
                                                input: ["title": .string("Alpha"), "org": .string(org.id.uuidString)],
                                                ownerID: nil)

            XCTAssertEqual(deal.data["shoutTitle"]?.stringValue, "ALPHA", "same-record formula")
            XCTAssertEqual(deal.data["orgCity"]?.stringValue, "Austin", "formula read through a lookup")

            // and again on a list read, which takes a different code path
            let page = try await records.list(schema: Fixture.deal, query: RecordListQuery())
            XCTAssertEqual(page.records.first?.data["orgCity"]?.stringValue, "Austin")

            // an empty lookup leaves the formula blank rather than failing
            let orphan = try await records.create(schema: Fixture.deal,
                                                  input: ["title": .string("Beta")], ownerID: nil)
            XCTAssertTrue((orphan.data["orgCity"] ?? .null).isBlank)
        }
    }

    func testRelatedValuesRespectFieldAndObjectPermissions() async throws {
        try await forEachDatabase { harness in
            for schema in Fixture.all { try await harness.define(schema) }
            let admin = try await harness.makeUser(email: "admin@example.org")
            let adminRecords = harness.records(admin)

            let org = try await adminRecords.create(schema: Fixture.org,
                                                    input: ["name": .string("Acme"), "city": .string("Austin")],
                                                    ownerID: nil)
            _ = try await adminRecords.create(schema: Fixture.deal,
                                              input: ["title": .string("Alpha"), "org": .string(org.id.uuidString)],
                                              ownerID: nil)

            let readAll = ObjectPermission(create: true, read: true, edit: true, delete: true, viewAll: true, modifyAll: true)

            // the field the formula reads is hidden from this profile
            let hiddenField = try await harness.makeUser(
                email: "hidden@example.org", isAdmin: false,
                permissions: PermissionSet(objects: ["deal": readAll, "org": readAll],
                                           fields: ["org.city": .hidden]))
            let hiddenPage = try await harness.records(hiddenField).list(schema: Fixture.deal, query: RecordListQuery())
            XCTAssertTrue((hiddenPage.records.first?.data["orgCity"] ?? .null).isBlank,
                          "a hidden field cannot be surfaced through a formula")

            // no access to the related object at all
            let noOrg = try await harness.makeUser(
                email: "noorg@example.org", isAdmin: false,
                permissions: PermissionSet(objects: ["deal": readAll]))
            let noOrgPage = try await harness.records(noOrg).list(schema: Fixture.deal, query: RecordListQuery())
            XCTAssertTrue((noOrgPage.records.first?.data["orgCity"] ?? .null).isBlank)
            XCTAssertEqual(noOrgPage.records.first?.data["shoutTitle"]?.stringValue, "ALPHA",
                           "the same-record formula still works")
        }
    }
}
