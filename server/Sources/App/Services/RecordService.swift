import Fluent
import SQLKit
import Vapor

struct RecordRef: Content {
    var id: UUID
    var label: String
}

struct RecordDTO: Content {
    var id: UUID
    var objectApiName: String
    var data: [String: JSONValue]
    /// Display labels for lookup fields, keyed by field apiName.
    var references: [String: RecordRef]
    var ownerId: UUID?
    var ownerName: String?
    var createdAt: Date?
    var updatedAt: Date?
    var canEdit: Bool
    var canDelete: Bool
}

struct RecordPage: Content {
    var records: [RecordDTO]
    var total: Int
    var page: Int
    var pageSize: Int
}

struct RecordListQuery: Content {
    var page: Int?
    var pageSize: Int?
    var search: String?
    var sortField: String?
    var sortDirection: SortDirection?
    var filters: [ViewFilter]?
    var filterLogic: String?
}

/// Reads and writes records of any metadata-defined object.
struct RecordService {
    let db: Database
    let user: AuthContext

    private var sql: SQLDatabase {
        get throws {
            guard let sql = db as? SQLDatabase else {
                throw Abort(.internalServerError, reason: "SQL database required")
            }
            return sql
        }
    }

    // MARK: - Access control

    func requireRead(_ schema: ObjectSchema) throws {
        guard user.object(schema.apiName).read else {
            throw Abort(.forbidden, reason: "You do not have access to \(schema.labelPlural)")
        }
    }

    func canEdit(_ schema: ObjectSchema, ownerID: UUID?) -> Bool {
        let perm = user.object(schema.apiName)
        guard perm.edit else { return false }
        if perm.modifyAll { return true }
        if ownerID == user.userID { return true }
        return schema.sharingModel == .publicReadWrite
    }

    func canDelete(_ schema: ObjectSchema, ownerID: UUID?) -> Bool {
        let perm = user.object(schema.apiName)
        guard perm.delete else { return false }
        return perm.modifyAll || ownerID == user.userID
    }

    /// Row-level visibility, expressed in SQL so paging stays correct.
    private func sharingClause(_ schema: ObjectSchema) -> SQLQueryString? {
        let perm = user.object(schema.apiName)
        if user.isAdmin || perm.viewAll || perm.modifyAll { return nil }
        if schema.sharingModel == .privateAccess {
            return "owner_id = \(bind: user.userID)"
        }
        return nil
    }

    // MARK: - Field-level security

    func visibleData(_ schema: ObjectSchema, _ data: [String: JSONValue]) -> [String: JSONValue] {
        var result: [String: JSONValue] = [:]
        for field in schema.fields {
            guard user.fieldAccess(object: schema.apiName, field: field.apiName) != .hidden else { continue }
            result[field.apiName] = data[field.apiName] ?? .null
        }
        return result
    }

    private func writableInput(_ schema: ObjectSchema, _ input: [String: JSONValue]) -> [String: JSONValue] {
        input.filter { key, _ in
            user.fieldAccess(object: schema.apiName, field: key) == .edit
        }
    }

    /// Runs a write and the logs that describe it in one transaction, and
    /// checks the promise the event feed depends on: a consumer only starts
    /// reading an event once it is older than `EventVisibility.lagSeconds`, so
    /// a transaction that takes longer than that between logging a change and
    /// committing it can have its event stepped over and never delivered.
    ///
    /// Nothing here can prevent that — the ids are handed out at insert and the
    /// order they commit in is the database's business — but a write that
    /// outruns the window is exactly what an operator needs told, because the
    /// remedy is theirs: raise the window above the slowest write.
    private func writing<T: Sendable>(
        _ what: @autoclosure () -> String,
        _ body: @escaping @Sendable (any Database) async throws -> T
    ) async throws -> T {
        let started = Date()
        let result = try await db.transaction { try await body($0) }
        let elapsed = Date().timeIntervalSince(started)
        if elapsed > EventVisibility.lagSeconds {
            db.logger.warning("""
                A \(what()) took \(String(format: "%.1f", elapsed))s, longer than the \
                \(String(format: "%.0f", EventVisibility.lagSeconds))s event lag window: its events may not \
                reach a consumer that polled during the write. Raise EVENT_LAG_SECONDS above the slowest write.
                """)
        }
        return result
    }

