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

    /// Multi-select values are stored as JSON arrays and filtered with the
    /// containment operator, which only GIN can serve.
    static func method(for field: FieldDef) -> String {
        field.type == .multipicklist ? "USING GIN " : ""
    }

    /// Must match how `RecordQuery` casts the field, or the planner won't use it.
    static func expression(for field: FieldDef) -> String {
        let key = field.apiName
        switch field.type {
        case .multipicklist:
            // The operator class belongs inside the index's column list.
            return "(data -> '\(key)') jsonb_path_ops"
        case .number, .currency, .percent:
            return "((NULLIF(data ->> '\(key)', ''))::numeric)"
        case .checkbox:
            return "((data ->> '\(key)')::boolean)"
        case .autoNumber:
            // Serves the high-water mark read on every create.
            return "((substring(data ->> '\(key)' from '(\\d+)$'))::bigint)"
        default:
            // Text, dates and picklists all compare as text; ISO dates sort
            // chronologically that way, and a text cast is immutable where a
            // timestamptz cast is not, so it can actually be indexed.
            return "(data ->> '\(key)')"
        }
    }

    /// Auto-numbers are read across deleted records too — that is what stops a
    /// deleted record's number being handed out twice — so their index cannot
    /// carry the `deleted_at` predicate the others use.
    static func predicate(object: String, field: FieldDef) -> String {
        field.type == .autoNumber
            ? "object_api_name = '\(object)'"
            : "object_api_name = '\(object)' AND deleted_at IS NULL"
    }

    static func definition(object: String, field: FieldDef) -> (name: String, sql: String) {
        let expression = expression(for: field)
        let predicate = predicate(object: object, field: field)
        // The name covers the predicate as well, so redefining either rebuilds
        // the index rather than leaving a stale one under the same name.
        let name = indexName(object: object, field: field.apiName, expression: "\(expression) WHERE \(predicate)")
        // The expression needs its own parentheses inside the index's column
        // list, or Postgres parses `data ->> 'x'` as a column name.
        let sql = """
            CREATE INDEX CONCURRENTLY IF NOT EXISTS "\(name)" ON records \(method(for: field))(\(expression)) \
            WHERE \(predicate)
            """
        return (name, sql)
    }

    static func desired(for schema: ObjectSchema) -> [String: String] {
        var wanted: [String: String] = [:]
        for field in schema.fields where field.needsIndex {
            let definition = definition(object: schema.apiName, field: field)
            wanted[definition.name] = definition.sql
        }
        return wanted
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

        let wanted = isActive ? Self.desired(for: schema) : [:]
        let existing = try await existingIndexes(object: schema.apiName, on: sql)
        var report = Report()

        for (name, valid) in existing where wanted[name] == nil || !valid {
            do {
                try await sql.raw("DROP INDEX CONCURRENTLY IF EXISTS \(raw: quoted(name))").run()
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

    // MARK: - Reading what the database has

    /// Indexes this service owns for one object, and whether each is valid.
    /// The object is read from the index's own predicate rather than its name,
    /// so truncated names can never make one object drop another's index.
    private func existingIndexes(object: String, on sql: SQLDatabase) async throws -> [String: Bool] {
        let rows = try await sql.raw("""
            SELECT c.relname AS name, pg_get_indexdef(i.indexrelid) AS definition, i.indisvalid AS valid
            FROM pg_index i
            JOIN pg_class c ON c.oid = i.indexrelid
            JOIN pg_class t ON t.oid = i.indrelid
            WHERE t.relname = 'records' AND c.relname LIKE \(bind: "\(Self.namePrefix)%")
            """).all()

        var found: [String: Bool] = [:]
        for row in rows {
            guard let name = try? row.decode(column: "name", as: String.self),
                  let definition = try? row.decode(column: "definition", as: String.self),
                  definition.contains("object_api_name = '\(object)'::text") else { continue }
            found[name] = (try? row.decode(column: "valid", as: Bool.self)) ?? false
        }
        return found
    }

    private func quoted(_ identifier: String) -> String {
        "\"\(identifier.replacingOccurrences(of: "\"", with: ""))\""
    }
}
