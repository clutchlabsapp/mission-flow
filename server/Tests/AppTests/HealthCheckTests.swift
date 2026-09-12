import NIOHTTP1
import XCTVapor
import XCTest
@testable import App

/// The container's health check, which is the binary asking itself whether it
/// is answering HTTP.
final class HealthCheckTests: XCTestCase {
    private var app: Application!
    private var port: Int!

    /// A real server on a real port: the check opens a socket, so a stubbed
    /// one would prove nothing about it.
    private func start(_ configure: (Application) -> Void) async throws {
        // The test runner's own arguments are on the command line, and Vapor
        // would try to read them as a command.
        var environment = Environment.testing
        environment.arguments = ["vapor"]
        app = try await Application.make(environment)
        app.http.server.configuration.hostname = "127.0.0.1"
        // 0 asks the operating system for a free port, so tests never collide.
        app.http.server.configuration.port = 0
        configure(app)
        try await app.startup()
        port = app.http.server.shared.localAddress?.port
    }

    override func tearDown() async throws {
        if let app { try await app.asyncShutdown() }
        app = nil
    }

    func testPassesWhenTheServerAnswers() async throws {
        try await start { $0.get("health") { _ in ["status": "ok"] } }
        let code = HealthCheck.run(arguments: ["--port", String(port)])
        XCTAssertEqual(code, 0)
    }

    /// A server that is up but broken is not healthy.
    func testFailsOnAnythingButTwoHundred() async throws {
        try await start { app in
            app.get("health") { _ -> Response in Response(status: .serviceUnavailable) }
        }
        XCTAssertEqual(HealthCheck.run(arguments: ["--port", String(port)]), 1)
    }

    /// Nothing listening: the ordinary case while a container is starting.
    func testFailsWhenNothingIsListening() {
        // Port 1 needs privileges to bind, so nothing of ours can be on it.
        XCTAssertEqual(HealthCheck.run(arguments: ["--port", "1"]), 1)
    }

    /// The check and the server read the same setting, which is the point of
    /// having it in the binary rather than in the Dockerfile.
    func testThePortComesFromOnePlace() {
        XCTAssertEqual(HealthCheck.configuredPort([:]), 8080, "the default both halves fall back to")
        XCTAssertEqual(HealthCheck.configuredPort(["PORT": "9000"]), 9000)
        XCTAssertEqual(HealthCheck.configuredPort(["PORT": "not a port"]), 8080)
        XCTAssertEqual(HealthCheck.Options(arguments: ["--port", "1234"]).port, 1234, "and an argument still wins")
    }
}
