import Fluent
import SQLKit
import Vapor

/// Which engine is behind the connection. Installers choose; everything below
/// adapts, so neither engine is a second-class citizen.
enum DatabaseFlavor: String {
    case postgres
    case sqlite

    init(_ sql: SQLDatabase) {
        self = sql.dialect.name.lowercased().contains("sqlite") ? .sqlite : .postgres
    }
}

/// The SQL that differs between Postgres and SQLite.
///
/// Records live in a JSON column, and JSON access is where the two engines
/// diverge most: Postgres has jsonb operators and casts, SQLite has the JSON1
/// functions. Anything touching `data` goes through here.
///
/// Each expression exists once, as a string, and the query builders wrap that
/// same string — an index and the query it serves can never drift apart.
struct RecordDialect {
    let flavor: DatabaseFlavor

    init(_ sql: SQLDatabase) {
        flavor = DatabaseFlavor(sql)
    }

    init(flavor: DatabaseFlavor) {
        self.flavor = flavor
    }

    // MARK: - Field expressions, as SQL text

    /// The field as text. SQLite returns numbers and booleans typed, so it
    /// needs an explicit cast to compare against bound strings.
    func textSQL(_ key: String) throws -> String {
        let key = try JSONKey.validated(key)
        switch flavor {
        case .postgres: return "data ->> '\(key)'"
        case .sqlite: return "CAST(json_extract(data, '$.\(key)') AS TEXT)"
        }
    }

    func numberSQL(_ key: String) throws -> String {
        let key = try JSONKey.validated(key)
        switch flavor {
        case .postgres: return "(NULLIF(data ->> '\(key)', ''))::numeric"
        case .sqlite: return "CAST(json_extract(data, '$.\(key)') AS REAL)"
        }
    }

    /// Postgres renders JSON booleans as the text `true`; SQLite renders them
    /// as 1 and 0. Both are normalised to an integer, so one bind fits both.
    func booleanSQL(_ key: String) throws -> String {
        let key = try JSONKey.validated(key)
        switch flavor {
        case .postgres: return "CASE WHEN (data ->> '\(key)') = 'true' THEN 1 ELSE 0 END"
        case .sqlite: return "CASE WHEN json_extract(data, '$.\(key)') IN (1, 'true') THEN 1 ELSE 0 END"
        }
    }

    /// The indexable form of a text field for substring search. Postgres only:
    /// SQLite uses its FTS5 table instead.
    func trigramIndexSQL(_ key: String) throws -> String {
        let key = try JSONKey.validated(key)
        return "(data ->> '\(key)') gin_trgm_ops"
    }

    /// The indexable form of a multi-select field. Postgres only.
    func arrayIndexSQL(_ key: String) throws -> String {
        let key = try JSONKey.validated(key)
        return "(data -> '\(key)') jsonb_path_ops"
    }

    // MARK: - The same expressions, for queries

    func text(_ key: String) throws -> SQLQueryString { "\(raw: try textSQL(key))" }
    func number(_ key: String) throws -> SQLQueryString { "\(raw: try numberSQL(key))" }
    func boolean(_ key: String) throws -> SQLQueryString { "\(raw: try booleanSQL(key))" }

    /// True when a multi-select field's array holds `value`.
    func arrayContains(_ key: String, value: String) throws -> SQLQueryString {
        let key = try JSONKey.validated(key)
        switch flavor {
        case .postgres:
            return "(data -> \(raw: "'\(key)'")) @> \(bind: "[\"\(value)\"]")::jsonb"
        case .sqlite:
            return """
                EXISTS (SELECT 1 FROM json_each(records.data, \(raw: "'$.\(key)'")) \
                WHERE json_each.value = \(bind: value))
                """
        }
    }

    /// The blob with one key taken out, for clearing a lookup.
    func withoutKey(_ key: String) throws -> SQLQueryString {
        let key = try JSONKey.validated(key)
        switch flavor {
        case .postgres: return "data - \(raw: "'\(key)'")"
        case .sqlite: return "json_remove(data, \(raw: "'$.\(key)'"))"
        }
    }

    /// Case-insensitive matching. SQLite's LIKE already ignores ASCII case.
    var caseInsensitiveLike: SQLQueryString {
        flavor == .postgres ? "ILIKE" : "LIKE"
    }

    // MARK: - Index DDL

    /// Postgres can build without locking writes; SQLite has no such option,
    /// and does not need one at the scale it is used.
    func createIndex(name: String, expression: String, predicate: String, method: String) -> String {
        // An operator expression needs its own parentheses inside the index's
        // column list, or Postgres reads it as a column name. An expression
        // carrying an operator class must not be double-wrapped, because the
        // class has to stay at the top level.
        let column = method.isEmpty ? "(\(expression))" : expression
        switch flavor {
        case .postgres:
            return """
                CREATE INDEX CONCURRENTLY IF NOT EXISTS "\(name)" ON records \(method)(\(column)) \
                WHERE \(predicate)
                """
        case .sqlite:
            return "CREATE INDEX IF NOT EXISTS \"\(name)\" ON records (\(column)) WHERE \(predicate)"
        }
    }

    func dropIndex(name: String) -> String {
        switch flavor {
        case .postgres: return "DROP INDEX CONCURRENTLY IF EXISTS \"\(name)\""
        case .sqlite: return "DROP INDEX IF EXISTS \"\(name)\""
        }
    }

    /// SQLite has no inverted index, so multi-select containment cannot be
    /// indexed there; those fields are skipped rather than given a useless one.
    var supportsArrayIndexes: Bool {
        flavor == .postgres
    }

    /// Descending index ordering. SQLite rejects NULLS LAST in an index, but
    /// sorts NULLs last under DESC anyway, so the ordering still matches.
    func descending(_ column: String) -> String {
        flavor == .postgres ? "\(column) DESC NULLS LAST" : "\(column) DESC"
    }

    /// Postgres stores records as JSONB; SQLite keeps JSON as text.
    var usesBinaryJSON: Bool {
        flavor == .postgres
    }

    // MARK: - The database's own clock

    /// The database's current time, in the representation a `Date` is stored
    /// in — so the value can be compared against a timestamp column, and read
    /// back into Swift, without conversion.
    ///
    /// Postgres has a timestamp type and `now()` returns it. SQLite has no date
    /// type: Fluent stores a `Date` as a float of seconds since 1970, and
    /// `CURRENT_TIMESTAMP` would return *text* — which SQLite orders after every
    /// number, so a comparison against it silently matches nothing. The julian
    /// day arithmetic below is that same float.
    var nowSQL: String {
        switch flavor {
        case .postgres: return "now()"
        // 2440587.5 is the julian day at the unix epoch.
        case .sqlite: return "((julianday('now') - 2440587.5) * 86400.0)"
        }
    }

    var now: SQLQueryString { "\(raw: nowSQL)" }
}

/// Field API names are validated before they reach SQL.
///
/// A JSON key must be a literal, not a bind parameter: an expression index is
/// matched by its parsed expression, and `data ->> $1` does not match an index
/// built on `data ->> 'amount'`. Names are validated to letters, digits and
/// underscores when a schema is saved, and again here, so this can never carry
/// user input into SQL.
enum JSONKey {
    static func validated(_ apiName: String) throws -> String {
        guard !apiName.isEmpty,
              apiName.allSatisfy({ $0.isLetter || $0.isNumber || $0 == "_" }) else {
            throw Abort(.badRequest, reason: "Invalid field name '\(apiName)'")
        }
        return apiName
    }
}
