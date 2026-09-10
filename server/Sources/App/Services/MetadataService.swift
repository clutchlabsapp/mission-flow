import Fluent
import Vapor

/// Loads object metadata. Definitions live in Postgres, so a schema change by
/// an admin is visible to the next request with no restart.
struct MetadataService {
    let db: Database

    func schema(_ apiName: String) async throws -> ObjectSchema {
        guard let definition = try await ObjectDefinition.query(on: db)
            .filter(\.$apiName == apiName)
            .filter(\.$isActive == true)
            .first() else {
            throw Abort(.notFound, reason: "Unknown object '\(apiName)'")
        }
        return definition.objectSchema
    }

    func allSchemas() async throws -> [ObjectSchema] {
        try await ObjectDefinition.query(on: db)
            .filter(\.$isActive == true)
            .sort(\.$apiName)
            .all()
            .map(\.objectSchema)
    }

    func defaultLayout(for objectApiName: String) async throws -> PageLayout? {
        try await PageLayout.query(on: db)
            .filter(\.$objectApiName == objectApiName)
            .sort(\.$isDefault, .descending)
            .first()
    }
}

extension Request {
    var metadata: MetadataService { MetadataService(db: db) }
}
