import Fluent
import Vapor

/// Uploading files to records, listing them, and serving them back.
struct AttachmentController: RouteCollection {
    func boot(routes: any RoutesBuilder) throws {
        let records = routes.grouped("records", ":object", ":id", "attachments")
        records.get(use: list)
        // The cap is enforced twice: here, so an oversized body is refused
        // before it is read, and in the service, which is what the tests hold.
        records.on(.POST, body: .collect(maxSize: "10mb"), use: upload)
        records.delete(":attachmentId", use: detach)

        routes.get("files", ":fileId", use: download)
    }

    // MARK: - Listing

    func list(req: Request) async throws -> [AttachmentService.Listed] {
        let ctx = try req.requireAuth()
        let schema = try await req.metadata.schema(try req.parameters.require("object"))
        let record = try req.parameters.require("id", as: UUID.self)
        return try await AttachmentService(db: req.db, user: ctx).list(schema: schema, record: record)
    }

    // MARK: - Uploading

    struct Upload: Content {
        var file: File
        /// `inline` for a file referred to from the record's own content.
        var role: Attachment.Role?
    }

    func upload(req: Request) async throws -> AttachmentService.Listed {
        let ctx = try req.requireAuth()
        let schema = try await req.metadata.schema(try req.parameters.require("object"))
        let record = try req.parameters.require("id", as: UUID.self)
        let upload = try req.content.decode(Upload.self)
        let service = AttachmentService(db: req.db, user: ctx)

        // One transaction: a stored file with no attachment is an orphan, and
        // an attachment with no file cannot exist at all.
        let (file, existed) = try await req.db.transaction { transaction -> (StoredFile, Bool) in
            let scoped = AttachmentService(db: transaction, user: ctx)
            let before = try await StoredFile.query(on: transaction)
                .filter(\.$sha256 == AttachmentService.digest(of: Data(buffer: upload.file.data)))
                .count()
            let stored = try await scoped.store(
                Data(buffer: upload.file.data),
                filename: upload.file.filename,
                declaredType: upload.file.contentType?.serialize()
            )
            try await scoped.attach(file: stored, to: schema, record: record, role: upload.role ?? .attachment)
            try await ChangeLog(db: transaction, schema: schema).recordAttachment(
                .attached, file: stored, recordID: record, actorID: ctx.userID
            )
            return (stored, before > 0)
        }

        await req.audit(
            AuditAction.fileAttached,
            target: schema.apiName,
            targetID: record.uuidString,
            detail: [
                "filename": .string(file.filename),
                "size": .number(Double(file.size)),
                "sha256": .string(file.sha256),
                // Worth knowing: no new bytes were stored, the file was already
                // here on something else.
                "deduplicated": .bool(existed),
            ]
        )

        let listed = try await service.list(schema: schema, record: record)
        guard let created = listed.first(where: { $0.fileId == file.id }) else {
            throw Abort(.internalServerError, reason: "The file was stored but could not be read back")
        }
        return created
    }

    // MARK: - Detaching

    func detach(req: Request) async throws -> HTTPStatus {
        let ctx = try req.requireAuth()
        let schema = try await req.metadata.schema(try req.parameters.require("object"))
        let record = try req.parameters.require("id", as: UUID.self)
        let id = try req.parameters.require("attachmentId", as: UUID.self)

        guard let attachment = try await Attachment.find(id, on: req.db),
              attachment.recordID == record, attachment.objectApiName == schema.apiName else {
            throw Abort(.notFound, reason: "Attachment not found")
        }
        guard let file = try await StoredFile.find(attachment.$file.id, on: req.db) else {
            throw Abort(.notFound, reason: "File not found")
        }

        try await req.db.transaction { transaction in
            try await AttachmentService(db: transaction, user: ctx).detach(attachment, schema: schema)
            try await ChangeLog(db: transaction, schema: schema).recordAttachment(
                .detached, file: file, recordID: record, actorID: ctx.userID
            )
        }

        await req.audit(
            AuditAction.fileDetached,
            target: schema.apiName,
            targetID: record.uuidString,
            detail: ["filename": .string(file.filename), "sha256": .string(file.sha256)]
        )
        return .noContent
    }

    // MARK: - Downloading

    func download(req: Request) async throws -> Response {
        let ctx = try req.requireAuth()
        let id = try req.parameters.require("fileId", as: UUID.self)
        guard let file = try await StoredFile.find(id, on: req.db) else {
            throw Abort(.notFound, reason: "File not found")
        }
        // A file is not its own permission: it is readable because a record it
        // is attached to is.
        guard try await AttachmentService(db: req.db, user: ctx).readable(file) else {
            throw Abort(.notFound, reason: "File not found")
        }

        var headers = HTTPHeaders()
        headers.replaceOrAdd(name: .contentType, value: file.contentType)
        // The hash is the content, so it is the perfect ETag — and a file's
        // bytes never change, so it can be cached hard. Private: another
        // person's browser must not serve it from a shared cache.
        headers.replaceOrAdd(name: .eTag, value: "\"\(file.sha256)\"")
        headers.replaceOrAdd(name: .cacheControl, value: "private, max-age=31536000, immutable")
        headers.replaceOrAdd(name: .xContentTypeOptions, value: "nosniff")
        // An uploaded SVG or HTML is markup the browser would otherwise run.
        headers.replaceOrAdd(name: .contentSecurityPolicy, value: "default-src 'none'; style-src 'unsafe-inline'; sandbox")
        headers.replaceOrAdd(name: .contentDisposition, value: "\(Self.disposition(file.contentType)); filename=\"\(file.filename)\"")

        if req.headers.first(name: .ifNoneMatch)?.contains(file.sha256) == true {
            return Response(status: .notModified, headers: headers)
        }
        return Response(status: .ok, headers: headers, body: .init(data: file.bytes))
    }

    /// Images and PDFs are worth showing in place; everything else is a
    /// download, so a spreadsheet never renders as a page.
    private static func disposition(_ contentType: String) -> String {
        let inline = ["image/png", "image/jpeg", "image/gif", "image/webp", "application/pdf"]
        return inline.contains(contentType) ? "inline" : "attachment"
    }
}
