import Fluent
import Logging
import SQLKit
import Vapor

/// Creates and drops the per-field indexes that back filters, sorts and lookups.
///
/// Every CRM record shares one table, so an index has to be both partial (this
/// object only) and expressional (this JSONB key only):
///
/// ```sql
/// CREATE INDEX … ON records ((data ->> 'person'))
/// WHERE object_api_name = 'transaction' AND deleted_at IS NULL
/// ```
///
/// Indexes are named deterministically from the object, the field and the
/// expression, so a saved schema can be compared against what the database has
/// without storing any bookkeeping of its own.
struct RecordIndexService {
    let db: Database
    var logger: Logger = Logger(label: "mission-flow.indexes")

    static let namePrefix = "mfidx_"

    // MARK: - Naming

    /// Postgres identifiers are capped at 63 characters, and object and field
    /// API names can each be 60, so the readable parts are truncated and a hash
    /// keeps the name unique.
    static func indexName(object: String, field: String, expression: String) -> String {
        let digest = hash("\(object).\(field).\(expression)")
        return "\(namePrefix)\(sanitize(object).prefix(20))_\(sanitize(field).prefix(20))_\(digest)"
    }

    private static func sanitize(_ value: String) -> String {
        String(value.lowercased().map { $0.isLetter || $0.isNumber ? $0 : "_" })
    }

    /// FNV-1a, for a short stable suffix. Not security relevant.
    private static func hash(_ value: String) -> String {
        var result: UInt32 = 2_166_136_261
        for byte in value.utf8 {
            result ^= UInt32(byte)
            result = result &* 16_777_619
        }
        return String(format: "%08x", result)
    }

    // MARK: - What each field type needs indexing as

    /// Multi-select values are arrays matched by containment, which only an
    /// inverted index can serve. Postgres has GIN; SQLite has nothing
    /// equivalent, and those fields are skipped there instead.
    static func method(for field: FieldDef, dialect: RecordDialect) -> String {
        field.type == .multipicklist && dialect.supportsArrayIndexes ? "USING GIN " : ""
    }

    /// Must match the expression `RecordQuery` emits, or neither engine's
    /// planner will use the index.
    static func expression(for field: FieldDef, dialect: RecordDialect) -> String {
        let key = field.apiName
        switch field.type {
        case .multipicklist:
            // The operator class belongs inside the index's column list.
            return (try? dialect.arrayIndexSQL(key)) ?? ""
        case .number, .currency, .percent:
            return (try? dialect.numberSQL(key)) ?? ""
        case .checkbox:
            return (try? dialect.booleanSQL(key)) ?? ""
        default:
            // Text, dates, picklists and auto-numbers all compare as text.
            return (try? dialect.textSQL(key)) ?? ""
        }
    }

    static func predicate(object: String, field: FieldDef) -> String {
        "object_api_name = '\(object)' AND deleted_at IS NULL"
    }

    /// `nil` when this engine cannot index this kind of field.
    static func definition(object: String, field: FieldDef, dialect: RecordDialect) -> (name: String, sql: String)? {
        if field.type == .multipicklist, !dialect.supportsArrayIndexes { return nil }
        let expression = expression(for: field, dialect: dialect)
        guard !expression.isEmpty else { return nil }
        let predicate = predicate(object: object, field: field)
        // The name covers the expression and the predicate, so redefining
        // either rebuilds the index rather than leaving a stale one behind.
        let name = indexName(object: object, field: field.apiName, expression: "\(expression) WHERE \(predicate)")
        // The expression needs its own parentheses inside the index's column
        // list, or the engine parses it as a column name.
        return (name, dialect.createIndex(
            name: name, expression: expression, predicate: predicate,
            method: method(for: field, dialect: dialect)
        ))
    }

    static func desired(
        for schema: ObjectSchema, dialect: RecordDialect, trigram: Bool = false
    ) -> [String: String] {
        var wanted: [String: String] = [:]
        for field in schema.fields where field.needsIndex {
            guard let definition = definition(object: schema.apiName, field: field, dialect: dialect) else { continue }
            wanted[definition.name] = definition.sql
        }
        // Substring search. Only Postgres indexes it this way; SQLite keeps a
        // separate FTS5 table, maintained by SearchIndexService.
        if trigram, dialect.flavor == .postgres {
            for field in schema.searchableFields {
                guard let definition = trigramDefinition(object: schema.apiName, field: field, dialect: dialect) else { continue }
                wanted[definition.name] = definition.sql
            }
        }
        return wanted
    }

