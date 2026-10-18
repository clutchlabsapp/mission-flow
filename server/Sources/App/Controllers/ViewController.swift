import Fluent
import Vapor

/// Views: one saved definition that serves an object's list screen, a report,
/// and — later — a dashboard tile. Running one goes through the same query
/// builder and the same permissions as any other read.
struct ViewController: RouteCollection {
    func boot(routes: any RoutesBuilder) throws {
        let views = routes.grouped("views")
        views.get(use: index)
        views.post(use: create)
        views.get(":id", use: show)
        views.patch(":id", use: update)
        views.delete(":id", use: delete)
        views.get(":id", "run", use: run)
        views.post("preview", use: preview)
        views.post(":id", "exported", use: exported)
    }

    struct ViewSummary: Content {
        let id: UUID
        let name: String
        let description: String?
        let objectApiName: String
        let definition: ViewDef
        let visibility: ViewVisibility
        let visibleToProfiles: [UUID]
        let isDefault: Bool
        let createdBy: UUID?
        let canEdit: Bool
        let updatedAt: Date?
    }

    private func summary(_ view: SavedView, _ ctx: AuthContext) throws -> ViewSummary {
        ViewSummary(
            id: try view.requireID(),
            name: view.name,
            description: view.description,
            objectApiName: view.objectApiName,
            definition: view.definition,
            visibility: view.visibility,
            visibleToProfiles: view.visibleToProfiles,
            isDefault: view.isDefault,
            createdBy: view.createdBy,
            canEdit: view.isEditable(by: ctx),
            updatedAt: view.updatedAt
        )
    }

    /// `?object=person` narrows to one object, which is what the list screen
    /// asks for; without it you get every view you can see.
    func index(req: Request) async throws -> [ViewSummary] {
        let ctx = try req.requireAuth()
        var query = SavedView.query(on: req.db)
        if let object = try? req.query.get(String.self, at: "object") {
            query = query.filter(\.$objectApiName == object)
        }
        return try await query.sort(\.$name).all()
            .filter { ctx.object($0.objectApiName).read && $0.isVisible(to: ctx) }
            .map { try summary($0, ctx) }
    }

    func show(req: Request) async throws -> ViewSummary {
        let ctx = try req.requireAuth()
        return try summary(try await find(req: req), ctx)
    }

    struct ViewInput: Content {
        let name: String
        let description: String?
        let definition: ViewDef
        let visibility: ViewVisibility?
        let visibleToProfiles: [UUID]?
        let isDefault: Bool?
    }

    func create(req: Request) async throws -> ViewSummary {
        let ctx = try req.requireAuth()
        let input = try req.content.decode(ViewInput.self)
        try await validate(input.definition, req: req)
        let view = SavedView(
            name: input.name,
            description: input.description,
            definition: input.definition,
            visibility: input.visibility ?? .private,
            visibleToProfiles: input.visibleToProfiles ?? [],
            createdBy: ctx.userID
        )
        try await apply(isDefault: input.isDefault ?? false, to: view, req: req)
        try await view.save(on: req.db)
        return try summary(view, ctx)
    }

    func update(req: Request) async throws -> ViewSummary {
        let ctx = try req.requireAuth()
        let view = try await find(req: req)
        guard view.isEditable(by: ctx) else {
            throw Abort(.forbidden, reason: "Only the person who created this view, or an administrator, can change it")
        }
        let input = try req.content.decode(ViewInput.self)
        try await validate(input.definition, req: req)
        view.name = input.name
        view.description = input.description
        view.definition = input.definition
        view.objectApiName = input.definition.objectApiName
        if let visibility = input.visibility { view.visibility = visibility }
        if let profiles = input.visibleToProfiles { view.visibleToProfiles = profiles }
        if let isDefault = input.isDefault {
            try await apply(isDefault: isDefault, to: view, req: req)
        }
        try await view.save(on: req.db)
        return try summary(view, ctx)
    }

    func delete(req: Request) async throws -> HTTPStatus {
        let ctx = try req.requireAuth()
        let view = try await find(req: req)
        guard view.isEditable(by: ctx) else {
            throw Abort(.forbidden, reason: "Only the person who created this view, or an administrator, can delete it")
        }
        try await view.delete(on: req.db)
        return .noContent
    }

    /// An object opens on one view, so setting a new default clears the old.
    /// A private view cannot be one — nobody else could open it.
    private func apply(isDefault: Bool, to view: SavedView, req: Request) async throws {
        guard isDefault else {
            view.isDefault = false
            return
        }
        let ctx = try req.requireAuth()
        guard ctx.isAdmin else {
            throw Abort(.forbidden, reason: "Only an administrator can set the default view for an object")
        }
        guard view.visibility != .private else {
            throw Abort(.badRequest, reason: "A private view cannot be the default for everyone")
        }
        try await SavedView.query(on: req.db)
            .filter(\.$objectApiName == view.objectApiName)
            .set(\.$isDefault, to: false)
            .update()
        view.isDefault = true
    }

    struct ViewResult: Content {
        let definition: ViewDef
        let columns: [FieldDef]
        let page: RecordPage
        /// Present only when the view is summarized.
        let summary: ViewSummaryResult?
    }

