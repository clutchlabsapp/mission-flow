import Fluent
import Vapor

/// `App seed` — creates the first admin, two profiles, and the starter schema.
/// Safe to re-run: it only adds what is missing. `serve` does this by itself on
/// a database with no users, so this is for adding back starter objects later.
struct SeedCommand: AsyncCommand {
    struct Signature: CommandSignature {
        @Option(name: "email", help: "Admin email (default admin@missionflow.local)")
        var email: String?
        @Option(name: "password", help: "Admin password (default from ADMIN_PASSWORD, else 'changeme123')")
        var password: String?
        @Flag(name: "if-unseeded", help: "Do nothing when the database already has a user")
        var ifUnseeded: Bool
    }

    var help: String { "Seeds profiles, an admin user, and a starter object schema" }

    func run(using context: CommandContext, signature: Signature) async throws {
        try await Seeder(db: context.application.db, logger: context.application.logger)
            .run(email: signature.email, password: signature.password, onlyIfEmpty: signature.ifUnseeded)
    }
}

/// The starter schema, layouts, profiles and first administrator. Used by the
/// `seed` command, and by `serve` on a database with no users yet.
struct Seeder {
    let db: Database
    let logger: Logger

    /// Adds whatever is missing, so it is safe to run again.
    /// - Returns: whether anything ran (false when `onlyIfEmpty` found users).
    @discardableResult
    func run(email: String? = nil, password: String? = nil, onlyIfEmpty: Bool = false) async throws -> Bool {
        // Once anyone exists, the admin may have been renamed or removed on
        // purpose; recreating the default one on every start would undo that.
        if onlyIfEmpty, try await User.query(on: db).count() > 0 {
            logger.info("database already has users; not loading the starter data")
            return false
        }

        for schema in SeedData.objects {
            if try await ObjectDefinition.query(on: db).filter(\.$apiName == schema.apiName).count() == 0 {
                try await ObjectDefinition(objectSchema: schema).save(on: db)
                logger.info("seeded object \(schema.apiName)")
            }
        }

        try await RecordIndexService(db: db, logger: logger).syncAll()
        try await SearchIndexService(db: db, logger: logger).rebuildAll()

        for (objectApiName, layout) in SeedData.layouts {
            if try await PageLayout.query(on: db).filter(\.$objectApiName == objectApiName).count() == 0 {
                try await PageLayout(objectApiName: objectApiName, name: "\(objectApiName) Layout", isDefault: true, definition: layout).save(on: db)
            }
        }

        try await DefaultViewService.ensureAll(on: db)

        var standardProfileID: UUID?
        for profile in SeedData.profiles {
            if let existing = try await Profile.query(on: db).filter(\.$name == profile.name).first() {
                if profile.name == "Standard User" { standardProfileID = existing.id }
                continue
            }
            try await profile.save(on: db)
            if profile.name == "Standard User" { standardProfileID = profile.id }
            logger.info("seeded profile \(profile.name)")
        }

        let email = email ?? Environment.get("ADMIN_EMAIL") ?? "admin@missionflow.local"
        let password = password ?? Environment.get("ADMIN_PASSWORD") ?? "changeme123"
        if try await User.query(on: db).filter(\.$email == email.lowercased()).count() == 0 {
            try await User(
                email: email,
                passwordHash: try Bcrypt.hash(password),
                name: "Administrator",
                isAdmin: true,
                profileID: standardProfileID
            ).save(on: db)
            logger.info("seeded admin \(email) (password: \(password))")
        } else {
            logger.info("admin \(email) already exists")
        }
        return true
    }
}

extension Application {
    /// What `serve` does before it listens: bring the tables up to date, check
    /// the encryption key against any encrypted fields, and on a brand-new
    /// database load the starter schema and first administrator
    /// (from ADMIN_EMAIL and ADMIN_PASSWORD). A container's first start is
    /// therefore all it takes; later starts only apply new migrations.
    func prepareDatabase() async throws {
        try await autoMigrate()
        try await verifyEncryption()
        if try await Seeder(db: db, logger: logger).run(onlyIfEmpty: true) {
            // A notice, so it shows at production's log level, where the
            // details above do not. The password stays out of it.
            let email = Environment.get("ADMIN_EMAIL") ?? "admin@missionflow.local"
            logger.notice("New database: loaded the starter schema and created the administrator \(email)")
        }
    }
}
