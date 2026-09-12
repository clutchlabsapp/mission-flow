import Fluent
import SQLKit
import Vapor

/// The change feed. Integrations poll it with a cursor — the id of the last
/// event they processed — rather than registering a webhook per automation.
///
/// Everything here is filtered by the caller's profile, exactly as the record
/// API is: an event never reveals an object, a row, or a field the caller could
/// not read directly.
struct EventController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let events = routes.grouped("events")
        events.get(use: list)
        events.get("cursor", use: cursor)
    }

    struct EventDTO: Content {
        let id: Int
        let occurredAt: Date
        let object: String
        let type: String
        let recordId: UUID
        let actorId: UUID?
        let data: [String: JSONValue]
        /// Previous values of the fields that changed. Present on updates only.
        let prior: [String: JSONValue]?
    }

    struct EventPage: Content {
        let events: [EventDTO]
        /// Pass back as `after` on the next poll. Unchanged when nothing arrived.
        let cursor: Int
        let hasMore: Bool
    }

    struct CursorResponse: Content {
        let cursor: Int
    }

    /// Events become readable only once they are older than the lag window. A
    /// sequence hands out ids in request order but transactions commit out of
    /// order, so without this a consumer could step over an event that had not
    /// landed yet and never see it again.
    private var lagSeconds: Double {
        Double(Environment.get("EVENT_LAG_SECONDS") ?? "5") ?? 5
    }

    /// The cutoff is computed here rather than with the database's own clock.
    /// `occurred_at` is stamped by the app when the event is written, so the
    /// comparison is against the same clock either way — and a bound date is
    /// the same SQL on Postgres and SQLite, which date arithmetic is not.
    private var readableBefore: Date {
        Date().addingTimeInterval(-lagSeconds)
    }

    private func sql(_ req: Request) throws -> SQLDatabase {
        guard let sql = req.db as? SQLDatabase else {
            throw Abort(.internalServerError, reason: "SQL database required")
        }
        return sql
    }

    /// The newest readable id, for a consumer that wants to start from "now"
    /// instead of replaying the whole retention window.
    func cursor(req: Request) async throws -> CursorResponse {
        _ = try req.requireAuth()
        let row = try await sql(req).raw("""
            SELECT COALESCE(MAX(id), 0) AS cursor FROM events
            WHERE occurred_at < \(bind: readableBefore)
            """).first()
        return CursorResponse(cursor: (try? row?.decode(column: "cursor", as: Int.self)) ?? 0)
    }

    func list(req: Request) async throws -> EventPage {
        let ctx = try req.requireAuth()
        let after = (try? req.query.get(Int.self, at: "after")) ?? 0
        let limit = min(max((try? req.query.get(Int.self, at: "limit")) ?? 100, 1), 1000)
        let objects = commaSeparated(req, "object")
        let types = commaSeparated(req, "type")

        var whereSQL: SQLQueryString = "id > \(bind: after) AND occurred_at < \(bind: readableBefore)"
        if let clause = inClause(column: "object_api_name", values: objects) {
            whereSQL = "\(whereSQL) AND \(clause)"
        }
        if let clause = inClause(column: "type", values: types) {
            whereSQL = "\(whereSQL) AND \(clause)"
        }

        // One row over the limit tells us whether another page is waiting
        // without a second count query.
        let rows = try await sql(req).raw("""
            SELECT id, occurred_at, object_api_name, type, record_id, actor_id, owner_id, data, prior
            FROM events WHERE \(whereSQL)
            ORDER BY id
            LIMIT \(bind: limit + 1)
            """).all()

        let hasMore = rows.count > limit
        let page = hasMore ? Array(rows.prefix(limit)) : rows

        var schemas: [String: ObjectSchema] = [:]
        var events: [EventDTO] = []
        var highest = after
        for row in page {
            let id = try row.decode(column: "id", as: Int.self)
            // The cursor advances past events the caller cannot see, so a
            // filtered-out event never stalls the feed.
            highest = max(highest, id)

            let objectApiName = try row.decode(column: "object_api_name", as: String.self)
            if schemas[objectApiName] == nil {
                // A deleted object leaves events behind that can no longer be
                // permission-checked, so they are skipped rather than leaked.
                guard let schema = try? await req.metadata.schema(objectApiName) else { continue }
                schemas[objectApiName] = schema
            }
            guard let schema = schemas[objectApiName] else { continue }
            guard ctx.object(objectApiName).read else { continue }

            let ownerID = (try? row.decode(column: "owner_id", as: UUID?.self)) ?? nil
            guard visible(schema, ownerID: ownerID, to: ctx) else { continue }

            let stored = try row.decode(column: "data", as: [String: JSONValue].self)
            let prior = try? row.decode(column: "prior", as: [String: JSONValue]?.self)

            events.append(EventDTO(
                id: id,
                occurredAt: try row.decode(column: "occurred_at", as: Date.self),
                object: objectApiName,
                type: try row.decode(column: "type", as: String.self),
                recordId: try row.decode(column: "record_id", as: UUID.self),
                actorId: (try? row.decode(column: "actor_id", as: UUID?.self)) ?? nil,
                // Formula fields are computed here for the same reason they are
                // on a record read: the payload should match what the record
                // API would return for the same record.
                data: readable(schema, FormulaSupport.computed(schema: schema, values: stored, user: ctx), for: ctx),
                prior: (prior ?? nil).map { readable(schema, $0, for: ctx) }
            ))
        }

        return EventPage(events: events, cursor: highest, hasMore: hasMore)
    }

    // MARK: - Filtering

    private func commaSeparated(_ req: Request, _ key: String) -> [String] {
        guard let raw = try? req.query.get(String.self, at: key) else { return [] }
        return raw.split(separator: ",")
            .map { $0.trimmingCharacters(in: .whitespaces) }
            .filter { !$0.isEmpty }
    }

    private func inClause(column: SQLQueryString, values: [String]) -> SQLQueryString? {
        guard !values.isEmpty else { return nil }
        var clause: SQLQueryString = "\(column) IN ("
        for (index, value) in values.enumerated() {
            clause = index == 0 ? "\(clause)\(bind: value)" : "\(clause), \(bind: value)"
        }
        return "\(clause))"
    }

    /// Row-level visibility, matching `RecordService`: on a private object a
    /// caller without `viewAll`/`modifyAll` sees only what they own.
    private func visible(_ schema: ObjectSchema, ownerID: UUID?, to ctx: AuthContext) -> Bool {
        let perm = ctx.object(schema.apiName)
        if ctx.isAdmin || perm.viewAll || perm.modifyAll { return true }
        if schema.sharingModel == .privateAccess { return ownerID == ctx.userID }
        return true
    }

    /// Drops hidden fields and anything no longer in the schema. Unlike a record
    /// read this keeps only the keys the event actually carried, so `prior`
    /// still means "these are the fields that changed".
    private func readable(_ schema: ObjectSchema, _ data: [String: JSONValue], for ctx: AuthContext) -> [String: JSONValue] {
        data.filter { key, _ in
            schema.field(key) != nil && ctx.fieldAccess(object: schema.apiName, field: key) != .hidden
        }
    }
}
