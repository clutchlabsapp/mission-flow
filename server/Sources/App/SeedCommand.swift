import Fluent
import Vapor

/// `swift run App seed` — creates the first admin, two profiles, and a starter
/// nonprofit schema (Organizations, Contacts, Donations). Safe to re-run.
struct SeedCommand: AsyncCommand {
    struct Signature: CommandSignature {
        @Option(name: "email", help: "Admin email (default admin@missionflow.local)")
        var email: String?
        @Option(name: "password", help: "Admin password (default from ADMIN_PASSWORD, else 'changeme123')")
        var password: String?
        @Flag(name: "if-unseeded", help: "Do nothing when the database already has a user, so Compose can run this on every start")
        var ifUnseeded: Bool
    }

    var help: String { "Seeds profiles, an admin user, and a starter object schema" }

    func run(using context: CommandContext, signature: Signature) async throws {
        let db = context.application.db
        let logger = context.application.logger

        // Once anyone exists, the admin may have been renamed or removed on
        // purpose; recreating the default one on every start would undo that.
        if signature.ifUnseeded, try await User.query(on: db).count() > 0 {
            logger.info("already seeded; skipping")
            return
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

        let email = signature.email ?? Environment.get("ADMIN_EMAIL") ?? "admin@missionflow.local"
        let password = signature.password ?? Environment.get("ADMIN_PASSWORD") ?? "changeme123"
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
    }
}
