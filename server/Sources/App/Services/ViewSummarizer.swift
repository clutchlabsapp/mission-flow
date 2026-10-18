import Foundation
import Fluent
import SQLKit
import Vapor

/// One group of a summarized view: the values it was grouped by, how many
/// records fell into it, and each aggregate worked out for it.
struct ViewGroup: Content {
    var keys: [String?]
    var count: Int
    var values: [String: Double?]
    /// The records of this group, when the view keeps its rows on screen.
    var records: [RecordDTO] = []
}

struct ViewSummaryResult: Content {
    var groups: [ViewGroup]
    /// The same aggregates over every matching record, for a totals row.
    var total: ViewGroup
}

/// Runs the aggregate half of a view. The rows come from `RecordService.list`
/// as before; this asks the database for the counts and sums instead of
/// totalling them in memory, so a summary over 300k records is one query.
struct ViewSummarizer {
    let schema: ObjectSchema
    let user: AuthContext
    let builder: RecordQuery

    /// Grouping and aggregating happen in SQL, so a field has to be stored:
    /// formulas are worked out per record after the read and have nothing to
    /// group on. Hidden fields are refused rather than quietly dropped, so a
    /// summary never implies a value the reader cannot see.
    func validate(_ definition: ViewDef) throws {
        guard definition.summarizeBy.count <= ViewDef.maximumGroupings else {
            throw Abort(.badRequest, reason: "A view can be summarized by at most \(ViewDef.maximumGroupings) fields")
        }
        for name in definition.summarizeBy {
            _ = try storedField(name, verb: "summarize by")
        }
        for aggregate in definition.aggregates {
            guard let name = aggregate.field else {
                guard aggregate.function == .count else {
                    throw Abort(.badRequest, reason: "\(aggregate.function.rawValue.uppercased()) needs a field")
                }
                continue
            }
            let field = try storedField(name, verb: "total")
            if aggregate.function != .count {
                guard let type = field?.type, [.number, .currency, .percent].contains(type) else {
                    throw Abort(.badRequest,
                                reason: "\(aggregate.function.rawValue.uppercased()) needs a number field, and '\(name)' is not one")
                }
            }
        }
    }

    /// Returns nil for a system column, which is stored but has no FieldDef.
    @discardableResult
    private func storedField(_ name: String, verb: String) throws -> FieldDef? {
        if SystemColumn(rawValue: name) != nil { return nil }
        guard let field = schema.field(name) else {
            throw Abort(.badRequest, reason: "Unknown field '\(name)' on \(schema.apiName)")
        }
        guard user.fieldAccess(object: schema.apiName, field: name) != .hidden else {
            throw Abort(.forbidden, reason: "You cannot see '\(field.label)'")
        }
        guard !field.isComputed else {
            throw Abort(.badRequest, reason: "'\(field.label)' is calculated, so it cannot be used to \(verb)")
        }
        guard !field.encrypted else {
            throw Abort(.badRequest, reason: "'\(field.label)' is encrypted, so it cannot be used to \(verb)")
        }
        return field
    }

    func run(definition: ViewDef, where whereSQL: SQLQueryString, on sql: any SQLDatabase) async throws -> ViewSummaryResult {
        try validate(definition)

        let groupExpressions = try definition.summarizeBy.map { try builder.expression(for: $0) }
        let aggregateExpressions = try definition.aggregates.map { try aggregateSQL($0) }

        var select: SQLQueryString = "COUNT(*) AS row_count"
        for (index, expression) in groupExpressions.enumerated() {
            select = "\(expression) AS g\(raw: String(index)), \(select)"
        }
        for (index, expression) in aggregateExpressions.enumerated() {
            select = "\(select), \(expression) AS a\(raw: String(index))"
        }

        // Ordinals rather than aliases in GROUP BY: both engines accept them,
        // and an expression repeated by hand is an expression that can drift.
        let ordinals = (1...max(groupExpressions.count, 1)).prefix(groupExpressions.count)
            .map(String.init).joined(separator: ", ")
        var statement: SQLQueryString = "SELECT \(select) FROM records WHERE \(whereSQL)"
        if !groupExpressions.isEmpty {
            statement = "\(statement) GROUP BY \(raw: ordinals) ORDER BY \(raw: ordinals)"
        }

        let rows = try await sql.raw(statement).all()
        let groups = rows.map { decode(row: $0, definition: definition, groupCount: groupExpressions.count) }

        // The totals row is the same question without the grouping.
        var totalStatement: SQLQueryString = "SELECT COUNT(*) AS row_count"
        for (index, expression) in aggregateExpressions.enumerated() {
            totalStatement = "\(totalStatement), \(expression) AS a\(raw: String(index))"
        }
        totalStatement = "\(totalStatement) FROM records WHERE \(whereSQL)"
        let totalRow = try await sql.raw(totalStatement).first()
        let total = totalRow.map { decode(row: $0, definition: definition, groupCount: 0) }
            ?? ViewGroup(keys: [], count: 0, values: [:])

        return ViewSummaryResult(groups: groups, total: total)
    }

