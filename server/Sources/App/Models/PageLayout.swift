import Fluent
import Vapor

final class PageLayout: Model, @unchecked Sendable {
    static let schema = "page_layouts"

    @ID(key: .id) var id: UUID?
    @Field(key: "object_api_name") var objectApiName: String
    @Field(key: "name") var name: String
    @Field(key: "is_default") var isDefault: Bool
    @Field(key: "definition") var definition: LayoutDef
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?
    @Timestamp(key: "updated_at", on: .update) var updatedAt: Date?

    init() {}

    init(id: UUID? = nil, objectApiName: String, name: String, isDefault: Bool = false, definition: LayoutDef) {
        self.id = id
        self.objectApiName = objectApiName
        self.name = name
        self.isDefault = isDefault
        self.definition = definition
    }
}