    // MARK: - Read

    /// Everything that narrows a query — the object, sharing, the view's own
    /// filters and the search box. Rows and summaries are the same question
    /// asked two ways, so they build this once.
    private func whereClause(schema: ObjectSchema, query: RecordListQuery,
                             builder: RecordQuery) throws -> SQLQueryString {
        var conditions: [SQLQueryString] = []
        if let sharing = sharingClause(schema) { conditions.append(sharing) }
        if let combined = try FilterLogic.combine(
            try (query.filters ?? []).map { try builder.clause(for: $0) },
            logic: query.filterLogic
        ) {
            conditions.append(combined)
        }
        if let search = query.search, !search.isEmpty {
            conditions.append(builder.searchClause(term: search))
        }

        var whereSQL: SQLQueryString = "object_api_name = \(bind: schema.apiName) AND deleted_at IS NULL"
        for condition in conditions {
            whereSQL = "\(whereSQL) AND (\(condition))"
        }
        return whereSQL
    }

    func list(schema: ObjectSchema, query: RecordListQuery) async throws -> RecordPage {
        try requireRead(schema)
        let page = max(query.page ?? 1, 1)
        let pageSize = min(max(query.pageSize ?? 50, 1), 500)
        let builder = RecordQuery(schema: schema, dialect: RecordDialect(try sql))
        let whereSQL = try whereClause(schema: schema, query: query, builder: builder)

        let sorts: [ViewSort] = {
            if let field = query.sortField {
                return [ViewSort(field: field, direction: query.sortDirection ?? .asc)]
            }
            return [ViewSort(field: "updatedAt", direction: .desc)]
        }()
        let orderSQL = try builder.orderBy(sorts) ?? "updated_at DESC"

        let offset = (page - 1) * pageSize
        let rows = try await sql.raw("""
            SELECT id, data, owner_id, created_at, updated_at
            FROM records WHERE \(whereSQL)
            ORDER BY \(orderSQL)
            LIMIT \(bind: pageSize) OFFSET \(bind: offset)
            """).all()

        let countRow = try await sql.raw("SELECT COUNT(*) AS total FROM records WHERE \(whereSQL)").first()
        let total = (try? countRow?.decode(column: "total", as: Int.self)) ?? rows.count

        let decoded: [(id: UUID, data: [String: JSONValue])] = try rows.map {
            (try $0.decode(column: "id", as: UUID.self),
             FieldCipher.shared.open(try $0.decode(column: "data", as: [String: JSONValue].self), schema: schema))
        }
        let related = try await RelatedValueResolver(db: db, user: user)
            .resolve(paths: FormulaSupport.relationshipPaths(schema: schema), schema: schema, records: decoded)

        var records = try rows.enumerated().map { index, row in
            try dto(row: row, data: decoded[index].data, schema: schema, related: related[decoded[index].id] ?? [:])
        }
        records = try await withOwnerNames(records)
        records = try await withReferences(records, schema: schema)
        return RecordPage(records: records, total: total, page: page, pageSize: pageSize)
    }

    /// The matching record count without reading the records, for a view that
    /// shows only its groups.
    func count(schema: ObjectSchema, query: RecordListQuery) async throws -> RecordPage {
        try requireRead(schema)
        let builder = RecordQuery(schema: schema, dialect: RecordDialect(try sql))
        let whereSQL = try whereClause(schema: schema, query: query, builder: builder)
        let row = try await sql.raw("SELECT COUNT(*) AS total FROM records WHERE \(whereSQL)").first()
        let total = (try? row?.decode(column: "total", as: Int.self)) ?? 0
        return RecordPage(records: [], total: total, page: 1, pageSize: query.pageSize ?? 0)
    }

