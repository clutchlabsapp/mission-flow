import Fluent
import XCTest
@testable import App

/// Files attached to records: stored once per content, readable only through a
/// record you can read, and gone when the last thing pointing at them is.
final class AttachmentTests: DualDriverTestCase {
    private func seed(_ harness: DatabaseHarness) async throws -> (RecordService, AuthContext) {
        for schema in Fixture.all { try await harness.define(schema) }
        let user = try await harness.makeUser()
        return (harness.records(user), user)
    }

    private func makeOrg(_ records: RecordService, _ name: String) async throws -> UUID {
        try await records.create(schema: Fixture.org,
                                 input: ["name": .string(name), "code": .string(name.uppercased())],
                                 ownerID: nil).id
    }

    private func png(_ note: String) -> Data {
        Data([0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A]) + Data(note.utf8)
    }

    func testTheSameBytesAreStoredOnce() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let first = try await makeOrg(records, "First")
            let second = try await makeOrg(records, "Second")
            let files = AttachmentService(db: harness.db, user: user)

            let a = try await files.store(png("report"), filename: "report.png", declaredType: nil)
            let b = try await files.store(png("report"), filename: "report-copy.png", declaredType: nil)
            XCTAssertEqual(a.id, b.id, "[\(harness.driver)] identical content is one row")

            try await files.attach(file: a, to: Fixture.org, record: first)
            try await files.attach(file: b, to: Fixture.org, record: second)
            let stored = try await StoredFile.query(on: harness.db).count()
            XCTAssertEqual(stored, 1, "one file")
            let links = try await Attachment.query(on: harness.db).count()
            XCTAssertEqual(links, 2, "two records")

