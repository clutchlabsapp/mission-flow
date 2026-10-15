import Fluent
import SQLKit
import Vapor

/// What a delete left behind, and the two things an administrator can do with
/// it: put it back, or finish the job.
///
/// Records soft-delete — the row stays with `deleted_at` set, which is why
/// every query in the app carries `deleted_at IS NULL`. Until now nothing read
/// the other half of the table, so a mistaken delete was recoverable only by
/// someone with a database client.
struct RecycleBin {
    let db: any Database
    let user: AuthContext

    private var sql: any SQLDatabase {
        get throws {
            guard let sql = db as? SQLDatabase else {
                throw Abort(.internalServerError, reason: "SQL database required")
            }
            return sql
        }
    }

    struct Entry: Content {
        let id: UUID
        let objectApiName: String
        let objectLabel: String
        /// The record's name field, as it read when it was deleted.
        let name: String
        let deletedAt: Date?
        let deletedBy: UUID?
        let deletedByName: String?
        /// How many other records the same delete took with it.
        let alsoDeleted: Int
    }

    struct Page: Content {
        let entries: [Entry]
        let total: Int
        let page: Int
        let pageSize: Int
    }

    /// Lists deletes, not rows: one entry per record someone deleted, with a
    /// count of what went along. A cascaded child never appears on its own,
    /// because restoring it alone would put a membership back under a group
    /// that is still in the bin.
    func list(objectApiName: String?, page: Int, pageSize: Int) async throws -> Page {
        let schemas = try await MetadataService(db: db).allSchemas()
        let byName = Dictionary(uniqueKeysWithValues: schemas.map { ($0.apiName, $0) })

        var filter: SQLQueryString = "deleted_at IS NOT NULL AND delete_batch = id"
        if let objectApiName {
            filter = "\(filter) AND object_api_name = \(bind: objectApiName)"
        }

        let total = try await sql.raw("SELECT COUNT(*) AS c FROM records WHERE \(filter)")
            .first()?.decode(column: "c", as: Int.self) ?? 0

        let rows = try await sql.raw("""
            SELECT id, object_api_name, data, deleted_at, delete_batch,
                   (SELECT COUNT(*) FROM records AS kin
                     WHERE kin.delete_batch = records.delete_batch AND kin.id <> records.id) AS also,
                   (SELECT updated_by FROM records AS me WHERE me.id = records.id) AS deleted_by
              FROM records
             WHERE \(filter)
             ORDER BY deleted_at DESC
             LIMIT \(bind: pageSize) OFFSET \(bind: (page - 1) * pageSize)
            """).all()

        let actorIDs = rows.compactMap { (try? $0.decode(column: "deleted_by", as: UUID?.self)) ?? nil }
        let names = try await userNames(for: actorIDs)

        let entries = try rows.map { row -> Entry in
            let id = try row.decode(column: "id", as: UUID.self)
            let apiName = try row.decode(column: "object_api_name", as: String.self)
            let data = try row.decode(column: "data", as: [String: JSONValue].self)
            let schema = byName[apiName]
            let actor = (try? row.decode(column: "deleted_by", as: UUID?.self)) ?? nil
            return Entry(
                id: id,
                objectApiName: apiName,
                objectLabel: schema?.label ?? apiName,
                name: schema.map { Self.name(of: data, in: $0) } ?? "",
                deletedAt: (try? row.decode(column: "deleted_at", as: Date?.self)) ?? nil,
                deletedBy: actor,
                deletedByName: actor.flatMap { names[$0] },
                alsoDeleted: (try? row.decode(column: "also", as: Int.self)) ?? 0
            )
        }
        return Page(entries: entries, total: total, page: page, pageSize: pageSize)
    }

    /// What to call a deleted record.
    ///
    /// The name field is often a formula — a person's is `fullName` — and a
    /// formula computes from a live record, which this no longer is. So the
    /// stored fields are read instead: the same ones search covers when the
    /// name is calculated, joined in the order the object declares them.
    static func name(of data: [String: JSONValue], in schema: ObjectSchema) -> String {
        if let field = schema.field(schema.nameField), !field.isComputed {
            return (data[field.apiName] ?? .null).displayString
        }
        return schema.searchableFields
            .prefix(2)
            .map { (data[$0.apiName] ?? .null).displayString }
            .filter { !$0.isEmpty }
            .joined(separator: " ")
    }

    /// Puts a delete back — the record and everything that went with it.
    /// Returns how many rows came back.
    @discardableResult
    func restore(batch: UUID) async throws -> Int {
        let rows = try await deletedRows(in: batch)
        guard !rows.isEmpty else { throw Abort(.notFound, reason: "Nothing to restore") }

        let schemas = try await MetadataService(db: db).allSchemas()
        let byName = Dictionary(uniqueKeysWithValues: schemas.map { ($0.apiName, $0) })

        try await sql.raw("""
            UPDATE records SET deleted_at = NULL, delete_batch = NULL
             WHERE delete_batch = \(bind: batch)
            """).run()

        // The search index is built from live records only, so what came back
        // has to be put back into it.
        let index = SearchIndexService(db: db)
        for row in rows {
            guard let schema = byName[row.objectApiName] else { continue }
            try await index.record(id: row.id, schema: schema, data: row.data)
            try await ChangeLog(db: db, schema: schema).record(.created(
                objectApiName: row.objectApiName,
                recordID: row.id,
                actorID: user.userID,
                ownerID: row.ownerID,
                data: row.data
            ))
        }
        return rows.count
    }

    /// Deletes for good: the rows, their search entries, their comments and
    /// mentions, and the files that were attached to them and to nothing else.
    @discardableResult
    func purge(batch: UUID) async throws -> Int {
        let rows = try await deletedRows(in: batch)
        guard !rows.isEmpty else { throw Abort(.notFound, reason: "Nothing to purge") }

        let attachments = AttachmentService(db: db, user: user)
        let comments = CommentService(db: db, user: user)
        for row in rows {
            try await attachments.removeAll(objectApiName: row.objectApiName, recordID: row.id)
            try await comments.removeAll(objectApiName: row.objectApiName, recordID: row.id)
        }
        try await SearchIndexService(db: db).remove(ids: rows.map(\.id))
        try await sql.raw("DELETE FROM records WHERE delete_batch = \(bind: batch)").run()
        return rows.count
    }

    // MARK: - Reading the deleted half of the table

    struct DeletedRow {
        let id: UUID
        let objectApiName: String
        let data: [String: JSONValue]
        let ownerID: UUID?
    }

    /// Fluent hides soft-deleted rows, which is the point everywhere else and
    /// exactly wrong here, so these read through SQL.
    private func deletedRows(in batch: UUID) async throws -> [DeletedRow] {
        try await sql.raw("""
            SELECT id, object_api_name, data, owner_id FROM records
             WHERE delete_batch = \(bind: batch) AND deleted_at IS NOT NULL
            """).all().map { row in
            DeletedRow(
                id: try row.decode(column: "id", as: UUID.self),
                objectApiName: try row.decode(column: "object_api_name", as: String.self),
                data: try row.decode(column: "data", as: [String: JSONValue].self),
                ownerID: (try? row.decode(column: "owner_id", as: UUID?.self)) ?? nil
            )
        }
    }

    private func userNames(for ids: [UUID]) async throws -> [UUID: String] {
        guard !ids.isEmpty else { return [:] }
        let users = try await User.query(on: db).filter(\.$id ~~ Array(Set(ids))).all()
        return Dictionary(uniqueKeysWithValues: users.compactMap { user in
            (try? user.requireID()).map { ($0, user.name) }
        })
    }
}