    /// Runs a view: its rows, its groups, or both. A view that shows only its
    /// groups never reads a record.
    func run(schema: ObjectSchema, query: RecordListQuery,
             definition: ViewDef) async throws -> (page: RecordPage, summary: ViewSummaryResult?) {
        let wantsRows = !definition.isSummarized || definition.showRows
        var page = wantsRows
            ? try await list(schema: schema, query: query)
            : try await count(schema: schema, query: query)
        try await RelatedColumns.fill(&page.records, definition: definition, schema: schema, db: db, user: user)
        guard definition.isSummarized else { return (page, nil) }

        var summary = try await summarize(schema: schema, query: query, definition: definition)
        if definition.showRows {
            summary.groups = ViewSummarizer.bucket(page.records, into: summary.groups,
                                                   definition: definition, schema: schema)
        }
        return (page, summary)
    }

    func summarize(schema: ObjectSchema, query: RecordListQuery, definition: ViewDef) async throws -> ViewSummaryResult {
        try requireRead(schema)
        let builder = RecordQuery(schema: schema, dialect: RecordDialect(try sql))
        let whereSQL = try whereClause(schema: schema, query: query, builder: builder)
        return try await summarizer(schema: schema).run(definition: definition, where: whereSQL, on: try sql)
    }

    /// Checked before a view is saved, so a definition that cannot be grouped
    /// is refused at the point someone writes it rather than when it runs.
    func validateSummary(schema: ObjectSchema, definition: ViewDef) throws {
        try summarizer(schema: schema).validate(definition)
    }

    private func summarizer(schema: ObjectSchema) throws -> ViewSummarizer {
        ViewSummarizer(schema: schema, user: user,
                       builder: RecordQuery(schema: schema, dialect: RecordDialect(try sql)))
    }

    func get(schema: ObjectSchema, id: UUID) async throws -> RecordDTO {
        try requireRead(schema)
        guard let row = try await RecordRow.query(on: db)
            .filter(\.$id == id)
            .filter(\.$objectApiName == schema.apiName)
            .first() else {
            throw Abort(.notFound, reason: "Record not found")
        }
        guard visible(schema, ownerID: row.$owner.id) else {
            throw Abort(.forbidden, reason: "You do not have access to this record")
        }
        let dto = try makeDTO(row, schema: schema, related: try await relatedValues(for: row, schema: schema))
        let resolved = try await withReferences(try await withOwnerNames([dto]), schema: schema)
        return resolved.first ?? dto
    }

    func visible(_ schema: ObjectSchema, ownerID: UUID?) -> Bool {
        let perm = user.object(schema.apiName)
        if user.isAdmin || perm.viewAll || perm.modifyAll { return true }
        if schema.sharingModel == .privateAccess { return ownerID == user.userID }
        return true
    }

    // MARK: - Write

    func create(schema: ObjectSchema, input: [String: JSONValue], ownerID: UUID?) async throws -> RecordDTO {
        guard user.object(schema.apiName).create else {
            throw Abort(.forbidden, reason: "You cannot create \(schema.labelPlural)")
        }
        let validator = ValidationService(db: db, schema: schema)
        var values = try await validator.validate(
            input: writableInput(schema, input),
            existing: nil,
            recordID: nil,
            user: user
        )
        values = try await applyAutoNumbers(schema: schema, values: values)

        let owner = (user.isAdmin ? ownerID : nil) ?? user.userID
        let stored = values
        let row = RecordRow(objectApiName: schema.apiName, data: try FieldCipher.shared.seal(stored, schema: schema),
                            ownerID: owner, createdBy: user.userID)
        // The record, its search entry and its logs go in together: a rolled
        // back save must not leave a search hit or an event behind.
        try await writing("create on \(schema.apiName)") { transaction in
            try await row.save(on: transaction)
            try await SearchIndexService(db: transaction).record(id: try row.requireID(), schema: schema, data: stored)
            try await ChangeLog(db: transaction, schema: schema).record(.created(
                objectApiName: schema.apiName,
                recordID: try row.requireID(),
                actorID: user.userID,
                ownerID: row.$owner.id,
                data: stored
            ))
        }
        let related = try await relatedValues(for: row, schema: schema)
        return try await withReferences([try makeDTO(row, schema: schema, related: related)], schema: schema)[0]
    }

