import XCTVapor
import XCTest
@testable import App

/// Serving the built web app from the API process.
final class WebAppMiddlewareTests: XCTestCase {
    private var root: String!
    private var app: Application!

    override func setUp() async throws {
        root = FileManager.default.temporaryDirectory
            .appendingPathComponent("mission-flow-web-\(UUID().uuidString)").path
        try FileManager.default.createDirectory(atPath: root + "/assets", withIntermediateDirectories: true)
        try "<!doctype html><title>Mission Flow</title>".write(toFile: root + "/index.html", atomically: true, encoding: .utf8)

        // A hashed asset, with both pre-compressed variants beside it.
        try String(repeating: "console.log('x');\n", count: 200)
            .write(toFile: root + "/assets/app-abc123.js", atomically: true, encoding: .utf8)
        try "BROTLI".write(toFile: root + "/assets/app-abc123.js.br", atomically: true, encoding: .utf8)
        try "GZIPPED".write(toFile: root + "/assets/app-abc123.js.gz", atomically: true, encoding: .utf8)

        // An asset with no variants, to prove the identity path still works.
        try "body{}".write(toFile: root + "/assets/plain-def456.css", atomically: true, encoding: .utf8)

        app = try await Application.make(.testing)
        // The app's own stack: error middleware first, so an unmatched route
        // comes back as a 404 response rather than a thrown error.
        app.middleware = .init()
        app.middleware.use(AppErrorMiddleware())
        app.serveWebApp(from: root)
        app.get("health") { _ in ["status": "ok"] }
        app.get("api", "records") { _ in ["records": [String]()] }
    }

    override func tearDown() async throws {
        try await app.asyncShutdown()
        try? FileManager.default.removeItem(atPath: root)
    }

    private func get(_ path: String, accepting encoding: String? = nil) async throws -> XCTHTTPResponse {
        var headers = HTTPHeaders()
        if let encoding { headers.add(name: .acceptEncoding, value: encoding) }
        var captured: XCTHTTPResponse!
        try await app.test(.GET, path, headers: headers) { captured = $0 }
        return captured
    }

    func testServesTheEntryPoint() async throws {
        let response = try await get("/")
        XCTAssertEqual(response.status, .ok)
        XCTAssertContains(response.body.string, "Mission Flow")
    }

    /// A link inside the build that points outside it is not a way out of the
    /// build: standardizing a path resolves `..` but not links, so the check
    /// follows links before comparing.
    func testASymlinkOutOfTheBuildIsRefused() async throws {
        let secret = FileManager.default.temporaryDirectory
            .appendingPathComponent("mission-flow-secret-\(UUID().uuidString).txt").path
        try "the private key".write(toFile: secret, atomically: true, encoding: .utf8)
        defer { try? FileManager.default.removeItem(atPath: secret) }
        try FileManager.default.createSymbolicLink(atPath: root + "/escape.txt", withDestinationPath: secret)

        let response = try await get("/escape.txt")
        XCTAssertFalse(response.body.string.contains("the private key"), "served a file from outside the build")
        // It falls back to the app, the same as any path that names no file
        // inside the build.
        XCTAssertContains(response.body.string, "Mission Flow")
    }

    /// A build file that is gone is gone. Falling back to the app's HTML would
    /// hand a browser a document where it asked for a script, which it reports
    /// as a syntax error in a file that does not exist any more.
    func testAMissingBuildFileIsNotFoundRatherThanTheApp() async throws {
        let response = try await get("/assets/gone-after-a-deploy.js")
        XCTAssertEqual(response.status, .notFound)
        XCTAssertFalse(response.body.string.contains("Mission Flow"))
    }

    /// A deep link typed or refreshed in the browser is the app's, not a 404.
    func testUnknownPathsFallBackToTheApp() async throws {
        let response = try await get("/o/person/some-uuid/edit")
        XCTAssertEqual(response.status, .ok)
        XCTAssertContains(response.body.string, "Mission Flow")
        XCTAssertEqual(response.headers.cacheControl?.noCache, true)
    }

