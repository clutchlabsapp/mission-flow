import Fluent
import SQLKit
import Vapor

/// The next auto-number for an object's field.
///
/// A counter row replaces reading the highest number back out of the records
/// themselves: that needed a regular expression Postgres has and SQLite does
/// not, and it scanned the object on every create. The counter only ever goes
/// up, so a deleted record's number is never handed out twice.
enum RecordCounter {
    static func next(object: String, field: String, schema: ObjectSchema, db: Database) async throws -> Int {
        guard let sql = db as? SQLDatabase else {
            throw Abort(.internalServerError, reason: "SQL database required")
        }

        if try await seedIfMissing(object: object, field: field, schema: schema, on: sql) == false {
            // Nothing to seed from, so start the counter at zero.
            try await sql.raw("""
                INSERT INTO record_counters (object_api_name, field_api_name, issued) VALUES
                (\(bind: object), \(bind: field), 0)
                """).run()
        }

        // One statement, so two simultaneous creates cannot take the same number.
        let row = try await sql.raw("""
            UPDATE record_counters SET issued = issued + 1
            WHERE object_api_name = \(bind: object) AND field_api_name = \(bind: field)
            RETURNING issued
            """).first()

        guard let issued = try row?.decode(column: "issued", as: Int.self) else {
            throw Abort(.internalServerError, reason: "Could not allocate a number for \(object).\(field)")
        }
        return issued
    }

    /// Creates the counter on first use, continuing from the highest number
    /// already present so an existing database keeps counting up. Reads one
    /// column of the object once, and never again.
    private static func seedIfMissing(
        object: String, field: String, schema: ObjectSchema, on sql: SQLDatabase
    ) async throws -> Bool {
        let existing = try await sql.raw("""
            SELECT issued FROM record_counters
            WHERE object_api_name = \(bind: object) AND field_api_name = \(bind: field)
            """).first()
        if existing != nil { return true }

        let dialect = RecordDialect(sql)
        let rows = try await sql.raw("""
            SELECT \(try dialect.text(field)) AS value FROM records
            WHERE object_api_name = \(bind: object)
            """).all()

        let highest = rows.compactMap { row -> Int? in
            guard let text = try? row.decode(column: "value", as: String?.self) ?? nil else { return nil }
            let digits = String(text.reversed().prefix { $0.isNumber }.reversed())
            return Int(digits)
        }.max() ?? 0

        try await sql.raw("""
            INSERT INTO record_counters (object_api_name, field_api_name, issued) VALUES
            (\(bind: object), \(bind: field), \(bind: highest))
            """).run()
        return true
    }
}

/// Table backing `RecordCounter`.
struct CreateRecordCounters: AsyncMigration {
    func prepare(on database: Database) async throws {
        try await database.schema("record_counters")
            .field("object_api_name", .string, .required)
            .field("field_api_name", .string, .required)
            .field("issued", .int, .required)
            .unique(on: "object_api_name", "field_api_name")
            .create()
    }

    func revert(on database: Database) async throws {
        try await database.schema("record_counters").delete()
    }
}
