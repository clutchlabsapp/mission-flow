import Fluent
import Vapor

/// Every object opens on a view. One is made for it the moment the object
/// exists, so the list screen never has a special case for "no view yet".
enum DefaultViewService {
    /// The view an object starts with: everything, newest first, showing the
    /// columns its layout named.
    static func makeDefault(for schema: ObjectSchema, columns: [String]) -> SavedView {
        let chosen = columns.isEmpty ? Array(schema.fields.prefix(5).map(\.apiName)) : columns
        return SavedView(
            name: "All \(schema.labelPlural)",
            description: nil,
            definition: ViewDef(
                objectApiName: schema.apiName,
                columns: chosen,
                sorts: [ViewSort(field: "updatedAt", direction: .desc)],
                rowLimit: 50
            ),
            visibility: .shared,
            isDefault: true
        )
    }

    /// Creates the default view unless the object already has one.
    @discardableResult
    static func ensure(for schema: ObjectSchema, on db: any Database) async throws -> SavedView? {
        let existing = try await SavedView.query(on: db)
            .filter(\.$objectApiName == schema.apiName)
            .filter(\.$isDefault == true)
            .count()
        guard existing == 0 else { return nil }

        let layout = try await PageLayout.query(on: db)
            .filter(\.$objectApiName == schema.apiName)
            .filter(\.$isDefault == true)
            .first()
        let view = makeDefault(for: schema, columns: layout?.definition.listViewColumns ?? [])
        try await view.save(on: db)
        return view
    }

    /// Used by the seed and by the migration that introduced views.
    static func ensureAll(on db: any Database) async throws {
        for schema in try await MetadataService(db: db).allSchemas() {
            try await ensure(for: schema, on: db)
        }
    }
}
