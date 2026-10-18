import Fluent
import FluentPostgresDriver
import FluentSQLiteDriver
import Vapor

/// The file a SQLite URL points at, or `nil` when the URL is not SQLite.
///
/// `sqlite://mission-flow.sqlite` is relative to the working directory;
/// `sqlite:///var/lib/mission-flow/db.sqlite` is absolute.
func sqlitePath(from url: String) -> String? {
    guard url.hasPrefix("sqlite:") else { return nil }
    var path = String(url.dropFirst("sqlite:".count))
    if path.hasPrefix("//") { path = String(path.dropFirst(2)) }
    return path.isEmpty ? nil : path
}

/// A reason the app cannot start, said as it is: no status code, no stack.
struct StartupError: Error, CustomStringConvertible {
    let description: String
}

/// SQLite writes its file, and a journal beside it, into the file's folder. A
/// folder this user cannot write to otherwise surfaces as a bare "cantOpen"
/// from deep in the driver — typically a host directory bind-mounted into a
/// container, which Docker creates owned by root.
func requireWritableFolder(for path: String) throws {
    let folder = URL(fileURLWithPath: path).deletingLastPathComponent().path
    guard !FileManager.default.isWritableFile(atPath: folder) else { return }
    throw StartupError(description: """
        Cannot write to \(folder), where the SQLite database \(path) lives. \
        The app runs as user ID \(getuid()). Give that user the folder \
        (for a bind-mounted host folder: sudo chown -R \(getuid()):\(getgid()) <host folder>), \
        use a named volume, or point DATABASE_URL somewhere writable. \
        In Docker, leaving out --user (compose: user:) lets the image fix the folder \
        itself; set PUID and PGID to choose who owns it.
        """)
}

/// Every migration, in order.
///
/// One list, used by the app and by the test harness alike — when they were two
/// lists, a migration added to the app was simply missing under test, and the
/// failure came out as a confusing "no such table".
extension Application {
    func registerMigrations() {
        migrations.add(CreateSchema())
        migrations.add(AddRecordIndexes())
        migrations.add(AddSupportingIndexes())
        migrations.add(CreateRecordCounters())
        migrations.add(CreateSearchIndex())
        migrations.add(CreateBranding())
        migrations.add(CreateViews())
        migrations.add(CreateDashboards())
        migrations.add(AddEventLog())
        migrations.add(AddApiTokens())
        migrations.add(AddFieldHistory())
        migrations.add(AddAuditLog())
        migrations.add(AddAttachments())
        migrations.add(AddDeleteBatches())
        migrations.add(AddRecordComments())
        migrations.add(AddEncryptionCheck())
    }
}

/// SQLite or Postgres, chosen by the installer through `DATABASE_URL`. Unset
/// means SQLite, in a file beside wherever the server was started.
///
/// - `postgres://user:password@host:port/database`
/// - `sqlite://relative/path.sqlite` or `sqlite:///absolute/path.sqlite`
func configureDatabase(_ app: Application, url: String) throws {
    if let path = sqlitePath(from: url) {
        app.logger.info("using SQLite at \(path)")
        try requireWritableFolder(for: path)
        app.databases.use(.sqlite(.file(path)), as: .sqlite)
    } else {
        var config = try SQLPostgresConfiguration(url: url)
        config.coreConfiguration.tls = .disable
        app.databases.use(.postgres(configuration: config), as: .psql)
    }
}

public func configure(_ app: Application) async throws {
    // One place decides the port, so `serve` and `health` cannot disagree
    // about where the server is. A `--port` on the command line still wins,
    // which is what the Vapor serve command does with it.
    app.http.server.configuration.port = HealthCheck.configuredPort()

    let url = Environment.get("DATABASE_URL") ?? "sqlite://mission-flow.sqlite"
    try configureDatabase(app, url: url)

    // A key that is set but too short stops the app here, whatever command runs.
    FieldCipher.shared = try FieldCipher.fromEnvironment()

    app.registerMigrations()

    // Replace the default stack so our error middleware formats every failure.
    app.middleware = .init()
    app.middleware.use(AppErrorMiddleware())
    // Other sites may call the API with an API token, never with the browser's
    // session cookie: allowing credentials for any origin would let any page
    // read the API as whoever is signed in. The web app is served from this
    // origin, so it needs no CORS at all.
    app.middleware.use(CORSMiddleware(configuration: .init(
        allowedOrigin: .all,
        allowedMethods: [.GET, .POST, .PATCH, .PUT, .DELETE, .OPTIONS],
        allowedHeaders: [.accept, .authorization, .contentType, .origin, .xRequestedWith],
        allowCredentials: false
    )), at: .beginning)

    app.asyncCommands.use(SeedCommand(), as: "seed")
    app.asyncCommands.use(ReindexCommand(), as: "reindex")
    app.asyncCommands.use(RekeyCommand(), as: "rekey")

    // After the error and CORS middleware, so a file response still gets the
    // same treatment as any other, and before the router, which never sees a
    // request the web app answers.
    app.serveWebApp(from: Environment.get("WEB_ROOT"))

    app.routes.defaultMaxBodySize = "10mb"
    try routes(app)

    EventRetention.schedule(on: app)
}
