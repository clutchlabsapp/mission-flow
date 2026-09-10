import Fluent
import Vapor

/// Read-only metadata for the app UI: which objects exist, their fields, and
/// the layout to render. Everything here is filtered by the caller's profile.
struct MetadataController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let metadata = routes.grouped("metadata")
        metadata.get("objects", use: objects)
        metadata.get("objects", ":object", use: object)
        metadata.get("objects", ":object", "layout", use: layout)
    }

    struct ObjectSummary: Content {
        let apiName: String
        let label: String
        let labelPlural: String
        let showInNavigation: Bool
        let displayOrder: Int?
        let permission: ObjectPermission
    }

    func objects(req: Request) async throws -> [ObjectSummary] {
        let ctx = try req.requireAuth()
        return try await req.metadata.allSchemas()
            .map {
                ObjectSummary(
                    apiName: $0.apiName,
                    label: $0.label,
                    labelPlural: $0.labelPlural,
                    showInNavigation: $0.showInNavigation,
                    displayOrder: $0.displayOrder,
                    permission: ctx.object($0.apiName)
                )
            }
            .filter { $0.permission.read }
            .sorted {
                ($0.displayOrder ?? Int.max, $0.labelPlural) < ($1.displayOrder ?? Int.max, $1.labelPlural)
            }
    }

    struct ObjectDetail: Content {
        let schema: ObjectSchema
        let permission: ObjectPermission
        let fieldAccess: [String: FieldAccess]
    }

    func object(req: Request) async throws -> ObjectDetail {
        let ctx = try req.requireAuth()
        let apiName = try req.parameters.require("object")
        let schema = try await req.metadata.schema(apiName)
        let permission = ctx.object(apiName)
        guard permission.read else { throw Abort(.forbidden) }

        var access: [String: FieldAccess] = [:]
        var visible: [FieldDef] = []
        for field in schema.fields {
            let fieldAccess = ctx.fieldAccess(object: apiName, field: field.apiName)
            guard fieldAccess != .hidden else { continue }
            access[field.apiName] = field.isComputed ? .read : fieldAccess
            visible.append(field)
        }
        var filtered = schema
        filtered.fields = visible
        return ObjectDetail(schema: filtered, permission: permission, fieldAccess: access)
    }

    func layout(req: Request) async throws -> LayoutDef {
        let ctx = try req.requireAuth()
        let apiName = try req.parameters.require("object")
        let schema = try await req.metadata.schema(apiName)
        guard ctx.object(apiName).read else { throw Abort(.forbidden) }

        let stored = try await req.metadata.defaultLayout(for: apiName)?.definition
            ?? LayoutBuilder.generated(for: schema)

        // Drop anything the profile cannot see.
        var layout = stored
        layout.sections = layout.sections.map { section in
            var copy = section
            copy.fields = section.fields.filter { ctx.fieldAccess(object: apiName, field: $0.fieldApiName) != .hidden }
            return copy
        }.filter { !$0.fields.isEmpty }
        layout.relatedLists = layout.relatedLists.filter { ctx.object($0.childObject).read }
        if layout.listViewColumns.isEmpty {
            layout.listViewColumns = LayoutBuilder.generated(for: schema).listViewColumns
        }
        return layout
    }
}

enum LayoutBuilder {
    /// Fallback layout used until an admin saves one.
    static func generated(for schema: ObjectSchema) -> LayoutDef {
        LayoutDef(
            sections: [
                LayoutSection(
                    label: "Details",
                    columns: 2,
                    fields: schema.fields.map { LayoutFieldRef(fieldApiName: $0.apiName, readOnly: $0.isComputed || $0.type == .autoNumber) }
                )
            ],
            relatedLists: [],
            listViewColumns: Array(schema.fields.prefix(5).map(\.apiName))
        )
    }
}
