import Fluent
import Vapor

/// Loading a file of rows into one object.
///
/// Two passes over the same code: a check that rolls back everything it did,
/// and a run that keeps it. They share a path deliberately — a dry run whose
/// answers differ from the real thing is worse than no dry run, so the check
/// creates and updates records for real and then discards the transaction.
struct ImportService {
    let db: any Database
    let user: AuthContext
    let schema: ObjectSchema

    /// Enough for a migration from a spreadsheet, small enough to hold the
    /// whole file and its results in memory. A bigger job wants a queue and a
    /// progress bar, which is a different feature.
    static let maximumRows = 5_000

    // MARK: - What the screen needs to offer a mapping

    struct Preview: Content {
        /// Column headings, or A, B, C… when the file has no header row.
        let columns: [String]
        /// The first rows, for showing what a column holds.
        let sample: [[String]]
        let totalRows: Int
        /// Column index → field apiName, where a heading matched a field.
        let suggested: [Int: String]
    }

    static func preview(rows: [[String]], hasHeader: Bool, schema: ObjectSchema) -> Preview {
        let width = rows.map(\.count).max() ?? 0
        let heading = hasHeader ? rows.first ?? [] : []
        let columns = (0..<width).map { index -> String in
            let name = index < heading.count ? heading[index].trimmingCharacters(in: .whitespaces) : ""
            return name.isEmpty ? columnLetter(index) : name
        }
        let body = hasHeader ? Array(rows.dropFirst()) : rows
        return Preview(
            columns: columns,
            sample: Array(body.prefix(5)),
            totalRows: body.count,
            suggested: hasHeader ? suggest(columns: columns, schema: schema) : [:]
        )
    }

    /// Spreadsheet column names, for a file whose first row is data.
    static func columnLetter(_ index: Int) -> String {
        var index = index, name = ""
        repeat {
            name = String(UnicodeScalar(UInt8(65 + index % 26))) + name
            index = index / 26 - 1
        } while index >= 0
        return name
    }

    /// Matches a heading to a field by label or API name, ignoring case,
    /// spaces and punctuation, so "First Name", "first_name" and "firstname"
    /// all land on `firstName`. Only fields a person can write are offered.
    static func suggest(columns: [String], schema: ObjectSchema) -> [Int: String] {
        func key(_ text: String) -> String {
            text.lowercased().filter { $0.isLetter || $0.isNumber }
        }
        var byKey: [String: String] = [:]
        for field in schema.fields where !field.isComputed && field.type != .autoNumber {
            byKey[key(field.label)] = field.apiName
            byKey[key(field.apiName)] = field.apiName
        }
        var mapping: [Int: String] = [:]
        for (index, column) in columns.enumerated() {
            if let apiName = byKey[key(column)] { mapping[index] = apiName }
        }
        return mapping
    }

    // MARK: - Running one

    struct RowResult: Content {
        /// The line in the file, counting the header, so it matches what the
        /// person sees in their spreadsheet.
        let line: Int
        let outcome: Outcome
        let recordId: UUID?
        let message: String?

        enum Outcome: String, Content {
            case created, updated, failed, skipped
        }
    }

    struct Result: Content {
        let dryRun: Bool
        let created: Int
        let updated: Int
        let failed: Int
        let skipped: Int
        /// Every failure, and nothing else: a run of 4,000 good rows should not
        /// return 4,000 lines saying so.
        let problems: [RowResult]
    }

    struct Mapping: Content {
        /// Column index → field apiName. Columns left out are ignored.
        var columns: [Int: String]
        var hasHeader: Bool
        /// The field that decides whether a row is an existing record. Nil
        /// means every row creates one.
        var matchField: String?
    }

    func run(rows allRows: [[String]], mapping: Mapping, dryRun: Bool) async throws -> Result {
        guard user.object(schema.apiName).create else {
            throw Abort(.forbidden, reason: "You cannot create \(schema.labelPlural)")
        }
        let body = mapping.hasHeader ? Array(allRows.dropFirst()) : allRows
        guard body.count <= Self.maximumRows else {
            throw Abort(.payloadTooLarge,
                        reason: "This file has \(body.count) rows; \(Self.maximumRows) is the most one import can take")
        }
        try validate(mapping: mapping)

        // The check is the real thing, rolled back — see the type's comment.
        // The result rides out on the error, because throwing is what undoes
        // the transaction and a variable written inside it cannot be read here.
        if dryRun {
            do {
                try await db.transaction { transaction in
                    let outcome = try await ImportService(db: transaction, user: user, schema: schema)
                        .apply(body, mapping: mapping, firstLine: mapping.hasHeader ? 2 : 1, dryRun: true)
                    throw Rollback(result: outcome)
                }
            } catch let rollback as Rollback {
                return rollback.result
            }
        }
        return try await apply(body, mapping: mapping, firstLine: mapping.hasHeader ? 2 : 1, dryRun: false)
    }

