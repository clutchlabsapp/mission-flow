import Fluent
import SQLKit
import Vapor
import XCTest
@testable import App

/// Encrypted fields: stored sealed everywhere, read back plain, and kept out of
/// everything that would need to compare them in the database.
final class EncryptionTests: DualDriverTestCase {
    static let client = ObjectSchema(
        apiName: "client", label: "Client", labelPlural: "Clients", nameField: "name",
        sharingModel: .publicReadWrite,
        fields: [
            FieldDef(apiName: "name", label: "Name", type: .text, required: true),
            FieldDef(apiName: "taxId", label: "Tax ID", type: .text, encrypted: true),
            FieldDef(apiName: "city", label: "City", type: .text),
        ]
    )

    let keyA = FieldCipher.derive("an-old-key-that-is-at-least-32-characters")
    let keyB = FieldCipher.derive("a-new-key-that-is-also-at-least-32-chars")

    override func setUp() {
        FieldCipher.shared = FieldCipher(current: keyA, previous: nil)
    }

    override func tearDown() {
        FieldCipher.shared = FieldCipher(current: nil, previous: nil)
    }

    private func rawData(_ id: UUID, _ harness: DatabaseHarness) async throws -> [String: JSONValue] {
        let row = try await RecordRow.query(on: harness.db).filter(\.$id == id).first()
        return try XCTUnwrap(row).data
    }

    // MARK: - The cipher

    func testSealsAndOpensAndNeverRepeats() throws {
        let cipher = FieldCipher.shared
        let first = try cipher.seal(.string("123-45-6789"), object: "client", field: "taxId")
        let second = try cipher.seal(.string("123-45-6789"), object: "client", field: "taxId")
        XCTAssertTrue(FieldCipher.isSealed(first))
        XCTAssertNotEqual(first, second, "a fresh nonce every time")
        XCTAssertEqual(cipher.open(first, object: "client", field: "taxId"), .string("123-45-6789"))
        XCTAssertEqual(try cipher.seal(first, object: "client", field: "taxId"), first, "sealing twice is safe")
        XCTAssertEqual(try cipher.seal(.null, object: "client", field: "taxId"), .null, "blank stays blank")
    }

    func testAValueOnlyOpensInItsOwnField() throws {
        let sealed = try FieldCipher.shared.seal(.string("secret"), object: "client", field: "taxId")
        XCTAssertEqual(FieldCipher.shared.open(sealed, object: "client", field: "city"), sealed,
                       "moved to another field it stays sealed")
    }

    func testTextThatLooksSealedIsStillEncrypted() throws {
        let cipher = FieldCipher.shared
        let fake = JSONValue.string("enc:v1:\(keyA.id):bm90IHJlYWw=")
        let sealed = try cipher.seal(fake, object: "client", field: "taxId")
        XCTAssertNotEqual(sealed, fake)
        XCTAssertEqual(cipher.open(sealed, object: "client", field: "taxId"), fake)
    }

    func testTheKeyMustBeLongEnough() {
        setenv("ENCRYPTION_KEY", "too-short", 1)
        defer { unsetenv("ENCRYPTION_KEY") }
        XCTAssertThrowsError(try FieldCipher.fromEnvironment()) { error in
            XCTAssertTrue(String(describing: error).contains("at least 32"))
        }
        setenv("ENCRYPTION_KEY", String(repeating: "k", count: 32), 1)
        XCTAssertTrue((try? FieldCipher.fromEnvironment())?.isConfigured == true)
    }

    // MARK: - Records