    static func trigramDefinition(
        object: String, field: FieldDef, dialect: RecordDialect
    ) -> (name: String, sql: String)? {
        guard let expression = try? dialect.trigramIndexSQL(field.apiName) else { return nil }
        let predicate = predicate(object: object, field: field)
        let name = indexName(object: object, field: field.apiName, expression: "\(expression) WHERE \(predicate)")
        return (name, dialect.createIndex(
            name: name, expression: expression, predicate: predicate, method: "USING GIN "
        ))
    }

    // MARK: - Syncing

    struct Report: Content {
        var created: [String] = []
        var dropped: [String] = []
        var failed: [String] = []
        var unchanged: [String] = []

        var changed: Bool { !created.isEmpty || !dropped.isEmpty }
    }

    /// Brings the database in line with one object's schema. Safe to re-run:
    /// it creates what is missing, drops what is no longer wanted, and rebuilds
    /// anything Postgres left behind as invalid after a failed build.
    @discardableResult
    func sync(schema: ObjectSchema, isActive: Bool = true) async throws -> Report {
        guard let sql = db as? SQLDatabase else { return Report() }

        let dialect = RecordDialect(sql)
        let trigram = isActive ? await Self.trigramAvailable(on: sql) : false
        let wanted = isActive ? Self.desired(for: schema, dialect: dialect, trigram: trigram) : [:]
        let existing = try await existingIndexes(object: schema.apiName, on: sql)
        var report = Report()

        for (name, valid) in existing where wanted[name] == nil || !valid {
            do {
                try await sql.raw("\(raw: dialect.dropIndex(name: name))").run()
                report.dropped.append(name)
            } catch {
                logger.warning("could not drop index \(name): \(error)")
                report.failed.append(name)
            }
        }

        for (name, statement) in wanted {
            if existing[name] == true {
                report.unchanged.append(name)
                continue
            }
            do {
                try await sql.raw("\(raw: statement)").run()
                report.created.append(name)
            } catch {
                // A failed index must never fail the schema save; the admin's
                // change is still correct, just slower until this is retried.
                logger.warning("could not create index \(name): \(error)")
                report.failed.append(name)
            }
        }

        if report.changed {
            logger.info("indexes for \(schema.apiName): +\(report.created.count) -\(report.dropped.count)")
        }
        return report
    }

    /// Every active object, for `App reindex` and for seeding.
    @discardableResult
    func syncAll() async throws -> [String: Report] {
        var reports: [String: Report] = [:]
        for schema in try await MetadataService(db: db).allSchemas() {
            reports[schema.apiName] = try await sync(schema: schema)
        }
        return reports
    }

    /// Whether Postgres has pg_trgm installed. A database that refuses the
    /// extension simply gets scanning search instead of an error.
    static func trigramAvailable(on sql: SQLDatabase) async -> Bool {
        guard DatabaseFlavor(sql) == .postgres else { return false }
        let row = try? await sql.raw("SELECT 1 AS ok FROM pg_extension WHERE extname = 'pg_trgm'").first()
        return row != nil
    }

    // MARK: - Reading what the database has

    /// Indexes this service owns for one object, and whether each is valid.
    /// The object is read from the index's own predicate rather than its name,
    /// so truncated names can never make one object drop another's index.
    private func existingIndexes(object: String, on sql: SQLDatabase) async throws -> [String: Bool] {
        let query: SQLQueryString
        switch DatabaseFlavor(sql) {
        case .postgres:
            query = """
                SELECT c.relname AS name, pg_get_indexdef(i.indexrelid) AS definition, i.indisvalid AS valid
                FROM pg_index i
                JOIN pg_class c ON c.oid = i.indexrelid
                JOIN pg_class t ON t.oid = i.indrelid
                WHERE t.relname = 'records' AND c.relname LIKE \(bind: "\(Self.namePrefix)%")
                """
        case .sqlite:
            // SQLite stores the statement it was given, and has no notion of an
            // invalid index, so everything it reports is usable.
            query = """
                SELECT name, sql AS definition, 1 AS valid FROM sqlite_master
                WHERE type = 'index' AND tbl_name = 'records' AND name LIKE \(bind: "\(Self.namePrefix)%")
                """
        }
        let rows = try await sql.raw(query).all()

        var found: [String: Bool] = [:]
        for row in rows {
            guard let name = try? row.decode(column: "name", as: String.self),
                  let definition = try? row.decode(column: "definition", as: String.self),
                  definition.contains("object_api_name = '\(object)'") else { continue }
            found[name] = (try? row.decode(column: "valid", as: Bool.self))
                ?? ((try? row.decode(column: "valid", as: Int.self)) == 1)
        }
        return found
    }

}
