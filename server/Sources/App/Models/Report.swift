import Fluent
import Vapor

final class Report: Model, @unchecked Sendable {
    static let schema = "reports"

    @ID(key: .id) var id: UUID?
    @Field(key: "name") var name: String
    @OptionalField(key: "description") var description: String?
    @Field(key: "definition") var definition: ReportDef
    @OptionalField(key: "created_by") var createdBy: UUID?
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?
    @Timestamp(key: "updated_at", on: .update) var updatedAt: Date?

    init() {}

    init(id: UUID? = nil, name: String, description: String? = nil, definition: ReportDef, createdBy: UUID? = nil) {
        self.id = id
        self.name = name
        self.description = description
        self.definition = definition
        self.createdBy = createdBy
    }
}
