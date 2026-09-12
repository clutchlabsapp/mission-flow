import Fluent
import Vapor

/// Reading the administrative and security audit trail.
struct AdminAuditController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let audit = routes.grouped("audit")
        audit.get(use: index)
        audit.get("actions", use: actions)
    }

    struct AuditEntryDTO: Content {
        let id: Int
        let at: Date
        let action: String
        let actorId: UUID?
        let actorEmail: String?
        let actorName: String?
        let targetType: String?
        let targetId: String?
        let detail: [String: JSONValue]
        let ip: String?
    }

    struct AuditPage: Content {
        let entries: [AuditEntryDTO]
        let total: Int
        let page: Int
        let pageSize: Int
    }

    func index(req: Request) async throws -> AuditPage {
        let page = max((try? req.query.get(Int.self, at: "page")) ?? 1, 1)
        let pageSize = min(max((try? req.query.get(Int.self, at: "pageSize")) ?? 50, 1), 200)

        let query = AuditLogRow.query(on: req.db)
        if let action = try? req.query.get(String.self, at: "action"), !action.isEmpty {
            // A bare prefix filters a whole family: "user" matches user.created
            // and user.updated alike.
            if action.contains(".") {
                query.filter(\.$action == action)
            } else {
                query.filter(\.$action >= action + ".").filter(\.$action < action + "/")
            }
        }
        if let actor = try? req.query.get(UUID.self, at: "actorId") {
            query.filter(\.$actorID == actor)
        }
        if let search = try? req.query.get(String.self, at: "search"), !search.isEmpty {
            query.group(.or) { either in
                either.filter(\.$actorEmail ~~ search)
                either.filter(\.$targetID == search)
            }
        }

        let total = try await query.copy().count()
        let rows = try await query
            .sort(\.$id, .descending)
            .range((page - 1) * pageSize ..< page * pageSize)
            .all()

        let names = try await names(for: rows.compactMap(\.actorID), on: req.db)
        let entries = rows.map { row in
            AuditEntryDTO(
                id: row.id ?? 0,
                at: row.at,
                action: row.action,
                actorId: row.actorID,
                actorEmail: row.actorEmail,
                actorName: row.actorID.flatMap { names[$0] },
                targetType: row.targetType,
                targetId: row.targetID,
                detail: row.detail,
                ip: row.ip
            )
        }
        return AuditPage(entries: entries, total: total, page: page, pageSize: pageSize)
    }

    /// The actions actually present, so the filter offers only what this org has
    /// done rather than every action the code can write.
    func actions(req: Request) async throws -> [String] {
        try await AuditLogRow.query(on: req.db)
            .unique()
            .all(\.$action)
            .sorted()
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