    func update(schema: ObjectSchema, id: UUID, input: [String: JSONValue], ownerID: UUID?) async throws -> RecordDTO {
        guard let row = try await RecordRow.query(on: db)
            .filter(\.$id == id)
            .filter(\.$objectApiName == schema.apiName)
            .first() else {
            throw Abort(.notFound, reason: "Record not found")
        }
        guard canEdit(schema, ownerID: row.$owner.id) else {
            throw Abort(.forbidden, reason: "You cannot edit this record")
        }
        let validator = ValidationService(db: db, schema: schema)
        let before = FieldCipher.shared.open(row.data, schema: schema)
        let priorOwnerID = row.$owner.id
        let after = try await validator.validate(
            input: writableInput(schema, input),
            existing: before,
            recordID: id,
            user: user
        )
        row.data = try FieldCipher.shared.seal(after, schema: schema)
        if let ownerID, user.isAdmin || user.object(schema.apiName).modifyAll {
            row.$owner.id = ownerID
        }
        row.updatedBy = user.userID
        try await writing("save on \(schema.apiName)") { transaction in
            try await row.save(on: transaction)
            try await SearchIndexService(db: transaction).record(id: id, schema: schema, data: after)
            try await ChangeLog(db: transaction, schema: schema).record(RecordChange.updated(
                objectApiName: schema.apiName,
                recordID: id,
                actorID: user.userID,
                ownerID: row.$owner.id,
                priorOwnerID: priorOwnerID,
                before: before,
                after: after
            ))
        }
        let related = try await relatedValues(for: row, schema: schema)
        return try await withReferences([try makeDTO(row, schema: schema, related: related)], schema: schema)[0]
    }

    func delete(schema: ObjectSchema, id: UUID) async throws {
        guard let row = try await RecordRow.query(on: db)
            .filter(\.$id == id)
            .filter(\.$objectApiName == schema.apiName)
            .first() else {
            throw Abort(.notFound, reason: "Record not found")
        }
        guard canDelete(schema, ownerID: row.$owner.id) else {
            throw Abort(.forbidden, reason: "You cannot delete this record")
        }
        // One transaction, so a `restrict` further down the tree rolls back the
        // cascades and lookup clears made before it.
        let data = row.data
        let ownerID = row.$owner.id
        // The batch is this record's own id, so the recycle bin can tell the
        // record someone deleted from the children that went with it.
        let batch = id
        try await writing("delete on \(schema.apiName)") { transaction in
            let scoped = RecordService(db: transaction, user: self.user)
            try await scoped.cascade(from: schema, id: id, batch: batch)
            try await scoped.stamp(batch: batch, on: id, using: transaction)
            try await RecordRow.query(on: transaction).filter(\.$id == id).delete()
            try await SearchIndexService(db: transaction).remove(ids: [id])
            // Attached files stay where they are: the record can come back, and
            // a deleted record is invisible, so its files are unreadable until
            // it does. Purging the record from the recycle bin is what frees
            // the bytes.
            try await ChangeLog(db: transaction, schema: schema).record(.deleted(
                objectApiName: schema.apiName,
                recordID: id,
                actorID: user.userID,
                ownerID: ownerID,
                data: data
            ))
        }
    }

    /// Marks a row as part of one delete, so restoring undoes that delete whole.
    func stamp(batch: UUID, on id: UUID, using database: any Database) async throws {
        try await RecordRow.query(on: database)
            .filter(\.$id == id)
            .set(\.$deleteBatch, to: batch)
            .update()
    }