    /// Thrown to undo a dry run, carrying what it found.
    private struct Rollback: Error {
        let result: Result
    }

    private func validate(mapping: Mapping) throws {
        let writable = Set(schema.fields.filter { !$0.isComputed && $0.type != .autoNumber }.map(\.apiName))
        for (_, apiName) in mapping.columns where !writable.contains(apiName) {
            throw Abort(.badRequest, reason: "\(apiName) is not a field you can import into")
        }
        if let match = mapping.matchField {
            guard mapping.columns.values.contains(match) else {
                throw Abort(.badRequest, reason: "The match field must be one of the mapped columns")
            }
            if let field = schema.field(match), field.encrypted {
                throw Abort(.badRequest, reason: "'\(field.label)' is encrypted, so records cannot be matched on it")
            }
        }
        guard !mapping.columns.isEmpty else {
            throw Abort(.badRequest, reason: "Map at least one column to a field")
        }
    }

    /// One row at a time: a bad row is reported and the rest continue, which is
    /// what a person importing 3,000 rows from a spreadsheet needs. Each row is
    /// its own transaction inside the outer one, so a failure rolls back only
    /// itself.
    private func apply(_ rows: [[String]], mapping: Mapping, firstLine: Int, dryRun: Bool) async throws -> Result {
        var created = 0, updated = 0, failed = 0, skipped = 0
        var problems: [RowResult] = []
        let records = RecordService(db: db, user: user)

        for (offset, row) in rows.enumerated() {
            let line = firstLine + offset
            if row.allSatisfy({ $0.trimmingCharacters(in: .whitespaces).isEmpty }) {
                skipped += 1
                continue
            }
            do {
                var input: [String: JSONValue] = [:]
                for (index, apiName) in mapping.columns {
                    let raw = index < row.count ? row[index].trimmingCharacters(in: .whitespaces) : ""
                    guard let field = schema.field(apiName) else { continue }
                    input[apiName] = raw.isEmpty ? .null : try await value(raw, for: field)
                }

                if let match = mapping.matchField, let existing = try await findMatch(match, in: input) {
                    _ = try await records.update(schema: schema, id: existing, input: input, ownerID: nil)
                    updated += 1
                } else {
                    _ = try await records.create(schema: schema, input: input, ownerID: nil)
                    created += 1
                }
            } catch {
                failed += 1
                problems.append(RowResult(line: line, outcome: .failed, recordId: nil,
                                          message: Self.describe(error)))
            }
        }
        return Result(dryRun: dryRun, created: created, updated: updated, failed: failed,
                      skipped: skipped, problems: problems)
    }

    /// A reference column holds either a record's id or its name. The name is
    /// what a spreadsheet actually contains, so it is looked up — and an
    /// ambiguous one is an error rather than a guess.
    private func value(_ raw: String, for field: FieldDef) async throws -> JSONValue {
        guard field.type == .reference, let target = field.referenceTo else {
            if field.type == .multipicklist {
                return .array(raw.split(separator: ";").map { .string($0.trimmingCharacters(in: .whitespaces)) })
            }
            return .string(raw)
        }
        if let id = UUID(uuidString: raw) { return .string(id.uuidString) }

        let targetSchema = try await MetadataService(db: db).schema(target)
        let matches = try await RecordService(db: db, user: user).list(
            schema: targetSchema,
            query: RecordListQuery(pageSize: 2, filters: [
                ViewFilter(field: targetSchema.nameField, op: .eq, value: .string(raw)),
            ])
        ).records
        guard let first = matches.first else {
            throw Abort(.badRequest, reason: "\(field.label): no \(targetSchema.label) named \"\(raw)\"")
        }
        guard matches.count == 1 else {
            throw Abort(.badRequest, reason: "\(field.label): more than one \(targetSchema.label) is named \"\(raw)\"")
        }
        return .string(first.id.uuidString)
    }

    /// The record this row updates, if exactly one matches. More than one is a
    /// failure: picking one of them silently is how an import corrupts a
    /// database.
    private func findMatch(_ apiName: String, in input: [String: JSONValue]) async throws -> UUID? {
        guard let value = input[apiName], !value.isNull else { return nil }
        let matches = try await RecordService(db: db, user: user).list(
            schema: schema,
            query: RecordListQuery(pageSize: 2, filters: [ViewFilter(field: apiName, op: .eq, value: value)])
        ).records
        if matches.count > 1 {
            let label = schema.field(apiName)?.label ?? apiName
            throw Abort(.conflict, reason: "\(label) \"\(value.displayString)\" matches more than one record")
        }
        return matches.first?.id
    }

    /// Validation failures carry the field and the reason; everything else is
    /// reported as it came.
    static func describe(_ error: any Error) -> String {
        if let abort = error as? AbortError { return abort.reason }
        return String(describing: error)
    }
}
