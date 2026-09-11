import Fluent
import FluentPostgresDriver
import Vapor

public func configure(_ app: Application) async throws {
    let url = Environment.get("DATABASE_URL") ?? "postgres://missionflow:missionflow@localhost:5433/missionflow"
    var config = try SQLPostgresConfiguration(url: url)
    config.coreConfiguration.tls = .disable
    app.databases.use(.postgres(configuration: config), as: .psql)

    app.migrations.add(CreateSchema())
    app.migrations.add(AddEventLog())
    app.migrations.add(AddApiTokens())
    app.migrations.add(AddFieldHistory())
    app.migrations.add(AddAuditLog())

    // Replace the default stack so our error middleware formats every failure.
    app.middleware = .init()
    app.middleware.use(AppErrorMiddleware())
    app.middleware.use(CORSMiddleware(configuration: .init(
        allowedOrigin: .originBased,
        allowedMethods: [.GET, .POST, .PATCH, .PUT, .DELETE, .OPTIONS],
        allowedHeaders: [.accept, .authorization, .contentType, .origin, .xRequestedWith],
        allowCredentials: true
    )), at: .beginning)

    app.asyncCommands.use(SeedCommand(), as: "seed")

    app.routes.defaultMaxBodySize = "10mb"
    try routes(app)

    EventRetention.schedule(on: app)
}
