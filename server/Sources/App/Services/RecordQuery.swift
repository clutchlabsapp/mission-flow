import Fluent
import SQLKit
import Vapor

/// Columns that live on the table itself rather than inside the JSON blob.
enum SystemColumn: String, CaseIterable {
    case id, ownerId, createdAt, updatedAt, createdBy, updatedBy

    var column: String {
        switch self {
        case .id: return "id"
        case .ownerId: return "owner_id"
        case .createdAt: return "created_at"
        case .updatedAt: return "updated_at"
        case .createdBy: return "created_by"
        case .updatedBy: return "updated_by"
        }
    }
}

/// Turns metadata-defined filters and sorts into SQL over the JSON `data`
/// column. Engine differences live in `RecordDialect`, not here.
struct RecordQuery {
    let schema: ObjectSchema
    let dialect: RecordDialect

    /// SQL expression yielding the field's value, cast to a comparable type.
    func expression(for fieldName: String) throws -> SQLQueryString {
        if let system = SystemColumn(rawValue: fieldName) {
            return "\(raw: system.column)"
        }
        guard let field = schema.field(fieldName) else {
            throw Abort(.badRequest, reason: "Unknown field '\(fieldName)' on \(schema.apiName)")
        }
        switch field.type {
        case .number, .currency, .percent:
            return try dialect.number(fieldName)
        case .checkbox:
            return try dialect.boolean(fieldName)
        default:
            // Text, dates and picklists all compare as text; ISO dates order
            // chronologically that way, and a text cast can be indexed where a
            // timestamp cast cannot.
            return try dialect.text(fieldName)
        }
    }

    func clause(for filter: ViewFilter) throws -> SQLQueryString {
        let value = filter.value ?? .null
        let field = schema.field(filter.field)
        // Compared as stored, a filter on an encrypted field would quietly
        // match nothing. Saying so is better than an empty list.
        if let field, field.encrypted {
            throw Abort(.badRequest, reason: "'\(field.label)' is encrypted, so it cannot be filtered on")
        }

        switch filter.op {
        case .isNull:
            let lhs = try expression(for: filter.field)
            // An empty multi-select reads as the text "[]" on both engines, and
            // the formula engine already counts it as blank.
            if field?.type == .multipicklist {
                return "(\(lhs)) IS NULL OR (\(lhs)) = '' OR (\(lhs)) = '[]'"
            }
            return "(\(lhs)) IS NULL OR (\(lhs)) = ''"
        case .notNull:
            let lhs = try expression(for: filter.field)
            if field?.type == .multipicklist {
                return "(\(lhs)) IS NOT NULL AND (\(lhs)) <> '' AND (\(lhs)) <> '[]'"
            }
            return "(\(lhs)) IS NOT NULL AND (\(lhs)) <> ''"
        case .contains:
            let lhs = try textExpression(for: filter.field)
            return "(\(lhs)) \(dialect.caseInsensitiveLike) \(bind: "%\(value.displayString)%")"
        case .startsWith:
            let lhs = try textExpression(for: filter.field)
            return "(\(lhs)) \(dialect.caseInsensitiveLike) \(bind: "\(value.displayString)%")"
        case .includes:
            let values = value.arrayValue?.map(\.displayString) ?? [value.displayString]
            var sql: SQLQueryString = "FALSE"
            // Multi-selects hold arrays and match by containment; everything
            // else is a scalar and matches by equality. Mixing both shapes in
            // one OR would stop either index being usable.
            for candidate in values {
                if field?.type == .multipicklist {
                    sql = "\(sql) OR \(try dialect.arrayContains(filter.field, value: candidate))"
                } else {
                    sql = "\(sql) OR (\(try textExpression(for: filter.field))) = \(bind: candidate)"
                }
            }
            return sql
        case .eq, .ne, .lt, .lte, .gt, .gte:
            let lhs = try expression(for: filter.field)
            let op: SQLQueryString
            switch filter.op {
            case .eq: op = "="
            case .ne: op = "<>"
            case .lt: op = "<"
            case .lte: op = "<="
            case .gt: op = ">"
            default: op = ">="
            }
            return try "(\(lhs)) \(op) \(typedBind(value, for: filter.field))"
        }
    }

    /// Text form of a field, for the operators that are always textual.
    private func textExpression(for fieldName: String) throws -> SQLQueryString {
        if let system = SystemColumn(rawValue: fieldName) {
            return "\(raw: system.column)"
        }
        return try dialect.text(fieldName)
    }

    /// Binds the comparison value to match the cast on the left-hand side.
    private func typedBind(_ value: JSONValue, for fieldName: String) throws -> SQLQueryString {
        if SystemColumn(rawValue: fieldName) != nil {
            return "\(bind: value.displayString)"
        }
        guard let field = schema.field(fieldName) else {
            throw Abort(.badRequest, reason: "Unknown field '\(fieldName)'")
        }
        switch field.type {
        case .number, .currency, .percent:
            return "\(bind: value.doubleValue ?? 0)"
        case .checkbox:
            // Both engines normalise booleans to 1/0 in `RecordDialect`.
            return "\(bind: (value.boolValue ?? false) ? 1 : 0)"
        default:
            return "\(bind: value.displayString)"
        }
    }

