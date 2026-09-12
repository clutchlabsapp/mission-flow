import Fluent
import Vapor

func routes(_ app: Application) throws {
    app.get("health") { _ in ["status": "ok"] }

    let api = app.grouped("api").grouped(SessionAuthMiddleware())
    try api.register(collection: AuthController())
    // The login screen carries the logo, so branding is readable signed out.
    try api.register(collection: BrandingController())

    let secured = api.grouped(RequireAuthMiddleware())
    try secured.register(collection: MetadataController())
    try secured.register(collection: RecordController())
    try secured.register(collection: ViewController())
    try secured.register(collection: DashboardController())

    let admin = secured.grouped("admin").grouped(RequireAdminMiddleware())
    try admin.register(collection: AdminObjectController())
    try admin.register(collection: AdminLayoutController())
    try admin.register(collection: AdminUserController())
    try admin.register(collection: AdminBrandingController())
}
