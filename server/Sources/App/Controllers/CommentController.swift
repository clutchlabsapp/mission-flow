import Fluent
import Vapor

/// The comment feed on a record.
struct CommentController: RouteCollection {
    func boot(routes: any RoutesBuilder) throws {
        let comments = routes.grouped("records", ":object", ":id", "comments")
        comments.get(use: list)
        comments.post(use: post)
        comments.delete(":commentId", use: delete)
    }

    func list(req: Request) async throws -> [CommentService.Listed] {
        let (service, schema, record) = try await scope(req)
        return try await service.feed(schema: schema, record: record)
    }

    struct Input: Content {
        let body: String
    }

    func post(req: Request) async throws -> CommentService.Listed {
        let (service, schema, record) = try await scope(req)
        let input = try req.content.decode(Input.self)
        let comment = try await service.post(schema: schema, record: record, body: input.body)
        let id = try comment.requireID()
        guard let listed = try await service.feed(schema: schema, record: record).first(where: { $0.id == id }) else {
            throw Abort(.internalServerError, reason: "The comment was saved but could not be read back")
        }
        return listed
    }

    func delete(req: Request) async throws -> HTTPStatus {
        let (service, schema, record) = try await scope(req)
        let id = try req.parameters.require("commentId", as: UUID.self)
        try await service.delete(schema: schema, record: record, comment: id)
        return .noContent
    }

    private func scope(_ req: Request) async throws -> (CommentService, ObjectSchema, UUID) {
        let ctx = try req.requireAuth()
        let schema = try await req.metadata.schema(try req.parameters.require("object"))
        let record = try req.parameters.require("id", as: UUID.self)
        return (CommentService(db: req.db, user: ctx), schema, record)
    }
}
