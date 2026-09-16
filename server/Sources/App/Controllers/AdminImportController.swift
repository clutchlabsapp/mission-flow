import Fluent
import Vapor

/// Loading a file of records into an object. Administrators only: an import
/// writes to every field at once, including ones a profile would not normally
/// allow, and can update thousands of records in a stroke.
struct AdminImportController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let imports = routes.grouped("import")
        // The cap matches an attachment's: enough for a migration off a
        // spreadsheet, and small enough to hold in memory while it runs.
        imports.on(.POST, ":object", "preview", body: .collect(maxSize: "10mb"), use: preview)
        imports.on(.POST, ":object", "run", body: .collect(maxSize: "10mb"), use: run)
    }

    struct Upload: Content {
        var file: File
        var hasHeader: Bool?
    }

    func preview(req: Request) async throws -> ImportService.Preview {
        _ = try req.requireAuth()
        let schema = try await req.metadata.schema(try req.parameters.require("object"))
        let upload = try req.content.decode(Upload.self)
        let rows = try Self.rows(from: upload.file)
        return ImportService.preview(rows: rows, hasHeader: upload.hasHeader ?? true, schema: schema)
    }

    struct Run: Content {
        var file: File
        /// JSON, because this arrives as multipart alongside the file.
        var mapping: String
        var dryRun: Bool?
    }

    func run(req: Request) async throws -> ImportService.Result {
        let ctx = try req.requireAuth()
        let schema = try await req.metadata.schema(try req.parameters.require("object"))
        let upload = try req.content.decode(Run.self)
        let mapping = try JSONDecoder().decode(ImportService.Mapping.self, from: Data(upload.mapping.utf8))
        let rows = try Self.rows(from: upload.file)
        let dryRun = upload.dryRun ?? false

        let result = try await ImportService(db: req.db, user: ctx, schema: schema)
            .run(rows: rows, mapping: mapping, dryRun: dryRun)

        // A check changes nothing, so only a real import is worth recording.
        if !dryRun {
            await req.audit(
                AuditAction.dataImported,
                target: schema.apiName,
                detail: [
                    "filename": .string(upload.file.filename),
                    "created": .number(Double(result.created)),
                    "updated": .number(Double(result.updated)),
                    "failed": .number(Double(result.failed)),
                ]
            )
        }
        return result
    }

    /// One place decides what a file contains, so preview and run can never
    /// read it differently.
    static func rows(from file: File) throws -> [[String]] {
        guard let text = DelimitedFile.text(from: Data(buffer: file.data)) else {
            throw Abort(.badRequest, reason: "This file is not text the app can read")
        }
        let rows = DelimitedFile.rows(from: text, separator: DelimitedFile.guessSeparator(in: text))
        guard !rows.isEmpty else { throw Abort(.badRequest, reason: "This file has no rows") }
        return rows
    }
}
