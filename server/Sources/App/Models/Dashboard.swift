import Fluent
import Vapor

/// How a tile draws its view's numbers.
enum TileKind: String, Codable, Sendable {
    /// One big number: the view's total.
    case metric
    /// One number against a target.
    case gauge
    case bar, column, line, pie, donut
    /// The view's own table, as it appears on its own page.
    case table
}

/// A tile on a dashboard: a view, and what to draw from it.
struct DashboardTile: Codable, Sendable, Equatable {
    var id: UUID
    var viewId: UUID
    /// Falls back to the view's name when empty.
    var title: String?
    var kind: TileKind
    /// Which figure to draw: an aggregate's key, or `count` for the record
    /// count every group carries.
    var measure: String
    /// What a gauge is measured against.
    var target: Double?
    /// Tiles sit on a four-column grid.
    var width: Int

    init(id: UUID = UUID(), viewId: UUID, title: String? = nil, kind: TileKind = .metric,
         measure: String = "count", target: Double? = nil, width: Int = 1) {
        self.id = id
        self.viewId = viewId
        self.title = title
        self.kind = kind
        self.measure = measure
        self.target = target
        self.width = width
    }

    public init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decodeIfPresent(UUID.self, forKey: .id) ?? UUID()
        viewId = try c.decode(UUID.self, forKey: .viewId)
        title = try c.decodeIfPresent(String.self, forKey: .title)
        kind = try c.decodeIfPresent(TileKind.self, forKey: .kind) ?? .metric
        measure = try c.decodeIfPresent(String.self, forKey: .measure) ?? "count"
        target = try c.decodeIfPresent(Double.self, forKey: .target)
        width = min(max(try c.decodeIfPresent(Int.self, forKey: .width) ?? 1, 1), 4)
    }
}

/// Fluent stores a bare array as `jsonb[]` on Postgres, which is not the same
/// thing as one JSON document, so the tiles travel inside a struct.
struct DashboardLayout: Codable, Sendable, Equatable {
    var tiles: [DashboardTile]

    init(tiles: [DashboardTile] = []) { self.tiles = tiles }
}

/// A page of tiles. Dashboards hold no data of their own — every number on one
/// comes from a view, run as whoever is looking.
final class Dashboard: Model, @unchecked Sendable {
    static let schema = "dashboards"

    @ID(key: .id) var id: UUID?
    @Field(key: "name") var name: String
    @OptionalField(key: "description") var description: String?
    @Field(key: "tiles") var layout: DashboardLayout
    @Field(key: "visibility") var visibility: ViewVisibility
    @Field(key: "visible_to_profiles") var visibleToProfiles: [UUID]
    @OptionalField(key: "created_by") var createdBy: UUID?
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?
    @Timestamp(key: "updated_at", on: .update) var updatedAt: Date?

    init() {}

    init(id: UUID? = nil, name: String, description: String? = nil, tiles: [DashboardTile] = [],
         visibility: ViewVisibility = .private, visibleToProfiles: [UUID] = [], createdBy: UUID? = nil) {
        self.id = id
        self.name = name
        self.description = description
        self.layout = DashboardLayout(tiles: tiles)
        self.visibility = visibility
        self.visibleToProfiles = visibleToProfiles
        self.createdBy = createdBy
    }

    var tiles: [DashboardTile] {
        get { layout.tiles }
        set { layout.tiles = newValue }
    }

    /// The same rule views use, so a dashboard and the views on it are shared
    /// the same way.
    func isVisible(to ctx: AuthContext) -> Bool {
        if ctx.isAdmin || createdBy == ctx.userID { return true }
        switch visibility {
        case .private: return false
        case .shared: return true
        case .profiles: return ctx.profileID.map(visibleToProfiles.contains) ?? false
        }
    }

    func isEditable(by ctx: AuthContext) -> Bool {
        ctx.isAdmin || createdBy == ctx.userID
    }
}