    func testRecordsAreStoredSealedAndReadPlain() async throws {
        try await forEachDatabase { harness in
            try await harness.define(Self.client)
            let user = try await harness.makeUser()
            let records = harness.records(user)

            let created = try await records.create(schema: Self.client,
                input: ["name": .string("Acme"), "taxId": .string("12-3456789"), "city": .string("Austin")], ownerID: nil)
            XCTAssertEqual(created.data["taxId"], .string("12-3456789"), "[\(harness.driver)] the API sees it plain")

            let stored = try await rawData(created.id, harness)
            XCTAssertTrue(FieldCipher.isSealed(stored["taxId"] ?? .null), "the database does not")
            XCTAssertEqual(stored["city"], .string("Austin"), "other fields are untouched")

            let updated = try await records.update(schema: Self.client, id: created.id,
                                                   input: ["taxId": .string("98-7654321")], ownerID: nil)
            XCTAssertEqual(updated.data["taxId"], .string("98-7654321"))
            let fetched = try await records.get(schema: Self.client, id: created.id)
            XCTAssertEqual(fetched.data["taxId"], .string("98-7654321"))
            let listed = try await records.list(schema: Self.client, query: RecordListQuery())
            XCTAssertEqual(listed.records.first?.data["taxId"], .string("98-7654321"))

            // History and the event feed keep it sealed too.
            let history = try await FieldHistoryRow.query(on: harness.db).filter(\.$fieldApiName == "taxId").all()
            XCTAssertEqual(history.count, 1)
            XCTAssertTrue(FieldCipher.isSealed(history[0].oldValue ?? .null))
            XCTAssertTrue(FieldCipher.isSealed(history[0].newValue ?? .null))
            let created_ = try await FieldHistoryRow.query(on: harness.db).filter(\.$changeType == "created").first()
            if case .object(let snapshot) = try XCTUnwrap(created_?.newValue) {
                XCTAssertTrue(FieldCipher.isSealed(snapshot["taxId"] ?? .null), "the created snapshot too")
            } else { XCTFail("no snapshot") }
            let events = try await EventRow.query(on: harness.db).all()
            for event in events {
                XCTAssertTrue(FieldCipher.isSealed(event.data["taxId"] ?? .null), "event data")
                if let prior = event.prior?["taxId"] { XCTAssertTrue(FieldCipher.isSealed(prior), "event prior") }
            }
        }
    }

    func testEncryptedFieldsCannotBeSearchedOrFiltered() async throws {
        try await forEachDatabase { harness in
            try await harness.define(Self.client)
            let records = harness.records(try await harness.makeUser())
            _ = try await records.create(schema: Self.client,
                input: ["name": .string("Acme"), "taxId": .string("12-3456789")], ownerID: nil)

            XCTAssertFalse(Self.client.searchableFields.contains { $0.apiName == "taxId" })
            do {
                _ = try await records.list(schema: Self.client, query: RecordListQuery(
                    filters: [ViewFilter(field: "taxId", op: .eq, value: .string("12-3456789"))]))
                XCTFail("[\(harness.driver)] filtering an encrypted field should be refused")
            } catch let error as AbortError {
                XCTAssertEqual(error.status, .badRequest)
            }
            // A sort on it is skipped, not fatal.
            let sorted = try await records.list(schema: Self.client,
                query: RecordListQuery(sortField: "taxId", sortDirection: .asc))
            XCTAssertEqual(sorted.records.count, 1)
        }
    }

    // MARK: - Switching on and off, and changing keys

    func testExistingValuesAreConvertedBothWays() async throws {
        try await forEachDatabase { harness in
            var plain = Self.client
            plain.fields[1].encrypted = false
            try await harness.define(plain)
            let records = harness.records(try await harness.makeUser())
            let id = try await records.create(schema: plain,
                input: ["name": .string("Acme"), "taxId": .string("12-3456789")], ownerID: nil).id
            let plainStored = try await rawData(id, harness)
            XCTAssertEqual(plainStored["taxId"], .string("12-3456789"))
            let beforeRow = try await RecordRow.query(on: harness.db).filter(\.$id == id).first()
            let before = try XCTUnwrap(beforeRow).updatedAt

            let maintenance = EncryptionMaintenance(db: harness.db, cipher: FieldCipher.shared)
            _ = try await maintenance.encrypt(["taxId"], of: Self.client)
            let sealedStored = try await rawData(id, harness)
            XCTAssertTrue(FieldCipher.isSealed(sealedStored["taxId"] ?? .null), "[\(harness.driver)]")
            let snapshot = try await FieldHistoryRow.query(on: harness.db).filter(\.$changeType == "created").first()
            if case .object(let values) = try XCTUnwrap(snapshot?.newValue) {
                XCTAssertTrue(FieldCipher.isSealed(values["taxId"] ?? .null), "history converted too")
            }
            let afterRow = try await RecordRow.query(on: harness.db).filter(\.$id == id).first()
            let after = try XCTUnwrap(afterRow).updatedAt
            XCTAssertEqual(before?.timeIntervalSince1970 ?? 0, after?.timeIntervalSince1970 ?? 0, accuracy: 1,
                           "converting does not count as an edit")

            _ = try await maintenance.decrypt(["taxId"], of: Self.client)
            let decryptedStored = try await rawData(id, harness)
            XCTAssertEqual(decryptedStored["taxId"], .string("12-3456789"))
        }
    }

