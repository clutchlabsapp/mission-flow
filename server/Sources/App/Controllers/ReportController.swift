import Fluent
import Vapor

/// Saved reports: a report is just a stored ReportDef, run against the same
/// JSONB query builder the list views use, under the caller's own visibility.
struct ReportController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let reports = routes.grouped("reports")
        reports.get(use: index)
        reports.post(use: create)
        reports.get(":id", use: show)
        reports.patch(":id", use: update)
        reports.delete(":id", use: delete)
        reports.get(":id", "run", use: run)
        reports.post("preview", use: preview)
    }

    struct ReportSummary: Content {
        let id: UUID
        let name: String
        let description: String?
        let definition: ReportDef
        let createdBy: UUID?
        let updatedAt: Date?
    }

    private func summary(_ report: Report) throws -> ReportSummary {
        ReportSummary(
            id: try report.requireID(),
            name: report.name,
            description: report.description,
            definition: report.definition,
            createdBy: report.createdBy,
            updatedAt: report.updatedAt
        )
    }

    func index(req: Request) async throws -> [ReportSummary] {
        let ctx = try req.requireAuth()
        return try await Report.query(on: req.db).sort(\.$name).all()
            .filter { ctx.object($0.definition.objectApiName).read }
            .map(summary)
    }

    func show(req: Request) async throws -> ReportSummary {
        try summary(try await find(req: req))
    }

    struct ReportInput: Content {
        let name: String
        let description: String?
        let definition: ReportDef
    }

    func create(req: Request) async throws -> ReportSummary {
        let ctx = try req.requireAuth()
        let input = try req.content.decode(ReportInput.self)
        try await validate(input.definition, req: req)
        let report = Report(name: input.name, description: input.description, definition: input.definition, createdBy: ctx.userID)
        try await report.save(on: req.db)
        return try summary(report)
    }

    func update(req: Request) async throws -> ReportSummary {
        let report = try await find(req: req)
        let input = try req.content.decode(ReportInput.self)
        try await validate(input.definition, req: req)
        report.name = input.name
        report.description = input.description
        report.definition = input.definition
        try await report.save(on: req.db)
        return try summary(report)
    }

    func delete(req: Request) async throws -> HTTPStatus {
        try await find(req: req).delete(on: req.db)
        return .noContent
    }

    struct ReportResult: Content {
        let definition: ReportDef
        let columns: [FieldDef]
        let page: RecordPage
    }

    func run(req: Request) async throws -> ReportResult {
        let report = try await find(req: req)
        let result = try await execute(report.definition, req: req)
        // The CSV is assembled in the browser from exactly these rows, so the
        // run is the moment the data left the database.
        await req.audit(
            AuditAction.reportRun,
            target: "report",
            targetID: try report.requireID().uuidString,
            detail: [
                "name": .string(report.name),
                "object": .string(report.definition.objectApiName),
                "rows": .number(Double(result.page.records.count)),
            ]
        )
        return result
    }

    func preview(req: Request) async throws -> ReportResult {
        try await execute(try req.content.decode(ReportDef.self), req: req)
    }

    private func execute(_ definition: ReportDef, req: Request) async throws -> ReportResult {
        let ctx = try req.requireAuth()
        let schema = try await req.metadata.schema(definition.objectApiName)
        let service = RecordService(db: req.db, user: ctx)
        let page = try await service.list(schema: schema, query: RecordListQuery(
            page: (try? req.query.get(Int.self, at: "page")) ?? 1,
            pageSize: definition.rowLimit,
            filters: definition.filters,
            filterLogic: definition.filterLogic
        ).withSorts(definition.sorts))

        let columns = definition.columns.compactMap { name in
            schema.field(name)
        }.filter { ctx.fieldAccess(object: schema.apiName, field: $0.apiName) != .hidden }
        return ReportResult(definition: definition, columns: columns, page: page)
    }

    private func validate(_ definition: ReportDef, req: Request) async throws {
        let ctx = try req.requireAuth()
        let schema = try await req.metadata.schema(definition.objectApiName)
        guard ctx.object(schema.apiName).read else {
            throw Abort(.forbidden, reason: "You do not have access to \(schema.labelPlural)")
        }
        for column in definition.columns where schema.field(column) == nil && SystemColumn(rawValue: column) == nil {
            throw Abort(.badRequest, reason: "Unknown column '\(column)'")
        }
        for filter in definition.filters where schema.field(filter.field) == nil && SystemColumn(rawValue: filter.field) == nil {
            throw Abort(.badRequest, reason: "Unknown filter field '\(filter.field)'")
        }
    }

    private func find(req: Request) async throws -> Report {
        let id = try req.parameters.require("id", as: UUID.self)
        guard let report = try await Report.find(id, on: req.db) else {
            throw Abort(.notFound, reason: "Report not found")
        }
        return report
    }
}

extension RecordListQuery {
    /// Reports carry multi-field sorts; list views carry one.
    func withSorts(_ sorts: [ReportSort]) -> RecordListQuery {
        var copy = self
        if let first = sorts.first {
            copy.sortField = first.field
            copy.sortDirection = first.direction
        }
        return copy
    }
}
