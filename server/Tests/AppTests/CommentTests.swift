import Fluent
import Vapor
import XCTest
@testable import App

/// A record's feed holds what was posted on it and what mentions it, and a
/// mention never shows a reader something they could not otherwise see.
final class CommentTests: DualDriverTestCase {
    private func seed(_ harness: DatabaseHarness) async throws -> (RecordService, AuthContext, UUID, UUID) {
        for schema in Fixture.all { try await harness.define(schema) }
        let user = try await harness.makeUser()
        let records = harness.records(user)
        let org = try await records.create(schema: Fixture.org, input: ["name": .string("Acme")], ownerID: nil).id
        let deal = try await records.create(schema: Fixture.deal, input: ["title": .string("Spring appeal")], ownerID: nil).id
        return (records, user, org, deal)
    }

    func testFindsMentionsInTheBody() {
        let id = UUID()
        let body = "Ask @[Acme](org/\(id.uuidString)) and again @[Acme](org/\(id.uuidString)), not @[x](bad"
        XCTAssertEqual(CommentService.mentions(in: body), [.init(objectApiName: "org", recordID: id)])
    }

    func testAMentionReachesTheMentionedRecordsFeed() async throws {
        try await forEachDatabase { harness in
            let (_, user, org, deal) = try await seed(harness)
            let service = CommentService(db: harness.db, user: user)
            _ = try await service.post(schema: Fixture.deal, record: deal,
                                       body: "Talk to @[whoever](org/\(org.uuidString)) first")

            let onDeal = try await service.feed(schema: Fixture.deal, record: deal)
            XCTAssertEqual(onDeal.count, 1)
            XCTAssertEqual(onDeal.first?.body, "Talk to @[Acme](org/\(org.uuidString.lowercased())) first",
                           "[\(harness.driver)] the label is the record's real name")
            XCTAssertEqual(onDeal.first?.mentionsThis, false)
            XCTAssertEqual(onDeal.first?.authorName, "Tester")

            let onOrg = try await service.feed(schema: Fixture.org, record: org)
            XCTAssertEqual(onOrg.count, 1, "[\(harness.driver)] shown where it was mentioned too")
            XCTAssertEqual(onOrg.first?.mentionsThis, true)
            XCTAssertEqual(onOrg.first?.recordLabel, "Spring appeal")
        }
    }

    func testCannotMentionWhatYouCannotSee() async throws {
        try await forEachDatabase { harness in
            let (_, _, org, deal) = try await seed(harness)
            let readDeals = ObjectPermission(create: true, read: true, edit: true)
            let limited = try await harness.makeUser(email: "limited@example.org", isAdmin: false,
                                                     permissions: PermissionSet(objects: ["deal": readDeals]))
            do {
                _ = try await CommentService(db: harness.db, user: limited)
                    .post(schema: Fixture.deal, record: deal, body: "See @[Acme](org/\(org.uuidString))")
                XCTFail("[\(harness.driver)] mentioning an unreadable record should be refused")
            } catch let error as AbortError {
                XCTAssertEqual(error.status, .badRequest)
            }
        }
    }

    func testOnlyTheAuthorOrAnAdminDeletes() async throws {
        try await forEachDatabase { harness in
            let (_, user, _, deal) = try await seed(harness)
            let comment = try await CommentService(db: harness.db, user: user)
                .post(schema: Fixture.deal, record: deal, body: "Mine")
            let readDeals = ObjectPermission(read: true)
            let other = try await harness.makeUser(email: "other@example.org", isAdmin: false,
                                                   permissions: PermissionSet(objects: ["deal": readDeals]))
            let otherService = CommentService(db: harness.db, user: other)
            let seen = try await otherService.feed(schema: Fixture.deal, record: deal)
            XCTAssertEqual(seen.first?.canDelete, false)
            do {
                try await otherService.delete(schema: Fixture.deal, record: deal, comment: try comment.requireID())
                XCTFail("[\(harness.driver)] someone else's comment should not be deletable")
            } catch let error as AbortError {
                XCTAssertEqual(error.status, .forbidden)
            }
            try await CommentService(db: harness.db, user: user)
                .delete(schema: Fixture.deal, record: deal, comment: try comment.requireID())
            let left = try await RecordComment.query(on: harness.db).count()
            XCTAssertEqual(left, 0)
        }
    }

    func testPurgingARecordTakesItsCommentsAndMentions() async throws {
        try await forEachDatabase { harness in
            let (records, user, org, deal) = try await seed(harness)
            let service = CommentService(db: harness.db, user: user)
            _ = try await service.post(schema: Fixture.deal, record: deal, body: "About @[Acme](org/\(org.uuidString))")
            try await records.delete(schema: Fixture.deal, id: deal)
            try await RecycleBin(db: harness.db, user: user).purge(batch: deal)
            let comments = try await RecordComment.query(on: harness.db).count()
            let mentions = try await CommentMention.query(on: harness.db).count()
            XCTAssertEqual(comments, 0, "[\(harness.driver)]")
            XCTAssertEqual(mentions, 0)
        }
    }
}

/// Columns read through a lookup: shown on the row, checked when saved.
final class RelatedColumnTests: DualDriverTestCase {
    func testARelatedColumnCarriesTheRelatedValue() async throws {
        try await forEachDatabase { harness in
            for schema in Fixture.all { try await harness.define(schema) }
            let user = try await harness.makeUser()
            let records = harness.records(user)
            let org = try await records.create(schema: Fixture.org,
                                               input: ["name": .string("Acme"), "city": .string("Austin")], ownerID: nil).id
            _ = try await records.create(schema: Fixture.deal,
                                         input: ["title": .string("Gala"), "org": .string(org.uuidString)], ownerID: nil)

            let definition = ViewDef(objectApiName: "deal", columns: ["title", "org.city"])
            let run = try await records.run(schema: Fixture.deal,
                                            query: RecordListQuery(page: 1, pageSize: 10), definition: definition)
            XCTAssertEqual(run.page.records.first?.data["org.city"]?.displayString, "Austin", "[\(harness.driver)]")

            let schemas = Dictionary(uniqueKeysWithValues: Fixture.all.map { ($0.apiName, $0) })
            let columns = RelatedColumns.fieldDefs(for: definition, schema: Fixture.deal, schemas: schemas, user: user)
            XCTAssertEqual(columns.map(\.apiName), ["title", "org.city"])
            XCTAssertEqual(columns.last?.label, "Org › City")
        }
    }

    func testRefusesPathsThatCannotBeColumns() {
        let schemas = Dictionary(uniqueKeysWithValues: Fixture.all.map { ($0.apiName, $0) })
        XCTAssertNoThrow(try RelatedColumns.validate("deal.title", schema: Fixture.note, schemas: schemas))
        XCTAssertThrowsError(try RelatedColumns.validate("deal.org", schema: Fixture.note, schemas: schemas),
                             "ends on a lookup")
        XCTAssertThrowsError(try RelatedColumns.validate("deal.shoutTitle", schema: Fixture.note, schemas: schemas),
                             "a formula")
        XCTAssertThrowsError(try RelatedColumns.validate("body.title", schema: Fixture.note, schemas: schemas),
                             "not a lookup")
    }
}