    func testRekeyMovesEverythingOntoTheNewKey() async throws {
        try await forEachDatabase { harness in
            try await harness.define(Self.client)
            let records = harness.records(try await harness.makeUser())
            let id = try await records.create(schema: Self.client,
                input: ["name": .string("Acme"), "taxId": .string("12-3456789")], ownerID: nil).id
            try await FieldCipher.shared.writeCheck(on: harness.db)

            // The new key, with the old one alongside.
            FieldCipher.shared = FieldCipher(current: keyB, previous: keyA)
            let verdict = try await FieldCipher.shared.verify(on: harness.db)
            XCTAssertEqual(verdict, .matches, "[\(harness.driver)] the old key still opens the check")
            let fetched = try await records.get(schema: Self.client, id: id)
            XCTAssertEqual(fetched.data["taxId"], .string("12-3456789"), "readable mid-rotation")

            _ = try await EncryptionMaintenance(db: harness.db, cipher: FieldCipher.shared).rekey([Self.client])
            let rekeyed = try await rawData(id, harness)
            XCTAssertTrue(FieldCipher.shared.isCurrent(rekeyed["taxId"] ?? .null))

            // The old key can go.
            FieldCipher.shared = FieldCipher(current: keyB, previous: nil)
            let after = try await FieldCipher.shared.verify(on: harness.db)
            XCTAssertEqual(after, .matches)
            let reread = try await records.get(schema: Self.client, id: id)
            XCTAssertEqual(reread.data["taxId"], .string("12-3456789"))
        }
    }

    func testTheWrongKeyIsCaught() async throws {
        try await forEachDatabase { harness in
            try await FieldCipher.shared.writeCheck(on: harness.db)
            let right = try await FieldCipher(current: keyA, previous: nil).verify(on: harness.db)
            let wrong = try await FieldCipher(current: keyB, previous: nil).verify(on: harness.db)
            XCTAssertEqual(right, .matches, "[\(harness.driver)]")
            XCTAssertEqual(wrong, .mismatch)
        }
    }

    // MARK: - Schema rules

    func testOnlyTextLikeFieldsWithoutUniquenessCanBeEncrypted() {
        func schema(_ field: FieldDef) -> ObjectSchema {
            ObjectSchema(apiName: "thing", label: "Thing", labelPlural: "Things", nameField: "name",
                         sharingModel: .publicReadWrite,
                         fields: [FieldDef(apiName: "name", label: "Name", type: .text), field])
        }
        XCTAssertNoThrow(try SchemaValidator.validate(
            schema(FieldDef(apiName: "notes", label: "Notes", type: .textarea, encrypted: true)), previous: nil, others: []))
        XCTAssertThrowsError(try SchemaValidator.validate(
            schema(FieldDef(apiName: "amount", label: "Amount", type: .number, encrypted: true)), previous: nil, others: []))
        XCTAssertThrowsError(try SchemaValidator.validate(
            schema(FieldDef(apiName: "code", label: "Code", type: .text, unique: true, encrypted: true)), previous: nil, others: []))
        var named = schema(FieldDef(apiName: "code", label: "Code", type: .text))
        named.fields[0].encrypted = true
        XCTAssertThrowsError(try SchemaValidator.validate(named, previous: nil, others: []), "the name field")
    }
}
