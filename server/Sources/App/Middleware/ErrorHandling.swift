import Vapor

/// Replaces Vapor's default error middleware so validation failures carry the
/// per-field errors the UI needs to highlight inputs.
struct AppErrorMiddleware: AsyncMiddleware {
    struct ErrorResponse: Content {
        let error: Bool
        let reason: String
        let errors: [FieldError]
    }

    func respond(to request: Request, chainingTo next: AsyncResponder) async throws -> Response {
        do {
            return try await next.respond(to: request)
        } catch {
            let status: HTTPResponseStatus
            let reason: String
            var fieldErrors: [FieldError] = []

            switch error {
            case let failure as ValidationFailure:
                status = failure.status
                reason = failure.reason
                fieldErrors = failure.errors
            case let abort as AbortError:
                status = abort.status
                reason = abort.reason
            default:
                status = .internalServerError
                reason = request.application.environment.isRelease ? "Something went wrong." : String(describing: error)
            }

            if status == .internalServerError {
                request.logger.report(error: error)
            }

            let response = Response(status: status, headers: ["content-type": "application/json; charset=utf-8"])
            response.body = .init(
                buffer: try JSONEncoder().encodeAsByteBuffer(
                    ErrorResponse(error: true, reason: reason, errors: fieldErrors),
                    allocator: request.byteBufferAllocator
                )
            )
            return response
        }
    }
}
