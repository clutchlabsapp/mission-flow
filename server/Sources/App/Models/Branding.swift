import Fluent
import Vapor

/// Colours an admin may change, per theme. Everything else — greys, borders,
/// shadows — belongs to the built-in light and dark bases, so no amount of
/// fiddling can produce an unreadable screen.
struct Palette: Codable, Equatable, Sendable {
    var accent: String
    var sidebar: String

    static let light = Palette(accent: "#1b7f6b", sidebar: "#08312a")
    static let dark = Palette(accent: "#3dbb9e", sidebar: "#101c1a")
}

/// Which theme a browser starts in, before the person choosing for themselves.
enum ThemeMode: String, Codable, Sendable {
    case light, dark, system
}

/// The look of the app: a name, a logo, and two small palettes. Deliberately
/// narrower than "write your own CSS" — an installer who wants that can edit
/// the stylesheet.
final class Branding: Model, @unchecked Sendable {
    static let schema = "branding"

    /// One row, always this id, so reads never have to guess.
    static let singletonID = UUID(uuidString: "00000000-0000-0000-0000-0000000000b1")!

    @ID(key: .id) var id: UUID?
    @Field(key: "app_name") var appName: String
    @Field(key: "default_mode") var defaultMode: ThemeMode
    @Field(key: "light") var light: Palette
    @Field(key: "dark") var dark: Palette
    @OptionalField(key: "logo") var logo: Data?
    @OptionalField(key: "logo_type") var logoType: String?
    @Timestamp(key: "updated_at", on: .update) var updatedAt: Date?

    init() {}

    /// No default argument: `Branding()` has to mean Fluent's empty model.
    init(appName: String) {
        self.id = Branding.singletonID
        self.appName = appName
        self.defaultMode = .system
        self.light = .light
        self.dark = .dark
    }

    /// Reads the row, creating it on first use so a fresh install has defaults
    /// without a seed step.
    static func current(on db: any Database) async throws -> Branding {
        if let existing = try await Branding.find(singletonID, on: db) { return existing }
        let fresh = Branding(appName: "Mission Flow")
        // Two servers starting at once both try; whoever loses re-reads.
        do {
            try await fresh.create(on: db)
            return fresh
        } catch {
            guard let existing = try await Branding.find(singletonID, on: db) else { throw error }
            return existing
        }
    }

    struct Public: Content {
        var appName: String
        var defaultMode: ThemeMode
        var light: Palette
        var dark: Palette
        var hasLogo: Bool
        /// Changes whenever the logo does, so the browser cache can be told to
        /// keep the image for a long time.
        var logoVersion: String?
    }

    func asPublic() -> Public {
        Public(appName: appName, defaultMode: defaultMode, light: light, dark: dark,
               hasLogo: logo != nil,
               logoVersion: logo == nil ? nil : String(Int(updatedAt?.timeIntervalSince1970 ?? 0)))
    }
}
