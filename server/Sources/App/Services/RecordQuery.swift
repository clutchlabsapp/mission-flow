import Fluent
import SQLKit
import Vapor

/// Renders a field's API name as a SQL literal for JSONB key access.
///
/// The key must be a literal, not a bind parameter: Postgres matches an
/// expression index by the parsed expression, and `data ->> $1` does not match
/// an index built on `data ->> 'amount'`. API names are validated to letters,
/// digits and underscores when the schema is saved; anything else is rejected
/// here as well, so this can never carry user input into SQL.
enum JSONKey {
    static func literal(_ apiName: String) throws -> SQLQueryString {
        guard !apiName.isEmpty,
              apiName.allSatisfy({ $0.isLetter || $0.isNumber || $0 == "_" }) else {
            throw Abort(.badRequest, reason: "Invalid field name '\(apiName)'")
        }
        return "\(raw: "'\(apiName)'")"
    }

    /// For call sites that cannot throw; unsafe names fall back to a key that
    /// matches nothing rather than being interpolated.
    static func safeLiteral(_ apiName: String) -> SQLQueryString {
        (try? literal(apiName)) ?? "\(raw: "'\u{0}'")"
    }
}

/// Columns that live on the table itself rather than inside the JSONB blob.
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

/// Turns metadata-defined filters and sorts into SQL over the JSONB `data` column.
struct RecordQuery {
    let schema: ObjectSchema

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
            return "NULLIF(data ->> \(try JSONKey.literal(fieldName)), '')::numeric"
        case .checkbox:
            return "(data ->> \(try JSONKey.literal(fieldName)))::boolean"
        case .date, .datetime:
            // ISO dates order correctly as text, and a text cast is immutable
            // where ::timestamptz is not — which is what makes it indexable.
            return "data ->> \(try JSONKey.literal(fieldName))"
        default:
            return "data ->> \(try JSONKey.literal(fieldName))"
        }
    }

    func clause(for filter: ReportFilter) throws -> SQLQueryString {
        let lhs = try expression(for: filter.field)
        let value = filter.value ?? .null

        switch filter.op {
        case .isNull:
            return "(\(lhs)) IS NULL OR (data ->> \(JSONKey.safeLiteral(filter.field))) = ''"
        case .notNull:
            return "(\(lhs)) IS NOT NULL AND (data ->> \(JSONKey.safeLiteral(filter.field))) <> ''"
        case .contains:
            return "(data ->> \(JSONKey.safeLiteral(filter.field))) ILIKE \(bind: "%\(value.displayString)%")"
        case .startsWith:
            return "(data ->> \(JSONKey.safeLiteral(filter.field))) ILIKE \(bind: "\(value.displayString)%")"
        case .includes:
            let values = value.arrayValue?.map(\.displayString) ?? [value.displayString]
            var sql: SQLQueryString = "FALSE"
            // Multi-selects hold JSON arrays and match by containment, which GIN
            // serves; everything else is a scalar and matches by equality, which
            // the field's btree serves. Mixing both shapes in one OR would make
            // neither index usable.
            let isMultiSelect = schema.field(filter.field)?.type == .multipicklist
            for candidate in values {
                if isMultiSelect {
                    sql = "\(sql) OR (data -> \(JSONKey.safeLiteral(filter.field))) @> \(bind: "[\"\(candidate)\"]")::jsonb"
                } else {
                    sql = "\(sql) OR (data ->> \(JSONKey.safeLiteral(filter.field))) = \(bind: candidate)"
                }
            }
            return sql
        case .eq, .ne, .lt, .lte, .gt, .gte:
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

    /// Binds the comparison value using the same cast as the left-hand side.
    private func typedBind(_ value: JSONValue, for fieldName: String) throws -> SQLQueryString {
        if SystemColumn(rawValue: fieldName) != nil {
            return "\(bind: value.displayString)::text"
        }
        guard let field = schema.field(fieldName) else {
            throw Abort(.badRequest, reason: "Unknown field '\(fieldName)'")
        }
        switch field.type {
        case .number, .currency, .percent:
            return "\(bind: value.doubleValue ?? 0)::numeric"
        case .checkbox:
            return "\(bind: value.boolValue ?? false)::boolean"
        case .date, .datetime:
            return "\(bind: value.displayString)"
        default:
            return "\(bind: value.displayString)"
        }
    }

    /// Text search. Formula fields are not stored, so when the name field is a
    /// formula we search every stored text-like field instead.
    func searchClause(term: String) -> SQLQueryString {
        let pattern = "%\(term)%"
        let nameField = schema.field(schema.nameField)
        if let nameField, !nameField.isComputed {
            return "(data ->> \(JSONKey.safeLiteral(nameField.apiName))) ILIKE \(bind: pattern)"
        }
        let searchable = schema.fields.filter {
            !$0.isComputed && [.text, .textarea, .email, .phone, .url, .picklist, .autoNumber].contains($0.type)
        }
        guard !searchable.isEmpty else { return "TRUE" }
        var sql: SQLQueryString = "FALSE"
        for field in searchable {
            sql = "\(sql) OR (data ->> \(JSONKey.safeLiteral(field.apiName))) ILIKE \(bind: pattern)"
        }
        return sql
    }

    func orderBy(_ sorts: [ReportSort]) throws -> SQLQueryString? {
        // Computed fields have no column to sort on.
        let sorts = sorts.filter { SystemColumn(rawValue: $0.field) != nil || schema.field($0.field)?.isComputed == false }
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