            let listed = try await files.list(schema: Fixture.org, record: first)
            XCTAssertEqual(listed.first?.filename, "report.png", "the name it was first uploaded under")
            XCTAssertEqual(listed.first?.attachedElsewhere, 1, "and it says where else it lives")
        }
    }

    func testAttachingTheSameFileTwiceChangesNothing() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let org = try await makeOrg(records, "Twice")
            let files = AttachmentService(db: harness.db, user: user)
            let file = try await files.store(png("once"), filename: "a.png", declaredType: nil)

            try await files.attach(file: file, to: Fixture.org, record: org)
            try await files.attach(file: file, to: Fixture.org, record: org)
            let links = try await Attachment.query(on: harness.db).count()
            XCTAssertEqual(links, 1)
        }
    }

    func testTheBytesGoWithTheLastLink() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let first = try await makeOrg(records, "Keep")
            let second = try await makeOrg(records, "Drop")
            let files = AttachmentService(db: harness.db, user: user)
            let file = try await files.store(png("shared"), filename: "shared.png", declaredType: nil)
            try await files.attach(file: file, to: Fixture.org, record: first)
            try await files.attach(file: file, to: Fixture.org, record: second)

            let found = try await Attachment.query(on: harness.db).filter(\.$recordID == second).first()
            let link = try XCTUnwrap(found)
            try await files.detach(link, schema: Fixture.org)
            var remaining = try await StoredFile.query(on: harness.db).count()
            XCTAssertEqual(remaining, 1, "still attached to the other record")

            let lastFound = try await Attachment.query(on: harness.db).filter(\.$recordID == first).first()
            let last = try XCTUnwrap(lastFound)
            try await files.detach(last, schema: Fixture.org)
            remaining = try await StoredFile.query(on: harness.db).count()
            XCTAssertEqual(remaining, 0, "nothing points at it, so nothing keeps it")
        }
    }

    /// Deleting is recoverable, so it takes nothing with it. Purging the record
    /// from the recycle bin is the point at which its files stop existing —
    /// and even then, only the ones no other record shares.
    func testPurgingARecordTakesItsFilesButNotSharedOnes() async throws {
        try await forEachDatabase { harness in
            let (records, user) = try await seed(harness)
            let doomed = try await makeOrg(records, "Doomed")
            let survivor = try await makeOrg(records, "Survivor")
            let files = AttachmentService(db: harness.db, user: user)

            let alone = try await files.store(png("alone"), filename: "alone.png", declaredType: nil)
            let shared = try await files.store(png("shared"), filename: "shared.png", declaredType: nil)
            try await files.attach(file: alone, to: Fixture.org, record: doomed)
            try await files.attach(file: shared, to: Fixture.org, record: doomed)
            try await files.attach(file: shared, to: Fixture.org, record: survivor)

            try await records.delete(schema: Fixture.org, id: doomed)

            var names = try await StoredFile.query(on: harness.db).all().map(\.filename).sorted()
            XCTAssertEqual(names, ["alone.png", "shared.png"],
                           "[\(harness.driver)] a deleted record can come back, so its files wait for it")

            try await RecycleBin(db: harness.db, user: user).purge(batch: doomed)

            names = try await StoredFile.query(on: harness.db).all().map(\.filename)
            XCTAssertEqual(names, ["shared.png"], "the shared file stays, the lone one goes")
            let links = try await Attachment.query(on: harness.db).count()
            XCTAssertEqual(links, 1)
        }
    }

    func testAFileIsOnlyReadableThroughARecordYouCanRead() async throws {
        try await forEachDatabase { harness in
            let (records, owner) = try await seed(harness)
            let org = try await makeOrg(records, "Private")
            let file = try await AttachmentService(db: harness.db, user: owner)
                .store(png("secret"), filename: "secret.png", declaredType: nil)
            try await AttachmentService(db: harness.db, user: owner)
                .attach(file: file, to: Fixture.org, record: org)

            var permissions = PermissionSet()
            permissions.objects["deal"] = ObjectPermission(read: true)
            let stranger = try await harness.makeUser(email: "stranger@example.org", isAdmin: false,
                                                     permissions: permissions)
            let theirView = AttachmentService(db: harness.db, user: stranger)
            let readable = try await theirView.readable(file)
            XCTAssertFalse(readable, "no access to the object it hangs off")

            await XCTAssertThrowsErrorAsync(try await theirView.list(schema: Fixture.org, record: org))
        }
    }

    func testWhatIsRefused() async throws {
        try await forEachDatabase { harness in
            let (_, user) = try await seed(harness)
            let files = AttachmentService(db: harness.db, user: user)

            await XCTAssertThrowsErrorAsync(
                try await files.store(Data(), filename: "empty.png", declaredType: nil),
                "an empty file")
            let huge = Data(repeating: 0x41, count: AttachmentService.maximumBytes + 1)
            await XCTAssertThrowsErrorAsync(
                try await files.store(huge, filename: "huge.bin", declaredType: nil),
                "over the size cap")
        }
    }

    func testTheContentDecidesTheTypeAndTheNameIsMadeSafe() {
        XCTAssertEqual(AttachmentService.contentType(of: Data([0x25, 0x50, 0x44, 0x46, 0x2D]),
                                                     filename: "anything.txt", declared: "text/plain"),
                       "application/pdf", "a PDF is a PDF whatever it is called")
        XCTAssertEqual(AttachmentService.contentType(of: Data("<svg xmlns='x'>".utf8),
                                                     filename: "logo.png", declared: "image/png"),
                       "image/svg+xml")
        XCTAssertEqual(AttachmentService.contentType(of: Data([0x50, 0x4B, 0x03, 0x04]),
                                                     filename: "budget.xlsx", declared: nil),
                       "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")

        XCTAssertEqual(AttachmentService.safeName("../../etc/passwd"), "passwd", "no path escapes the name")
        XCTAssertEqual(AttachmentService.safeName("in\"quotes\".pdf"), "inquotes.pdf", "nothing that breaks a header")
        XCTAssertEqual(AttachmentService.safeName("   "), "file")
    }
}
