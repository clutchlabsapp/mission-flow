import Fluent
import Vapor

/// The audit trail for one record: what changed, when, and who did it.
struct HistoryController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        routes.get("records", ":object", ":id", "history", use: history)
    }

    struct HistoryEntryDTO: Content {
        let id: Int
        let changedAt: Date
        let changeType: String
        /// Nil on `created`, `deleted` and `ownerChanged`.
        let field: String?
        let fieldLabel: String?
        let oldValue: JSONValue?
        let newValue: JSONValue?
        let actorId: UUID?
        let actorName: String?
    }

    struct HistoryPage: Content {
        let entries: [HistoryEntryDTO]
        let total: Int
        let page: Int
        let pageSize: Int
    }

    func history(req: Request) async throws -> HistoryPage {
        let ctx = try req.requireAuth()
        let apiName = try req.parameters.require("object")
        let id = try req.parameters.require("id", as: UUID.self)
        let schema = try await req.metadata.schema(apiName)

        // Seeing a record's history requires being able to see the record, so
        // this goes through the same read path rather than reimplementing it.
        let service = RecordService(db: req.db, user: ctx)
        _ = try await service.get(schema: schema, id: id)

        let page = max((try? req.query.get(Int.self, at: "page")) ?? 1, 1)
        let pageSize = min(max((try? req.query.get(Int.self, at: "pageSize")) ?? 50, 1), 200)

        let query = FieldHistoryRow.query(on: req.db)
            .filter(\.$recordID == id)
            .filter(\.$objectApiName == apiName)

        // Hidden fields are excluded in SQL rather than after paging, so the
        // total and the page agree. Snapshot rows carry no field and stay.
        let hidden = schema.fields
            .filter { ctx.fieldAccess(object: apiName, field: $0.apiName) == .hidden }
            .map(\.apiName)
        if !hidden.isEmpty {
            query.group(.or) { either in
                either.filter(\.$fieldApiName == nil)
                either.filter(\.$fieldApiName !~ hidden)
            }
        }

        let total = try await query.copy().count()
        let rows = try await query
            .sort(\.$id, .descending)
            .range((page - 1) * pageSize ..< page * pageSize)
            .all()

        let actorNames = try await names(for: rows.compactMap(\.actorID), on: req.db)

        let entries = rows.map { row in
            HistoryEntryDTO(
                id: row.id ?? 0,
                changedAt: row.changedAt,
                changeType: row.changeType,
                field: row.fieldApiName,
                fieldLabel: row.fieldApiName.flatMap { schema.field($0)?.label },
                oldValue: redact(row.oldValue, apiName: apiName, ctx: ctx),
                newValue: redact(row.newValue, apiName: apiName, ctx: ctx),
                actorId: row.actorID,
                actorName: row.actorID.flatMap { actorNames[$0] }
            )
        }

        return HistoryPage(entries: entries, total: total, page: page, pageSize: pageSize)
    }

    /// Snapshots on `created` and `deleted` carry every tracked field, so hidden
    /// ones are stripped out of them the same way they are from a record read.
    /// The per-field rows are already excluded by the query above.
    private func redact(_ value: JSONValue?, apiName: String, ctx: AuthContext) -> JSONValue? {
        guard let value, case .object(let fields) = value else { return value }
        return .object(fields.filter { key, _ in
            ctx.fieldAccess(object: apiName, field: key) != .hidden
        })
    }

    private func names(for ids: [UUID], on db: Database) async throws -> [UUID: String] {
        let unique = Set(ids)
        guard !unique.isEmpty else { return [:] }
        let users = try await User.query(on: db).filter(\.$id ~~ Array(unique)).all()
        return Dictionary(uniqueKeysWithValues: users.compactMap { user in
            user.id.map { ($0, user.name) }
        })
    }
}
