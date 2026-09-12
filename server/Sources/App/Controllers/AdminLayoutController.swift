import Fluent
import Vapor

struct AdminLayoutController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let layouts = routes.grouped("layouts")
        layouts.get(use: index)
        layouts.get(":object", use: show)
        layouts.put(":object", use: save)
    }

    struct LayoutRow: Content {
        let id: UUID
        let objectApiName: String
        let name: String
        let isDefault: Bool
    }

    func index(req: Request) async throws -> [LayoutRow] {
        try await PageLayout.query(on: req.db).sort(\.$objectApiName).all().map {
            LayoutRow(id: try $0.requireID(), objectApiName: $0.objectApiName, name: $0.name, isDefault: $0.isDefault)
        }
    }

    func show(req: Request) async throws -> LayoutDef {
        let apiName = try req.parameters.require("object")
        let schema = try await req.metadata.schema(apiName)
        return try await req.metadata.defaultLayout(for: apiName)?.definition ?? LayoutBuilder.generated(for: schema)
    }

    func save(req: Request) async throws -> LayoutDef {
        let apiName = try req.parameters.require("object")
        let schema = try await req.metadata.schema(apiName)
        let definition = try req.content.decode(LayoutDef.self)

        for section in definition.sections {
            for field in section.fields where schema.field(field.fieldApiName) == nil {
                throw Abort(.badRequest, reason: "Unknown field '\(field.fieldApiName)' on \(schema.label)")
            }
        }
        for list in definition.relatedLists {
            let child = try await req.metadata.schema(list.childObject)
            guard let via = child.field(list.viaField), via.referenceTo == apiName else {
                throw Abort(.badRequest, reason: "'\(list.viaField)' does not reference \(schema.label)")
            }
        }

        if let existing = try await req.metadata.defaultLayout(for: apiName) {
            existing.definition = definition
            try await existing.save(on: req.db)
        } else {
            try await PageLayout(objectApiName: apiName, name: "\(schema.label) Layout", isDefault: true, definition: definition).save(on: req.db)
        }
        await req.audit(AuditAction.layoutSaved, target: "object", targetID: apiName)
        return definition
    }
}
