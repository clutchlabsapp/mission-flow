import Fluent
import FluentPostgresDriver
import FluentSQLiteDriver
import Vapor
import XCTest
@testable import App

/// Which database a test is running against.
enum TestDriver: String, CaseIterable {
    case sqlite
    case postgres
}

/// A configured application with migrations applied, for tests that need a real
/// database rather than a stub.
///
/// SQLite always runs — it needs nothing installed. Postgres runs when
/// `TEST_DATABASE_URL` points at one, and is skipped otherwise so the suite
/// still works on a machine without it.
final class DatabaseHarness {
    let app: Application
    let driver: TestDriver
    private let storePath: String?

    var db: Database { app.db }

    static func postgresURL() -> String? {
        Environment.get("TEST_DATABASE_URL")
    }

    static func available() -> [TestDriver] {
        postgresURL() == nil ? [.sqlite] : TestDriver.allCases
    }

    init(driver: TestDriver) async throws {
        self.driver = driver
        app = try await Application.make(.testing)

        switch driver {
        case .sqlite:
            // A file rather than :memory:, so every pooled connection sees the
            // same database.
            let path = FileManager.default.temporaryDirectory
                .appendingPathComponent("mission-flow-test-\(UUID().uuidString).sqlite").path
            storePath = path
            app.databases.use(.sqlite(.file(path)), as: .sqlite)
        case .postgres:
            storePath = nil
            var config = try SQLPostgresConfiguration(url: Self.postgresURL()!)
            config.coreConfiguration.tls = .disable
            app.databases.use(.postgres(configuration: config), as: .psql)
        }

        app.migrations.add(CreateSchema())
        app.migrations.add(AddRecordIndexes())
        app.migrations.add(AddSupportingIndexes())
        app.migrations.add(CreateRecordCounters())
        app.migrations.add(CreateSearchIndex())
        app.migrations.add(CreateBranding())
        app.migrations.add(CreateViews())
        app.migrations.add(CreateDashboards())
        try await app.autoMigrate()
    }

    func shutdown() async throws {
        if driver == .postgres {
            try await app.autoRevert()
        }
        try await app.asyncShutdown()
        if let storePath {
            try? FileManager.default.removeItem(atPath: storePath)
        }
    }

    // MARK: - Fixtures

    @discardableResult
    func define(_ schema: ObjectSchema) async throws -> ObjectDefinition {
        let definition = ObjectDefinition(objectSchema: schema)
        try await definition.save(on: db)
        return definition
    }

    func makeUser(email: String = "tester@example.org", isAdmin: Bool = true,
                  permissions: PermissionSet = PermissionSet(),
                  profileID: UUID? = nil) async throws -> AuthContext {
        let user = User(email: email, passwordHash: "x", name: "Tester", isAdmin: isAdmin)
        try await user.save(on: db)
        return AuthContext(
            userID: try user.requireID(), name: user.name, email: user.email,
            isAdmin: isAdmin, profileID: profileID, permissions: permissions
        )
    }

    func records(_ user: AuthContext) -> RecordService {
        RecordService(db: db, user: user)
    }
}

/// Base class that runs each test body once per available database.
class DualDriverTestCase: XCTestCase {
    /// Runs `body` against every database this machine can test, reporting
    /// which one failed when they disagree.
    func forEachDatabase(
        file: StaticString = #filePath, line: UInt = #line,
        _ body: (DatabaseHarness) async throws -> Void
    ) async throws {
        for driver in DatabaseHarness.available() {
            let harness = try await DatabaseHarness(driver: driver)
            do {
                try await body(harness)
            } catch {
                try? await harness.shutdown()
                XCTFail("[\(driver.rawValue)] \(error)", file: file, line: line)
                continue
            }
            try await harness.shutdown()
        }
    }
}