    /// The fallback must stop at the API, or a mistyped endpoint answers with a
    /// page instead of an error and every client misreads it.
    func testApiPathsAreNeverAnsweredWithThePage() async throws {
        let missing = try await get("/api/nope")
        XCTAssertEqual(missing.status, .notFound)
        XCTAssertFalse(missing.body.string.contains("<!doctype html>"))

        let real = try await get("/api/records")
        XCTAssertEqual(real.status, .ok)
        XCTAssertContains(real.body.string, "records")

        let health = try await get("/health")
        XCTAssertEqual(health.status, .ok)
        XCTAssertContains(health.body.string, "ok")
    }

    func testPrefersBrotliThenGzipThenTheFileItself() async throws {
        let brotli = try await get("/assets/app-abc123.js", accepting: "gzip, deflate, br")
        XCTAssertEqual(brotli.headers.first(name: .contentEncoding), "br")
        XCTAssertEqual(brotli.body.string, "BROTLI")

        // What a browser sends over plain HTTP, where `br` is never offered.
        let gzipped = try await get("/assets/app-abc123.js", accepting: "gzip, deflate")
        XCTAssertEqual(gzipped.headers.first(name: .contentEncoding), "gzip")
        XCTAssertEqual(gzipped.body.string, "GZIPPED")

        let plain = try await get("/assets/app-abc123.js")
        XCTAssertNil(plain.headers.first(name: .contentEncoding))
        XCTAssertContains(plain.body.string, "console.log")
    }

    func testAnEncodingRefusedWithQZeroIsNotUsed() async throws {
        let response = try await get("/assets/app-abc123.js", accepting: "br;q=0, gzip")
        XCTAssertEqual(response.headers.first(name: .contentEncoding), "gzip")
    }

    func testAMissingVariantFallsBackToTheFile() async throws {
        let response = try await get("/assets/plain-def456.css", accepting: "br, gzip")
        XCTAssertNil(response.headers.first(name: .contentEncoding))
        XCTAssertEqual(response.body.string, "body{}")
    }

    /// The encoded file is still JavaScript, and the browser has to be told so.
    func testEncodedFilesKeepTheOriginalContentType() async throws {
        let response = try await get("/assets/app-abc123.js", accepting: "br")
        XCTAssertEqual(response.headers.contentType?.type, "application")
        XCTAssertContains(response.headers.contentType?.subType ?? "", "javascript")
    }

    func testAlwaysVariesOnAcceptEncoding() async throws {
        // Even uncompressed: a shared cache must not hand this to a client that
        // would have been given brotli.
        let plain = try await get("/assets/plain-def456.css")
        XCTAssertEqual(plain.headers.first(name: .vary), "Accept-Encoding")
        let encoded = try await get("/assets/app-abc123.js", accepting: "br")
        XCTAssertEqual(encoded.headers.first(name: .vary), "Accept-Encoding")
    }

    func testHashedAssetsAreImmutableAndThePageIsNot() async throws {
        let asset = try await get("/assets/app-abc123.js")
        XCTAssertEqual(asset.headers.first(name: .cacheControl), "public, max-age=31536000, immutable")

        // index.html carries the asset names, so caching it hard would pin
        // everyone to the deploy they first loaded.
        let page = try await get("/index.html")
        XCTAssertEqual(page.headers.first(name: .cacheControl), "no-cache")
    }

    func testRefusesToServeAnythingOutsideTheBuild() async throws {
        for path in ["/../../etc/passwd", "/assets/../../etc/passwd", "/%2e%2e/%2e%2e/etc/passwd"] {
            let response = try await get(path)
            XCTAssertFalse(response.body.string.contains("root:"), "\(path) escaped the build directory")
        }
    }

    /// Nothing built means the API alone, rather than a server that answers
    /// every path with a blank page.
    func testAnUnbuiltDirectoryIsNotServed() async throws {
        let bare = try await Application.make(.testing)
        bare.middleware = .init()
        bare.middleware.use(AppErrorMiddleware())
        bare.serveWebApp(from: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString).path)
        bare.get("health") { _ in ["status": "ok"] }
        try await bare.test(.GET, "/anything") { XCTAssertEqual($0.status, .notFound) }
        try await bare.asyncShutdown()
    }
}
