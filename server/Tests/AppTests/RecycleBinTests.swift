import Fluent
import XCTest
@testable import App

/// Deleting is recoverable until someone says otherwise: the bin lists what was
/// deleted, restore undoes the whole delete, and purge is the one that isn't
/// coming back.
final class RecycleBinTests: DualDriverTestCase {
    private func seed(_ harness: DatabaseHarness) async throws -> (RecordService, AuthContext) {
        for schema in Fixture.all { try await harness.define(schema) }
        let user = try await harness.makeUser()
        return (harness.records(user), user)
    }

    /// A deal with two notes hanging off it, which cascade when it goes.
    private func dealWithNotes(_ records: RecordService) async throws -> (UUID, [UUID]) {
        let deal = try await records.create(schema: Fixture.deal,
                                            input: ["title": .string("Spring appeal")], ownerID: nil).id
        var notes: [UUID] = []
        for body in ["Called the chair", "Sent the pack"] {
            notes.append(try await records.create(
                schema: Fixture.note,
                input: ["body": .string(body), "deal": .string(deal.uuidString)],
                ownerID: nil
            ).id)
        }
        return (deal, notes)
    }

    func testTheBinListsOneEntryPerDeleteNotPerRow() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let (deal, _) = try await dealWithNotes(records)
            try await records.delete(schema: Fixture.deal, id: deal)

            let page = try await RecycleBin(db: harness.db, user: user)
                .list(objectApiName: nil, page: 1, pageSize: 50)
            XCTAssertEqual(page.total, 1, "[\(harness.driver)] the deal, not its notes")
            let entry = try XCTUnwrap(page.entries.first)
            XCTAssertEqual(entry.id, deal)
            XCTAssertEqual(entry.name, "Spring appeal", "named as it was when deleted")
            XCTAssertEqual(entry.alsoDeleted, 2, "and it says what went with it")
            XCTAssertEqual(entry.deletedByName, "Tester")
        }
    }

    func testRestoringBringsBackWhatTheDeleteTook() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let (deal, notes) = try await dealWithNotes(records)
            try await records.delete(schema: Fixture.deal, id: deal)

            let restored = try await RecycleBin(db: harness.db, user: user).restore(batch: deal)
            XCTAssertEqual(restored, 3, "[\(harness.driver)] the deal and both notes")

            let back = try await records.get(schema: Fixture.deal, id: deal)
            XCTAssertEqual(back.data["title"]?.displayString, "Spring appeal")
            for note in notes {
                let row = try await records.get(schema: Fixture.note, id: note)
                XCTAssertEqual(row.data["deal"]?.displayString, deal.uuidString,
                               "the note still points at its deal")
            }
            let page = try await RecycleBin(db: harness.db, user: user)
                .list(objectApiName: nil, page: 1, pageSize: 50)
            XCTAssertEqual(page.total, 0, "and the bin is empty again")
        }
    }

    func testRestoredRecordsAreFoundBySearchAgain() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let (deal, _) = try await dealWithNotes(records)
            try await records.delete(schema: Fixture.deal, id: deal)
            var page = try await records.list(schema: Fixture.deal, query: RecordListQuery(search: "Spring"))
            XCTAssertEqual(page.records.count, 0, "[\(harness.driver)] a deleted record is not findable")

            try await RecycleBin(db: harness.db, user: user).restore(batch: deal)
            page = try await records.list(schema: Fixture.deal, query: RecordListQuery(search: "Spring"))
            XCTAssertEqual(page.records.map(\.id), [deal], "and a restored one is put back into the index")
        }
    }

    func testPurgingRemovesTheRowsForGood() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let (deal, notes) = try await dealWithNotes(records)
            try await records.delete(schema: Fixture.deal, id: deal)

            let purged = try await RecycleBin(db: harness.db, user: user).purge(batch: deal)
            XCTAssertEqual(purged, 3, "[\(harness.driver)]")

            let remaining = try await RecordRow.query(on: harness.db)
                .withDeleted()
                .filter(\.$id ~~ ([deal] + notes))
                .count()
            XCTAssertEqual(remaining, 0, "nothing left, deleted or otherwise")
        }
    }

    func testAttachmentsSurviveADeleteAndComeBackWithIt() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let (deal, _) = try await dealWithNotes(records)
            let files = AttachmentService(db: harness.db, user: user)
            let file = try await files.store(Data("%PDF-1.4 agreement".utf8),
                                             filename: "agreement.pdf", declaredType: nil)
            try await files.attach(file: file, to: Fixture.deal, record: deal)

            try await records.delete(schema: Fixture.deal, id: deal)
            let waiting = try await StoredFile.query(on: harness.db).count()
            XCTAssertEqual(waiting, 1, "[\(harness.driver)] the bytes wait with the record")

            try await RecycleBin(db: harness.db, user: user).restore(batch: deal)
            let listed = try await files.list(schema: Fixture.deal, record: deal)
            XCTAssertEqual(listed.map(\.filename), ["agreement.pdf"], "and the record has them back")
        }
    }

    func testPurgingTakesTheFilesWithIt() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let (deal, _) = try await dealWithNotes(records)
            let files = AttachmentService(db: harness.db, user: user)
            let file = try await files.store(Data("%PDF-1.4 agreement".utf8),
                                             filename: "agreement.pdf", declaredType: nil)
            try await files.attach(file: file, to: Fixture.deal, record: deal)

            try await records.delete(schema: Fixture.deal, id: deal)
            try await RecycleBin(db: harness.db, user: user).purge(batch: deal)
            let stored = try await StoredFile.query(on: harness.db).count()
            let links = try await Attachment.query(on: harness.db).count()
            XCTAssertEqual(stored, 0, "[\(harness.driver)] nothing points at them now")
            XCTAssertEqual(links, 0)
        }
    }

    /// A person's name is a formula, and a formula has nothing to compute from
    /// once the record is deleted — so the bin reads the stored fields instead.
    func testARecordNamedByAFormulaStillHasAName() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let org = try await records.create(schema: Fixture.org,
                                               input: ["name": .string("Northside"), "code": .string("NS")],
                                               ownerID: nil).id
            try await records.delete(schema: Fixture.org, id: org)
            let page = try await RecycleBin(db: harness.db, user: user)
                .list(objectApiName: "org", page: 1, pageSize: 10)
            XCTAssertEqual(page.entries.first?.name, "Northside", "[\(harness.driver)] a stored name is used as-is")

            let deal = try await records.create(schema: Fixture.deal,
                                                input: ["title": .string("Spring appeal")], ownerID: nil).id
            try await records.delete(schema: Fixture.deal, id: deal)
            let deals = try await RecycleBin(db: harness.db, user: user)
                .list(objectApiName: "deal", page: 1, pageSize: 10)
            XCTAssertFalse(deals.entries.first?.name.isEmpty ?? true, "and a calculated one still reads as something")
        }
    }

    func testRestoringSomethingThatIsNotThereFails() async throws {
        try await forEachDatabase { harness in
            let (_, user) = try await seed(harness)
            let bin = RecycleBin(db: harness.db, user: user)
            await XCTAssertThrowsErrorAsync(try await bin.restore(batch: UUID()))
            await XCTAssertThrowsErrorAsync(try await bin.purge(batch: UUID()))
        }
    }
}
