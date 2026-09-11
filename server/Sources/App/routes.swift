import Fluent
import Vapor

func routes(_ app: Application) throws {
    app.get("health") { _ in ["status": "ok"] }

    let api = app.grouped("api").grouped(AuthenticationMiddleware())
    try api.register(collection: AuthController())

    let secured = api.grouped(RequireAuthMiddleware())
    try secured.register(collection: MetadataController())
    try secured.register(collection: RecordController())
    try secured.register(collection: ReportController())
    try secured.register(collection: EventController())
    try secured.register(collection: HistoryController())

    let admin = secured.grouped("admin").grouped(RequireAdminMiddleware())
    try admin.register(collection: AdminObjectController())
    try admin.register(collection: AdminLayoutController())
    try admin.register(collection: AdminUserController())
    try admin.register(collection: AdminTokenController())
    try admin.register(collection: AdminAuditController())
}
