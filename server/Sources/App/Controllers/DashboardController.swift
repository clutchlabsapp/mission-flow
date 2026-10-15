import Fluent
import Vapor

/// Dashboards hold no data of their own: every tile names a view, and each view
/// is run as whoever is looking at the dashboard.
struct DashboardController: RouteCollection {
    func boot(routes: any RoutesBuilder) throws {
        let dashboards = routes.grouped("dashboards")
        dashboards.get(use: index)
        dashboards.post(use: create)
        dashboards.get(":id", use: show)
        dashboards.patch(":id", use: update)
        dashboards.delete(":id", use: delete)
        dashboards.get(":id", "run", use: run)
    }

    struct DashboardSummary: Content {
        let id: UUID
        let name: String
        let description: String?
        let tiles: [DashboardTile]
        let visibility: ViewVisibility
        let visibleToProfiles: [UUID]
        let createdBy: UUID?
        let canEdit: Bool
        let updatedAt: Date?
    }

    private func summary(_ dashboard: Dashboard, _ ctx: AuthContext) throws -> DashboardSummary {
        DashboardSummary(
            id: try dashboard.requireID(),
            name: dashboard.name,
            description: dashboard.description,
            tiles: dashboard.tiles,
            visibility: dashboard.visibility,
            visibleToProfiles: dashboard.visibleToProfiles,
            createdBy: dashboard.createdBy,
            canEdit: dashboard.isEditable(by: ctx),
            updatedAt: dashboard.updatedAt
        )
    }

    func index(req: Request) async throws -> [DashboardSummary] {
        let ctx = try req.requireAuth()
        return try await Dashboard.query(on: req.db).sort(\.$name).all()
            .filter { $0.isVisible(to: ctx) }
            .map { try summary($0, ctx) }
    }

    func show(req: Request) async throws -> DashboardSummary {
        let ctx = try req.requireAuth()
        return try summary(try await find(req: req), ctx)
    }

    struct DashboardInput: Content {
        let name: String
        let description: String?
        let tiles: [DashboardTile]
        let visibility: ViewVisibility?
        let visibleToProfiles: [UUID]?
    }

    func create(req: Request) async throws -> DashboardSummary {
        let ctx = try req.requireAuth()
        let input = try req.content.decode(DashboardInput.self)
        try await validate(input.tiles, req: req)
        let dashboard = Dashboard(
            name: input.name, description: input.description, tiles: input.tiles,
            visibility: input.visibility ?? .private,
            visibleToProfiles: input.visibleToProfiles ?? [],
            createdBy: ctx.userID
        )
        try await dashboard.save(on: req.db)
        return try summary(dashboard, ctx)
    }

    func update(req: Request) async throws -> DashboardSummary {
        let ctx = try req.requireAuth()
        let dashboard = try await find(req: req)
        guard dashboard.isEditable(by: ctx) else {
            throw Abort(.forbidden, reason: "Only the person who created this dashboard, or an administrator, can change it")
        }
        let input = try req.content.decode(DashboardInput.self)
        try await validate(input.tiles, req: req)
        dashboard.name = input.name
        dashboard.description = input.description
        dashboard.tiles = input.tiles
        if let visibility = input.visibility { dashboard.visibility = visibility }
        if let profiles = input.visibleToProfiles { dashboard.visibleToProfiles = profiles }
        try await dashboard.save(on: req.db)
        return try summary(dashboard, ctx)
    }

    func delete(req: Request) async throws -> HTTPStatus {
        let ctx = try req.requireAuth()
        let dashboard = try await find(req: req)
        guard dashboard.isEditable(by: ctx) else {
            throw Abort(.forbidden, reason: "Only the person who created this dashboard, or an administrator, can delete it")
        }
        try await dashboard.delete(on: req.db)
        return .noContent
    }

    /// What one tile drew. A tile that cannot be drawn carries its reason
    /// instead, so one deleted view does not take the page down with it.
    struct TileResult: Content {
        var tileId: UUID
        var viewName: String?
        var objectApiName: String?
        var definition: ViewDef?
        var columns: [FieldDef]?
        var page: RecordPage?
        var summary: ViewSummaryResult?
        var error: String?
    }

    func run(req: Request) async throws -> [TileResult] {
        let ctx = try req.requireAuth()
        let dashboard = try await find(req: req)
        let service = RecordService(db: req.db, user: ctx)

        var results: [TileResult] = []
        for tile in dashboard.tiles {
            do {
                guard let view = try await SavedView.find(tile.viewId, on: req.db),
                      view.isVisible(to: ctx), ctx.object(view.objectApiName).read else {
                    throw Abort(.notFound, reason: "This tile's view is gone, or is not shared with you")
                }
                let schema = try await req.metadata.schema(view.objectApiName)
                let query = RecordListQuery(
                    page: 1, pageSize: view.definition.rowLimit,
                    filters: view.definition.filters, filterLogic: view.definition.filterLogic
                ).withSorts(view.definition.sorts)
                let run = try await service.run(schema: schema, query: query, definition: view.definition)
                let schemas = try await MetadataService(db: req.db).allSchemas()
                    .reduce(into: [String: ObjectSchema]()) { $0[$1.apiName] = $1 }
                let columns = RelatedColumns.fieldDefs(
                    for: view.definition, schema: schema, schemas: schemas, user: ctx)
                results.append(TileResult(
                    tileId: tile.id, viewName: view.name, objectApiName: view.objectApiName,
                    definition: view.definition, columns: columns, page: run.page, summary: run.summary
                ))
            } catch {
                let reason = (error as? AbortError)?.reason ?? error.localizedDescription
                results.append(TileResult(tileId: tile.id, error: reason))
            }
        }
        return results
    }

    /// A tile has to name a view that exists and that its author can see; what
    /// each *viewer* may see is decided again when the dashboard runs.
    private func validate(_ tiles: [DashboardTile], req: Request) async throws {
        let ctx = try req.requireAuth()
        for tile in tiles {
            guard let view = try await SavedView.find(tile.viewId, on: req.db), view.isVisible(to: ctx) else {
                throw Abort(.badRequest, reason: "A tile names a view that does not exist")
            }
            if tile.kind == .gauge, tile.target == nil {
                throw Abort(.badRequest, reason: "A gauge needs a target to measure against")
            }
            let needsGroups: [TileKind] = [.bar, .column, .line, .pie, .donut]
            if needsGroups.contains(tile.kind), !view.definition.isSummarized {
                throw Abort(.badRequest, reason: "'\(view.name)' is not summarized, so it has no groups to chart")
            }
        }
    }

    private func find(req: Request) async throws -> Dashboard {
        let ctx = try req.requireAuth()
        let id = try req.parameters.require("id", as: UUID.self)
        guard let dashboard = try await Dashboard.find(id, on: req.db), dashboard.isVisible(to: ctx) else {
            throw Abort(.notFound, reason: "Dashboard not found")
        }
        return dashboard
    }
}
