import Fluent
import SQLKit
import Vapor

/// Substring search that an index can serve.
///
/// `ILIKE '%term%'` reads every record of an object, because no ordinary index
/// can answer it. The two engines solve that differently:
///
/// - **Postgres** keeps the query exactly as it was and makes it fast with a
///   GIN trigram index per searchable field (`RecordIndexService` builds those).
/// - **SQLite** has no trigram index, but does have FTS5 with a trigram
///   tokenizer, which needs a table of its own — this service maintains it.
///
/// Both end up matching case-insensitive substrings, so search behaves the same
/// either way.
struct SearchIndexService {
    let db: Database
    var logger: Logger = Logger(label: "mission-flow.search")

    static let table = "record_search"
    /// Trigram matching needs three characters; shorter terms fall back to a scan.
    static let minimumTermLength = 3

    private var sql: SQLDatabase? {
        db as? SQLDatabase
    }

    private var isSQLite: Bool {
        guard let sql else { return false }
        return DatabaseFlavor(sql) == .sqlite
    }

    /// The text a record contributes to the index.
    static func body(for schema: ObjectSchema, data: [String: JSONValue]) -> String {
        schema.searchableFields
            .map { (data[$0.apiName] ?? .null).displayString }
            .filter { !$0.isEmpty }
            .joined(separator: " ")
    }

    // MARK: - Maintenance (SQLite only; Postgres needs none)

    func record(id: UUID, schema: ObjectSchema, data: [String: JSONValue]) async throws {
        guard isSQLite, let sql else { return }
        let body = Self.body(for: schema, data: data)
        try await sql.raw("DELETE FROM \(raw: Self.table) WHERE record_id = \(bind: id.uuidString)").run()
        guard !body.isEmpty else { return }
        try await sql.raw("""
            INSERT INTO \(raw: Self.table) (record_id, object_api_name, body)
            VALUES (\(bind: id.uuidString), \(bind: schema.apiName), \(bind: body))
            """).run()
    }

    func remove(ids: [UUID]) async throws {
        guard isSQLite, let sql, !ids.isEmpty else { return }
        for id in ids {
            try await sql.raw("DELETE FROM \(raw: Self.table) WHERE record_id = \(bind: id.uuidString)").run()
        }
    }

    /// Rebuilds one object's entries from the records themselves, for `reindex`
    /// and after a schema change alters which fields are searchable.
    func rebuild(schema: ObjectSchema) async throws {
        guard isSQLite, let sql else { return }
        let dialect = RecordDialect(sql)
        let fields = schema.searchableFields
        try await sql.raw("DELETE FROM \(raw: Self.table) WHERE object_api_name = \(bind: schema.apiName)").run()
        guard !fields.isEmpty else { return }

        // Build the body in SQL rather than loading every record into memory.
        var body = ""
        for field in fields {
            guard let expression = try? dialect.textSQL(field.apiName) else { continue }
            let piece = "COALESCE(\(expression), '')"
            body = body.isEmpty ? piece : "\(body) || ' ' || \(piece)"
        }
        guard !body.isEmpty else { return }

        try await sql.raw("""
            INSERT INTO \(raw: Self.table) (record_id, object_api_name, body)
            SELECT id, object_api_name, \(raw: body) FROM records
            WHERE object_api_name = \(bind: schema.apiName) AND deleted_at IS NULL
            """).run()
    }

    func rebuildAll() async throws {
        guard isSQLite else { return }
        for schema in try await MetadataService(db: db).allSchemas() {
            try await rebuild(schema: schema)
        }
    }

    // MARK: - Query terms

    /// FTS5 treats bare punctuation as syntax, so the term is passed as a
    /// quoted string with any embedded quotes doubled.
    static func matchExpression(for term: String) -> String {
        "\"\(term.replacingOccurrences(of: "\"", with: "\"\""))\""
    }

    static func canUseIndex(term: String) -> Bool {
        term.trimmingCharacters(in: .whitespaces).count >= minimumTermLength
    }
}

/// The SQLite search table. Postgres gets the trigram extension instead.
struct CreateSearchIndex: AsyncMigration {
    func prepare(on database: Database) async throws {
        guard let sql = database as? SQLDatabase else { return }
        switch DatabaseFlavor(sql) {
        case .sqlite:
            // The trigram tokenizer is what makes MATCH behave like a substring
            // search rather than whole-word matching.
            try await sql.raw("""
                CREATE VIRTUAL TABLE IF NOT EXISTS \(raw: SearchIndexService.table)
                USING fts5(record_id UNINDEXED, object_api_name UNINDEXED, body, tokenize='trigram')
                """).run()
        case .postgres:
            // Needs privileges the database may not grant; search still works
            // without it, just by scanning, so a refusal is not fatal.
            do {
                try await sql.raw("CREATE EXTENSION IF NOT EXISTS pg_trgm").run()
            } catch {
                database.logger.warning("pg_trgm is unavailable, so search will scan: \(error)")
            }
        }
    }

    func revert(on database: Database) async throws {
        guard let sql = database as? SQLDatabase, DatabaseFlavor(sql) == .sqlite else { return }
        try await sql.raw("DROP TABLE IF EXISTS \(raw: SearchIndexService.table)").run()
    }
}