    /// Applies each child object's delete constraint before removing the parent.
    /// Every record this touches emits its own change, so an integration sees the
    /// cascade rather than silently losing track of the children.
    func cascade(from schema: ObjectSchema, id: UUID, batch: UUID) async throws {
        let all = try await MetadataService(db: db).allSchemas()
        for child in all {
            let log = ChangeLog(db: db, schema: child)
            for field in child.referenceFields where field.referenceTo == schema.apiName {
                let children = try await sql.raw("""
                    SELECT id, data, owner_id FROM records
                    WHERE object_api_name = \(bind: child.apiName)
                      AND deleted_at IS NULL
                      AND \(try RecordDialect(try sql).text(field.apiName)) = \(bind: id.uuidString)
                    """).all()
                guard !children.isEmpty else { continue }
                switch field.deleteConstraint ?? .setNull {
                case .restrict:
                    throw Abort(.conflict, reason: "Cannot delete: \(children.count) \(child.labelPlural) still reference this record")
                case .cascade:
                    for childRow in children {
                        let childID = try childRow.decode(column: "id", as: UUID.self)
                        let childData = try childRow.decode(column: "data", as: [String: JSONValue].self)
                        let childOwner = (try? childRow.decode(column: "owner_id", as: UUID?.self)) ?? nil
                        try await cascade(from: child, id: childID, batch: batch)
                        try await stamp(batch: batch, on: childID, using: db)
                        try await RecordRow.query(on: db).filter(\.$id == childID).delete()
                        try await SearchIndexService(db: db).remove(ids: [childID])
                        try await log.record(.deleted(
                            objectApiName: child.apiName,
                            recordID: childID,
                            actorID: user.userID,
                            ownerID: childOwner,
                            data: childData
                        ))
                    }
                case .setNull:
                    // Scoped to live rows so an already-deleted child is left
                    // alone. deleted_at also lets the lookup's partial index
                    // apply: without it this is a sequential scan.
                    let dialect = RecordDialect(try sql)
                    try await sql.raw("""
                        UPDATE records SET data = \(try dialect.withoutKey(field.apiName))
                        WHERE object_api_name = \(bind: child.apiName)
                          AND deleted_at IS NULL
                          AND \(try dialect.text(field.apiName)) = \(bind: id.uuidString)
                        """).run()
                    for childRow in children {
                        let childID = try childRow.decode(column: "id", as: UUID.self)
                        let before = try childRow.decode(column: "data", as: [String: JSONValue].self)
                        let childOwner = (try? childRow.decode(column: "owner_id", as: UUID?.self)) ?? nil
                        var after = before
                        after.removeValue(forKey: field.apiName)
                        try await log.record(RecordChange.updated(
                            objectApiName: child.apiName,
                            recordID: childID,
                            actorID: user.userID,
                            ownerID: childOwner,
                            priorOwnerID: childOwner,
                            before: before,
                            after: after
                        ))
                    }
                }
            }
        }
    }

    /// Numbers come from a counter row per object and field, so they never
    /// repeat after a delete and cost one row update rather than a scan.
    private func applyAutoNumbers(schema: ObjectSchema, values: [String: JSONValue]) async throws -> [String: JSONValue] {
        var result = values
        for field in schema.fields where field.type == .autoNumber {
            let next = try await RecordCounter.next(
                object: schema.apiName, field: field.apiName, schema: schema, db: db
            )
            let format = field.defaultValue?.displayString ?? "{0}"
            result[field.apiName] = .string(format.replacingOccurrences(of: "{0}", with: String(next)))
        }
        return result
    }

    /// Relationship values for one record, for formulas that read through lookups.
    private func relatedValues(for row: RecordRow, schema: ObjectSchema) async throws -> [String: JSONValue] {
        let paths = FormulaSupport.relationshipPaths(schema: schema)
        guard !paths.isEmpty, let id = row.id else { return [:] }
        let resolved = try await RelatedValueResolver(db: db, user: user)
            .resolve(paths: paths, schema: schema,
                     records: [(id: id, data: FieldCipher.shared.open(row.data, schema: schema))])
        return resolved[id] ?? [:]
    }

    // MARK: - DTO mapping

