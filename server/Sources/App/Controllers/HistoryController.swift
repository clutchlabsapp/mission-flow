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
        /// Human-readable stand-ins where the stored value is an id — an owner
        /// change reads as two names, not two UUIDs.
        let oldLabel: String?
        let newLabel: String?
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

        // Owner changes store user ids; resolve them in the same round trip as
        // the actors so the trail reads as names throughout.
        let ownerIDs = rows
            .filter { $0.changeType == "ownerChanged" }
            .flatMap { [$0.oldValue, $0.newValue] }
            .compactMap { $0?.stringValue }
            .compactMap(UUID.init(uuidString:))
        let userNames = try await names(for: rows.compactMap(\.actorID) + ownerIDs, on: req.db)

        let entries = rows.map { row in
            HistoryEntryDTO(
                id: row.id ?? 0,
                changedAt: row.changedAt,
                changeType: row.changeType,
                field: row.fieldApiName,
                fieldLabel: row.fieldApiName.flatMap { schema.field($0)?.label },
                oldValue: readable(row.oldValue, field: row.fieldApiName, schema: schema, ctx: ctx),
                newValue: readable(row.newValue, field: row.fieldApiName, schema: schema, ctx: ctx),
                oldLabel: userLabel(row.oldValue, changeType: row.changeType, names: userNames),
                newLabel: userLabel(row.newValue, changeType: row.changeType, names: userNames),
                actorId: row.actorID,
                actorName: row.actorID.flatMap { userNames[$0] }
            )
        }

        return HistoryPage(entries: entries, total: total, page: page, pageSize: pageSize)
    }

    /// Snapshots on `created` and `deleted` carry every tracked field, so hidden
    /// ones are stripped out of them the same way they are from a record read,
    /// and the rest are keyed by label — this is a screen people read. The
    /// per-field rows are already excluded by the query above.
    ///
    /// Encrypted fields are stored encrypted here too, and opened on the way out.
    private func readable(_ value: JSONValue?, field: String?, schema: ObjectSchema, ctx: AuthContext) -> JSONValue? {
        let cipher = FieldCipher.shared
        guard let value, case .object(let fields) = value else {
            guard let value, let field else { return value }
            return cipher.open(value, object: schema.apiName, field: field)
        }
        var result: [String: JSONValue] = [:]
        for (key, fieldValue) in fields {
            guard ctx.fieldAccess(object: schema.apiName, field: key) != .hidden else { continue }
            // A field since removed from the schema keeps its API name.
            result[schema.field(key)?.label ?? key] = cipher.open(fieldValue, object: schema.apiName, field: key)
        }
        return .object(result)
    }

    private func userLabel(_ value: JSONValue?, changeType: String, names: [UUID: String]) -> String? {
        guard changeType == "ownerChanged",
              let id = value?.stringValue.flatMap(UUID.init(uuidString:)) else { return nil }
        return names[id] ?? "Unknown user"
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
