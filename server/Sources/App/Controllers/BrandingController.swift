import Fluent
import Vapor

/// Reading the branding needs no session — the login screen is branded too.
struct BrandingController: RouteCollection {
    func boot(routes: any RoutesBuilder) throws {
        let branding = routes.grouped("branding")
        branding.get(use: show)
        branding.get("logo", use: logo)
    }

    func show(req: Request) async throws -> Branding.Public {
        try await Branding.current(on: req.db).asPublic()
    }

    func logo(req: Request) async throws -> Response {
        let branding = try await Branding.current(on: req.db)
        guard let data = branding.logo, let type = branding.logoType else {
            throw Abort(.notFound, reason: "No logo has been uploaded")
        }
        var headers = HTTPHeaders()
        headers.replaceOrAdd(name: .contentType, value: type)
        // An uploaded SVG is markup the browser would otherwise execute, so it
        // is served under a policy that allows it nothing.
        headers.replaceOrAdd(name: .contentSecurityPolicy, value: "default-src 'none'; style-src 'unsafe-inline'; sandbox")
        headers.replaceOrAdd(name: .xContentTypeOptions, value: "nosniff")
        // The URL carries a version, so a long cache is safe.
        headers.replaceOrAdd(name: .cacheControl, value: "public, max-age=31536000, immutable")
        return Response(status: .ok, headers: headers, body: .init(data: data))
    }
}

/// Changing it is an admin job.
struct AdminBrandingController: RouteCollection {
    static let maximumLogoBytes = 512 * 1024

    func boot(routes: any RoutesBuilder) throws {
        let branding = routes.grouped("branding")
        branding.put(use: update)
        branding.on(.POST, "logo", body: .collect(maxSize: "1mb"), use: uploadLogo)
        branding.delete("logo", use: deleteLogo)
    }

    struct UpdateInput: Content {
        var appName: String?
        var defaultMode: ThemeMode?
        var light: Palette?
        var dark: Palette?
    }

    func update(req: Request) async throws -> Branding.Public {
        let input = try req.content.decode(UpdateInput.self)
        let branding = try await Branding.current(on: req.db)

        if let appName = input.appName {
            let trimmed = appName.trimmingCharacters(in: .whitespacesAndNewlines)
            guard !trimmed.isEmpty, trimmed.count <= 60 else {
                throw Abort(.badRequest, reason: "The app name must be between 1 and 60 characters")
            }
            branding.appName = trimmed
        }
        if let mode = input.defaultMode { branding.defaultMode = mode }
        if let light = input.light { branding.light = try Self.validate(light, theme: "light") }
        if let dark = input.dark { branding.dark = try Self.validate(dark, theme: "dark") }

        try await branding.save(on: req.db)
        return branding.asPublic()
    }

    /// Colours land in a stylesheet, so only a plain hex value is accepted —
    /// nothing that could carry more CSS with it.
    static func validate(_ palette: Palette, theme: String) throws -> Palette {
        Palette(accent: try hex(palette.accent, "\(theme) accent colour"),
                sidebar: try hex(palette.sidebar, "\(theme) navigation colour"))
    }

    static func hex(_ value: String, _ label: String) throws -> String {
        let trimmed = value.trimmingCharacters(in: .whitespaces).lowercased()
        let digits = trimmed.hasPrefix("#") ? String(trimmed.dropFirst()) : trimmed
        guard digits.count == 3 || digits.count == 6,
              digits.allSatisfy({ $0.isHexDigit }) else {
            throw Abort(.badRequest, reason: "The \(label) must be a hex colour such as #1b7f6b")
        }
        return "#" + digits
    }

    struct LogoUpload: Content {
        var file: File
    }

    func uploadLogo(req: Request) async throws -> Branding.Public {
        let upload = try req.content.decode(LogoUpload.self)
        let data = Data(buffer: upload.file.data)
        guard !data.isEmpty else { throw Abort(.badRequest, reason: "The file is empty") }
        guard data.count <= Self.maximumLogoBytes else {
            throw Abort(.payloadTooLarge, reason: "The logo must be under 512 KB")
        }
        guard let type = Self.imageType(of: data) else {
            throw Abort(.badRequest, reason: "The logo must be a PNG, JPEG, GIF, WebP or SVG image")
        }

        let branding = try await Branding.current(on: req.db)
        branding.logo = data
        branding.logoType = type
        try await branding.save(on: req.db)
        return branding.asPublic()
    }

    func deleteLogo(req: Request) async throws -> Branding.Public {
        let branding = try await Branding.current(on: req.db)
        branding.logo = nil
        branding.logoType = nil
        try await branding.save(on: req.db)
        return branding.asPublic()
    }

    /// The uploaded bytes decide the type, not the name or the header the
    /// browser sent, so a mislabelled file cannot be served as something else.
    static func imageType(of data: Data) -> String? {
        func starts(with bytes: [UInt8], at offset: Int = 0) -> Bool {
            guard data.count >= offset + bytes.count else { return false }
            let start = data.index(data.startIndex, offsetBy: offset)
            return Array(data[start..<data.index(start, offsetBy: bytes.count)]) == bytes
        }
        if starts(with: [0x89, 0x50, 0x4E, 0x47]) { return "image/png" }
        if starts(with: [0xFF, 0xD8, 0xFF]) { return "image/jpeg" }
        if starts(with: [0x47, 0x49, 0x46, 0x38]) { return "image/gif" }
        if starts(with: [0x52, 0x49, 0x46, 0x46]), starts(with: [0x57, 0x45, 0x42, 0x50], at: 8) { return "image/webp" }

        // SVG is text, so look for the root element near the top of the file.
        let head = String(decoding: data.prefix(1024), as: UTF8.self).lowercased()
        if head.contains("<svg") { return "image/svg+xml" }
        return nil
    }
}