    func run(req: Request) async throws -> ViewResult {
        try await execute(try await find(req: req).definition, req: req)
    }

    func preview(req: Request) async throws -> ViewResult {
        try await execute(try req.content.decode(ViewDef.self), req: req)
    }

    struct ExportReport: Content {
        let rows: Int
    }

    /// Records that someone took a view's rows out of the system as a file.
    ///
    /// A run is not the same event any more: a view backs every list screen, so
    /// runs fire on ordinary browsing and auditing them would bury the entries
    /// that matter. The export is the deliberate act, and it is reported by the
    /// browser because that is where the file is assembled.
    func exported(req: Request) async throws -> HTTPStatus {
        let view = try await find(req: req)
        let report = try? req.content.decode(ExportReport.self)
        await req.audit(
            AuditAction.viewExported,
            target: "view",
            targetID: try view.requireID().uuidString,
            detail: [
                "name": .string(view.name),
                "object": .string(view.objectApiName),
                "rows": .number(Double(report?.rows ?? 0)),
            ]
        )
        return .noContent
    }

    private func execute(_ definition: ViewDef, req: Request) async throws -> ViewResult {
        let ctx = try req.requireAuth()
        let schema = try await req.metadata.schema(definition.objectApiName)
        let service = RecordService(db: req.db, user: ctx)
        // A search typed on the list screen narrows the saved definition
        // without changing it.
        let search = try? req.query.get(String.self, at: "search")
        let query = RecordListQuery(
            page: (try? req.query.get(Int.self, at: "page")) ?? 1,
            pageSize: definition.rowLimit,
            search: search,
            filters: definition.filters,
            filterLogic: definition.filterLogic
        )
        .withSorts(definition.sorts)
        // So does a column header clicked to sort.
        .withClickedSort(
            field: try? req.query.get(String.self, at: "sortField"),
            direction: try? req.query.get(SortDirection.self, at: "sortDirection"),
            schema: schema
        )

        let run = try await service.run(schema: schema, query: query, definition: definition)
        let page = run.page
        let summary = run.summary

        let columns = RelatedColumns.fieldDefs(
            for: definition, schema: schema, schemas: try await schemasByName(req), user: ctx)
        return ViewResult(definition: definition, columns: columns, page: page, summary: summary)
    }

    private func validate(_ definition: ViewDef, req: Request) async throws {
        let ctx = try req.requireAuth()
        let schema = try await req.metadata.schema(definition.objectApiName)
        guard ctx.object(schema.apiName).read else {
            throw Abort(.forbidden, reason: "You do not have access to \(schema.labelPlural)")
        }
        let schemas = try await schemasByName(req)
        for column in definition.columns {
            if RelatedColumns.isPath(column) {
                try RelatedColumns.validate(column, schema: schema, schemas: schemas)
            } else if schema.field(column) == nil && SystemColumn(rawValue: column) == nil {
                throw Abort(.badRequest, reason: "Unknown column '\(column)'")
            }
        }
        for filter in definition.filters where schema.field(filter.field) == nil && SystemColumn(rawValue: filter.field) == nil {
            throw Abort(.badRequest, reason: "Unknown filter field '\(filter.field)'")
        }
        // An encrypted value is different every time it is stored, so the
        // database has nothing to compare or order by.
        for name in definition.filters.map(\.field) + definition.sorts.map(\.field) {
            if let field = schema.field(name), field.encrypted {
                throw Abort(.badRequest, reason: "'\(field.label)' is encrypted, so it cannot be filtered or sorted on")
            }
        }
        try RecordService(db: req.db, user: ctx).validateSummary(schema: schema, definition: definition)
    }

    private func schemasByName(_ req: Request) async throws -> [String: ObjectSchema] {
        try await MetadataService(db: req.db).allSchemas()
            .reduce(into: [String: ObjectSchema]()) { $0[$1.apiName] = $1 }
    }

    private func find(req: Request) async throws -> SavedView {
        let ctx = try req.requireAuth()
        let id = try req.parameters.require("id", as: UUID.self)
        guard let view = try await SavedView.find(id, on: req.db), view.isVisible(to: ctx),
              ctx.object(view.objectApiName).read else {
            throw Abort(.notFound, reason: "View not found")
        }
        return view
    }
}

extension RecordListQuery {
    /// A view carries multi-field sorts; the record query takes the first.
    func withSorts(_ sorts: [ViewSort]) -> RecordListQuery {
        var copy = self
        if let first = sorts.first {
            copy.sortField = first.field
            copy.sortDirection = first.direction
        }
        return copy
    }

    /// A column header clicked on a list screen: reorders this run without
    /// changing the saved view. A field the database cannot order by — a
    /// formula, an encrypted field, a related column, a name that is not a
    /// field — is ignored, leaving the view's own order.
    func withClickedSort(field: String?, direction: SortDirection?, schema: ObjectSchema) -> RecordListQuery {
        guard let field,
              SystemColumn(rawValue: field) != nil
                || schema.field(field).map({ !$0.isComputed && !$0.encrypted }) == true else { return self }
        var copy = self
        copy.sortField = field
        copy.sortDirection = direction ?? .asc
        return copy
    }
}
