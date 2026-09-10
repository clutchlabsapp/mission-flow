import Fluent
import Vapor

/// The stored definition of a custom object. `schema` is JSONB, so admins can
/// reshape an object at runtime without a database migration.
final class ObjectDefinition: Model, @unchecked Sendable {
    static let schema = "object_definitions"

    @ID(key: .id) var id: UUID?
    @Field(key: "api_name") var apiName: String
    @Field(key: "schema") var objectSchema: ObjectSchema
    @Field(key: "is_active") var isActive: Bool
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?
    @Timestamp(key: "updated_at", on: .update) var updatedAt: Date?

    init() {}

    init(id: UUID? = nil, objectSchema: ObjectSchema, isActive: Bool = true) {
        self.id = id
        self.apiName = objectSchema.apiName
        self.objectSchema = objectSchema
        self.isActive = isActive
    }
}