    private func dto(row: SQLRow, data: [String: JSONValue], schema: ObjectSchema,
                     related: [String: JSONValue]) throws -> RecordDTO {
        let id = try row.decode(column: "id", as: UUID.self)
        let ownerID = try? row.decode(column: "owner_id", as: UUID?.self)
        return RecordDTO(
            id: id,
            objectApiName: schema.apiName,
            data: visibleData(schema, FormulaSupport.computed(schema: schema, values: data, user: user, related: related)),
            references: [:],
            ownerId: ownerID ?? nil,
            ownerName: nil,
            createdAt: try? row.decode(column: "created_at", as: Date?.self),
            updatedAt: try? row.decode(column: "updated_at", as: Date?.self),
            canEdit: canEdit(schema, ownerID: ownerID ?? nil),
            canDelete: canDelete(schema, ownerID: ownerID ?? nil)
        )
    }

    private func makeDTO(_ row: RecordRow, schema: ObjectSchema, related: [String: JSONValue]) throws -> RecordDTO {
        RecordDTO(
            id: try row.requireID(),
            objectApiName: schema.apiName,
            data: visibleData(schema, FormulaSupport.computed(
                schema: schema, values: FieldCipher.shared.open(row.data, schema: schema), user: user, related: related)),
            references: [:],
            ownerId: row.$owner.id,
            ownerName: nil,
            createdAt: row.createdAt,
            updatedAt: row.updatedAt,
            canEdit: canEdit(schema, ownerID: row.$owner.id),
            canDelete: canDelete(schema, ownerID: row.$owner.id)
        )
    }

    /// One extra query resolves every owner name for a page of records.
    private func withOwnerNames(_ records: [RecordDTO]) async throws -> [RecordDTO] {
        let ids = Set(records.compactMap(\.ownerId))
        guard !ids.isEmpty else { return records }
        let owners = try await User.query(on: db).filter(\.$id ~~ Array(ids)).all()
        let names = Dictionary(uniqueKeysWithValues: owners.map { ($0.id!, $0.name) })
        return records.map { record in
            var copy = record
            copy.ownerName = record.ownerId.flatMap { names[$0] }
            return copy
        }
    }

    /// Resolves lookup values to display labels: one query per referenced
    /// object for the whole page, not one per record.
    func withReferences(_ records: [RecordDTO], schema: ObjectSchema) async throws -> [RecordDTO] {
        let lookups = schema.referenceFields.filter {
            user.fieldAccess(object: schema.apiName, field: $0.apiName) != .hidden
        }
        guard !lookups.isEmpty, !records.isEmpty else { return records }

        var idsByObject: [String: Set<UUID>] = [:]
        for field in lookups {
            guard let target = field.referenceTo else { continue }
            for record in records {
                if let id = (record.data[field.apiName] ?? .null).stringValue.flatMap(UUID.init(uuidString:)) {
                    idsByObject[target, default: []].insert(id)
                }
            }
        }

        var labels: [UUID: String] = [:]
        // One metadata read for the page rather than one per referenced object.
        let schemas = try await MetadataService(db: db).allSchemas()
            .reduce(into: [String: ObjectSchema]()) { $0[$1.apiName] = $1 }
        for (objectApiName, ids) in idsByObject {
            guard let targetSchema = schemas[objectApiName] else { continue }
            let rows = try await RecordRow.query(on: db).filter(\.$id ~~ Array(ids)).all()
            let targetPaths = FormulaSupport.relationshipPaths(schema: targetSchema)
            let targetRelated = try await RelatedValueResolver(db: db, user: user).resolve(
                paths: targetPaths,
                schema: targetSchema,
                records: rows.compactMap { row in
                    row.id.map { (id: $0, data: FieldCipher.shared.open(row.data, schema: targetSchema)) }
                }
            )
            for row in rows {
                let id = try row.requireID()
                let computed = FormulaSupport.computed(
                    schema: targetSchema, values: FieldCipher.shared.open(row.data, schema: targetSchema),
                    user: user, related: targetRelated[id] ?? [:]
                )
                labels[id] = (computed[targetSchema.nameField] ?? .null).displayString
            }
        }

        return records.map { record in
            var copy = record
            for field in lookups {
                guard let id = (record.data[field.apiName] ?? .null).stringValue.flatMap(UUID.init(uuidString:)) else { continue }
                copy.references[field.apiName] = RecordRef(id: id, label: labels[id] ?? id.uuidString)
            }
            return copy
        }
    }
}
