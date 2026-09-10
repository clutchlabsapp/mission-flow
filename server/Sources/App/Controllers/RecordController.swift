import Fluent
import Vapor

struct RecordController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let records = routes.grouped("records", ":object")
        records.get(use: list)
        records.post(use: create)
        records.get(":id", use: get)
        records.patch(":id", use: update)
        records.delete(":id", use: delete)
        records.get(":id", "related", use: related)
        routes.get("lookup", ":object", use: lookup)
    }

    private func service(_ req: Request) throws -> RecordService {
        RecordService(db: req.db, user: try req.requireAuth())
    }

    struct RecordInput: Content {
        var data: [String: JSONValue]
        var ownerId: UUID?
    }

    func list(req: Request) async throws -> RecordPage {
        let schema = try await req.metadata.schema(try req.parameters.require("object"))
        let query: RecordListQuery = req.method == .POST
            ? try req.content.decode(RecordListQuery.self)
            : try req.query.decode(RecordListQuery.self)
        return try await service(req).list(schema: schema, query: query)
    }

    func get(req: Request) async throws -> RecordDTO {
        let schema = try await req.metadata.schema(try req.parameters.require("object"))
        let id = try req.parameters.require("id", as: UUID.self)
        return try await service(req).get(schema: schema, id: id)
    }

    func create(req: Request) async throws -> RecordDTO {
        let schema = try await req.metadata.schema(try req.parameters.require("object"))
        let input = try req.content.decode(RecordInput.self)
        return try await service(req).create(schema: schema, input: input.data, ownerID: input.ownerId)
    }

    func update(req: Request) async throws -> RecordDTO {
        let schema = try await req.metadata.schema(try req.parameters.require("object"))
        let id = try req.parameters.require("id", as: UUID.self)
        let input = try req.content.decode(RecordInput.self)
        return try await service(req).update(schema: schema, id: id, input: input.data, ownerID: input.ownerId)
    }

    func delete(req: Request) async throws -> HTTPStatus {
        let schema = try await req.metadata.schema(try req.parameters.require("object"))
        let id = try req.parameters.require("id", as: UUID.self)
        try await service(req).delete(schema: schema, id: id)
        return .noContent
    }

    struct RelatedListResult: Content {
        let list: RelatedList
        let columns: [FieldDef]
        let page: RecordPage
    }

    /// Child records for each related list on the object's layout.
    func related(req: Request) async throws -> [RelatedListResult] {
        let ctx = try req.requireAuth()
        let apiName = try req.parameters.require("object")
        let id = try req.parameters.require("id", as: UUID.self)
        let schema = try await req.metadata.schema(apiName)
        let layout = try await req.metadata.defaultLayout(for: apiName)?.definition
            ?? LayoutBuilder.generated(for: schema)
        let service = try service(req)

        var results: [RelatedListResult] = []
        for list in layout.relatedLists where ctx.object(list.childObject).read {
            let childSchema = try await req.metadata.schema(list.childObject)
            let page = try await service.list(schema: childSchema, query: RecordListQuery(
                page: 1,
                pageSize: list.rowLimit,
                filters: [ReportFilter(field: list.viaField, op: .eq, value: .string(id.uuidString))]
            ))
            let columns = list.columns.compactMap { childSchema.field($0) }
                .filter { ctx.fieldAccess(object: list.childObject, field: $0.apiName) != .hidden }
            results.append(RelatedListResult(list: list, columns: columns, page: page))
        }
        return results
    }

    struct LookupResult: Content {
        let id: UUID
        let label: String
    }

    /// Typeahead source for reference fields.
    func lookup(req: Request) async throws -> [LookupResult] {
        let apiName = try req.parameters.require("object")
        let schema = try await req.metadata.schema(apiName)

        // `?id=` resolves one record's label, for rendering an existing value.
        if let id = try? req.query.get(UUID.self, at: "id") {
            let record = try await service(req).get(schema: schema, id: id)
            return [LookupResult(id: record.id, label: (record.data[schema.nameField] ?? .null).displayString)]
        }

        let term = try? req.query.get(String.self, at: "q")
        let page = try await service(req).list(schema: schema, query: RecordListQuery(
            page: 1,
            pageSize: 20,
            search: term,
            sortField: schema.nameField,
            sortDirection: .asc
        ))
        return page.records.map {
            LookupResult(id: $0.id, label: ($0.data[schema.nameField] ?? .null).displayString)
        }
    }
}