    /// Files each record under the group its own values put it in. Counts and
    /// totals came from SQL over every matching record; these rows are only
    /// the page that was read, so a group can show fewer rows than it counts.
    static func bucket(_ records: [RecordDTO], into groups: [ViewGroup],
                       definition: ViewDef, schema: ObjectSchema) -> [ViewGroup] {
        var byKey: [String: [RecordDTO]] = [:]
        for record in records {
            let keys = definition.summarizeBy.map { name in
                GroupKey.canonical(value: record.data[name], field: schema.field(name))
            }
            byKey[identity(keys), default: []].append(record)
        }
        return groups.map { group in
            var copy = group
            copy.records = byKey[identity(group.keys)] ?? []
            return copy
        }
    }

    /// A group is identified by its levels together; the separator cannot
    /// appear in a canonical key.
    private static func identity(_ keys: [String?]) -> String {
        keys.map { $0 ?? "\u{0}null" }.joined(separator: "\u{0}")
    }

    private func aggregateSQL(_ aggregate: ViewAggregate) throws -> SQLQueryString {
        guard let field = aggregate.field else { return "COUNT(*)" }
        let expression = try builder.expression(for: field)
        switch aggregate.function {
        case .count:
            // Counting a field means counting the records that have one.
            return "COUNT(\(expression))"
        case .sum: return "SUM(\(expression))"
        case .avg: return "AVG(\(expression))"
        case .min: return "MIN(\(expression))"
        case .max: return "MAX(\(expression))"
        }
    }

    /// A group key comes back typed as its expression: a number field groups
    /// on a numeric cast and a checkbox on an integer, so asking for text
    /// first would hand back the raw bytes on Postgres.
    private func rawKey(from row: any SQLRow, column: String, field: FieldDef?) -> String? {
        switch field?.type {
        case .number, .currency, .percent, .checkbox:
            return number(from: row, column: column).map { String($0) }
        default:
            return try? row.decode(column: column, as: String?.self)
        }
    }

    /// The two engines hand back a sum as several different types — Postgres
    /// counts as an integer and totals numerics as a decimal, SQLite returns a
    /// double — so each is tried rather than assuming one.
    private func number(from row: any SQLRow, column: String) -> Double? {
        if let value = try? row.decode(column: column, as: Double.self) { return value }
        if let value = try? row.decode(column: column, as: Decimal.self) { return NSDecimalNumber(decimal: value).doubleValue }
        if let value = try? row.decode(column: column, as: Int.self) { return Double(value) }
        if let value = try? row.decode(column: column, as: String.self) { return Double(value) }
        // Nothing decoded: either the group has no value to total, or it is null.
        return nil
    }

    private func decode(row: any SQLRow, definition: ViewDef, groupCount: Int) -> ViewGroup {
        let keys = (0..<groupCount).map { index -> String? in
            let field = schema.field(definition.summarizeBy[index])
            return GroupKey.canonical(sql: rawKey(from: row, column: "g\(index)", field: field), field: field)
        }
        var values: [String: Double?] = [:]
        for (index, aggregate) in definition.aggregates.enumerated() {
            values[aggregate.key] = number(from: row, column: "a\(index)")
        }
        let count = Int(number(from: row, column: "row_count") ?? 0)
        return ViewGroup(keys: keys, count: count, values: values)
    }
}
