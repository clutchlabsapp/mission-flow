import Fluent
import Vapor

/// The recycle bin: what has been deleted, and putting it back or finishing it.
/// Administrators only — a deleted record is visible to nobody else, and this
/// screen shows every object at once.
struct AdminRecycleBinController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let bin = routes.grouped("recycle-bin")
        bin.get(use: index)
        bin.post(":id", "restore", use: restore)
        bin.delete(":id", use: purge)
    }

    func index(req: Request) async throws -> RecycleBin.Page {
        let ctx = try req.requireAuth()
        let page = max((try? req.query.get(Int.self, at: "page")) ?? 1, 1)
        let pageSize = min(max((try? req.query.get(Int.self, at: "pageSize")) ?? 50, 1), 200)
        let object = try? req.query.get(String.self, at: "object")
        return try await RecycleBin(db: req.db, user: ctx)
            .list(objectApiName: object?.isEmpty == false ? object : nil, page: page, pageSize: pageSize)
    }

    struct Result: Content {
        let records: Int
    }

    func restore(req: Request) async throws -> Result {
        let ctx = try req.requireAuth()
        let id = try req.parameters.require("id", as: UUID.self)
        let count = try await req.db.transaction { transaction in
            try await RecycleBin(db: transaction, user: ctx).restore(batch: id)
        }
        await req.audit(AuditAction.recordRestored, target: "record", targetID: id.uuidString,
                        detail: ["records": .number(Double(count))])
        return Result(records: count)
    }

    func purge(req: Request) async throws -> Result {
        let ctx = try req.requireAuth()
        let id = try req.parameters.require("id", as: UUID.self)
        let count = try await req.db.transaction { transaction in
            try await RecycleBin(db: transaction, user: ctx).purge(batch: id)
        }
        // Worth recording precisely: this is the one delete nothing can undo.
        await req.audit(AuditAction.recordPurged, target: "record", targetID: id.uuidString,
                        detail: ["records": .number(Double(count))])
        return Result(records: count)
    }
}
