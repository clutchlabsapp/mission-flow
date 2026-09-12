import Fluent
import Vapor

/// Who else can see someone's view.
enum ViewVisibility: String, Codable, Sendable {
    /// Only the owner (and administrators, who see everything).
    case `private`
    /// Anyone who can read the object.
    case shared
    /// Anyone who can read the object and carries one of `visibleToProfiles`.
    case profiles
}

/// A saved view: the one way to ask a question about an object. The list screen
/// of an object runs one, reports are the same thing summarized, and a
/// dashboard tile draws one.
final class SavedView: Model, @unchecked Sendable {
    static let schema = "views"

    @ID(key: .id) var id: UUID?
    @Field(key: "name") var name: String
    @OptionalField(key: "description") var description: String?
    @Field(key: "object_api_name") var objectApiName: String
    @Field(key: "definition") var definition: ViewDef
    @Field(key: "visibility") var visibility: ViewVisibility
    @Field(key: "visible_to_profiles") var visibleToProfiles: [UUID]
    /// The view an object's list screen opens with. At most one per object.
    @Field(key: "is_default") var isDefault: Bool
    @OptionalField(key: "created_by") var createdBy: UUID?
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?
    @Timestamp(key: "updated_at", on: .update) var updatedAt: Date?

    init() {}

    init(id: UUID? = nil, name: String, description: String? = nil, definition: ViewDef,
         visibility: ViewVisibility = .private, visibleToProfiles: [UUID] = [],
         isDefault: Bool = false, createdBy: UUID? = nil) {
        self.id = id
        self.name = name
        self.description = description
        self.objectApiName = definition.objectApiName
        self.definition = definition
        self.visibility = visibility
        self.visibleToProfiles = visibleToProfiles
        self.isDefault = isDefault
        self.createdBy = createdBy
    }

    /// Views are metadata, not records, so visibility is decided here rather
    /// than by the record sharing rules.
    func isVisible(to ctx: AuthContext) -> Bool {
        if ctx.isAdmin || createdBy == ctx.userID { return true }
        switch visibility {
        case .private: return false
        case .shared: return true
        case .profiles: return ctx.profileID.map(visibleToProfiles.contains) ?? false
        }
    }

    /// Only the person who made it, or an administrator, may change it.
    func isEditable(by ctx: AuthContext) -> Bool {
        ctx.isAdmin || createdBy == ctx.userID
    }
}