    /// Text search over the object's searchable fields.
    ///
    /// On SQLite this goes through the FTS5 table, whose trigram tokenizer
    /// matches substrings. On Postgres it stays a plain `ILIKE`, which the GIN
    /// trigram indexes serve. Terms too short for trigram matching fall back to
    /// scanning on both.
    func searchClause(term: String) -> SQLQueryString {
        let searchable = schema.searchableFields
        guard !searchable.isEmpty else { return "TRUE" }

        if dialect.flavor == .sqlite, SearchIndexService.canUseIndex(term: term) {
            return """
                id IN (SELECT record_id FROM \(raw: SearchIndexService.table) \
                WHERE object_api_name = \(bind: schema.apiName) \
                AND body MATCH \(bind: SearchIndexService.matchExpression(for: term)))
                """
        }

        let pattern = "%\(term)%"
        let like = dialect.caseInsensitiveLike
        var sql: SQLQueryString = "FALSE"
        for field in searchable {
            guard let lhs = try? dialect.text(field.apiName) else { continue }
            sql = "\(sql) OR (\(lhs)) \(like) \(bind: pattern)"
        }
        return sql
    }

    func orderBy(_ sorts: [ViewSort]) throws -> SQLQueryString? {
        // Computed fields have no column to sort on, and encrypted ones no
        // order: both are skipped rather than failing the whole list.
        let sorts = sorts.filter {
            SystemColumn(rawValue: $0.field) != nil
                || (schema.field($0.field).map { !$0.isComputed && !$0.encrypted } ?? false)
        }
        guard !sorts.isEmpty else { return nil }
        var sql: SQLQueryString = ""
        for (index, sort) in sorts.enumerated() {
            let expression = try expression(for: sort.field)
            let direction: SQLQueryString = sort.direction == .desc ? "DESC" : "ASC"
            sql = index == 0 ? "\(expression) \(direction) NULLS LAST" : "\(sql), \(expression) \(direction) NULLS LAST"
        }
        return sql
    }
}

/// Combines numbered filter clauses using logic like "1 AND (2 OR 3)".
enum FilterLogic {
    static func combine(_ clauses: [SQLQueryString], logic: String?) throws -> SQLQueryString? {
        guard !clauses.isEmpty else { return nil }
        guard let logic, !logic.trimmingCharacters(in: .whitespaces).isEmpty else {
            var sql: SQLQueryString = "(\(clauses[0]))"
            for clause in clauses.dropFirst() { sql = "\(sql) AND (\(clause))" }
            return sql
        }
        var parser = LogicParser(tokens: try Lexer.tokenize(logic), clauses: clauses)
        let sql = try parser.parseOr()
        try parser.expectEnd()
        return sql
    }
}

private struct LogicParser {
    let tokens: [Token]
    let clauses: [SQLQueryString]
    var pos = 0

    var peek: Token { tokens[pos] }

    mutating func advance() -> Token {
        let token = tokens[pos]
        if pos < tokens.count - 1 { pos += 1 }
        return token
    }

    mutating func expectEnd() throws {
        guard peek == .eof else {
            throw Abort(.badRequest, reason: "Invalid filter logic")
        }
    }

    mutating func match(_ keyword: String) -> Bool {
        if case .identifier(let name) = peek, name.uppercased() == keyword { _ = advance(); return true }
        if case .op(let name) = peek, name == keyword { _ = advance(); return true }
        return false
    }

    mutating func parseOr() throws -> SQLQueryString {
        var left = try parseAnd()
        while match("OR") {
            let right = try parseAnd()
            left = "(\(left)) OR (\(right))"
        }
        return left
    }

    mutating func parseAnd() throws -> SQLQueryString {
        var left = try parseUnary()
        while match("AND") {
            let right = try parseUnary()
            left = "(\(left)) AND (\(right))"
        }
        return left
    }

    mutating func parseUnary() throws -> SQLQueryString {
        if match("NOT") {
            let inner = try parseUnary()
            return "NOT (\(inner))"
        }
        switch advance() {
        case .number(let value):
            let index = Int(value) - 1
            guard clauses.indices.contains(index) else {
                throw Abort(.badRequest, reason: "Filter logic references filter \(Int(value)), which does not exist")
            }
            return clauses[index]
        case .lparen:
            let inner = try parseOr()
            guard peek == .rparen else { throw Abort(.badRequest, reason: "Invalid filter logic: expected ')'") }
            _ = advance()
            return inner
        default:
            throw Abort(.badRequest, reason: "Invalid filter logic")
        }
    }
}
