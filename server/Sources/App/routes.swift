import Fluent
import Vapor

func routes(_ app: Application) throws {
    app.get("health") { _ in ["status": "ok"] }

    let api = app.grouped("api").grouped(AuthenticationMiddleware())
    try api.register(collection: AuthController())
    // The login screen carries the logo, so branding is readable signed out.
    try api.register(collection: BrandingController())

    let secured = api.grouped(RequireAuthMiddleware())
    try secured.register(collection: MetadataController())
    try secured.register(collection: RecordController())
    try secured.register(collection: ViewController())
    try secured.register(collection: DashboardController())
    try secured.register(collection: EventController())
    try secured.register(collection: HistoryController())
    try secured.register(collection: AttachmentController())
    try secured.register(collection: CommentController())

    let admin = secured.grouped("admin").grouped(RequireAdminMiddleware())
    try admin.register(collection: AdminObjectController())
    try admin.register(collection: AdminLayoutController())
    try admin.register(collection: AdminUserController())
    try admin.register(collection: AdminBrandingController())
    try admin.register(collection: AdminTokenController())
    try admin.register(collection: AdminAuditController())
    try admin.register(collection: AdminRecycleBinController())
    try admin.register(collection: AdminImportController())
}
