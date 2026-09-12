import Foundation
import NIOCore
import NIOHTTP1
import NIOPosix

/// The container's health check, run by the binary itself.
///
/// A `curl` in the image would do the same job, but it arrives with a TLS and
/// Kerberos stack the app never calls — nineteen packages whose advisories
/// someone then has to triage — and it hard-codes the port in the Dockerfile,
/// where it drifts from the one the server was told to listen on. Here the
/// check reads the same setting the server does.
///
/// Deliberately shallow: it asks whether this process is answering HTTP, not
/// whether the database is up. A check that fails on a database blip turns the
/// blip into a restart loop.
enum HealthCheck {
    static let commandName = "health"

    /// Both halves read this, so they cannot disagree about where the server is.
    static func configuredPort(_ environment: [String: String] = ProcessInfo.processInfo.environment) -> Int {
        environment["PORT"].flatMap(Int.init) ?? 8080
    }

    struct Options {
        var host = "127.0.0.1"
        var port = configuredPort()
        var timeout = TimeAmount.seconds(3)

        /// `health --port 9000`, for a check pointed somewhere unusual.
        init(arguments: [String] = []) {
            var index = arguments.startIndex
            while index < arguments.endIndex {
                let argument = arguments[index]
                let value = arguments.index(after: index) < arguments.endIndex
                    ? arguments[arguments.index(after: index)] : nil
                switch argument {
                case "--port", "-p": if let value, let port = Int(value) { self.port = port }
                case "--host", "-H": if let value { host = value }
                default: break
                }
                index = arguments.index(after: index)
            }
        }
    }

    /// A process exit code: 0 when the server answered 200, 1 otherwise —
    /// which is exactly what `HEALTHCHECK` reads.
    static func run(arguments: [String] = []) -> Int32 {
        let options = Options(arguments: arguments)
        do {
            let status = try request(options)
            guard status == .ok else {
                FileHandle.standardError.write(Data("health: \(options.host):\(options.port) answered \(status.code)\n".utf8))
                return 1
            }
            return 0
        } catch {
            FileHandle.standardError.write(Data("health: \(options.host):\(options.port) unreachable (\(error))\n".utf8))
            return 1
        }
    }

    private static func request(_ options: Options) throws -> HTTPResponseStatus {
        let group = MultiThreadedEventLoopGroup(numberOfThreads: 1)
        defer { try? group.syncShutdownGracefully() }

        let answered = group.next().makePromise(of: HTTPResponseStatus.self)
        let bootstrap = ClientBootstrap(group: group)
            .connectTimeout(options.timeout)
            .channelInitializer { channel in
                channel.pipeline.addHTTPClientHandlers().flatMapThrowing {
                    try channel.pipeline.syncOperations.addHandler(ResponseHandler(answered: answered))
                }
            }

        let channel: any Channel
        do {
            channel = try bootstrap.connect(host: options.host, port: options.port).wait()
        } catch {
            // Nothing is listening — the ordinary case while a container is
            // still starting. The promise is settled before it is dropped,
            // because a promise that goes out of scope uncompleted traps.
            answered.fail(error)
            throw error
        }
        // Nothing may hang here: a check that never returns looks to Docker
        // like a check that is still running.
        let deadline = channel.eventLoop.scheduleTask(deadline: .now() + options.timeout) {
            answered.fail(HealthError.timedOut)
            channel.close(promise: nil)
        }
        defer { deadline.cancel() }

        var request = HTTPRequestHead(version: .http1_1, method: .GET, uri: "/health")
        request.headers.add(name: "Host", value: "\(options.host):\(options.port)")
        // One request per process, so there is no connection worth keeping.
        request.headers.add(name: "Connection", value: "close")
        channel.write(HTTPClientRequestPart.head(request), promise: nil)
        channel.writeAndFlush(HTTPClientRequestPart.end(nil), promise: nil)

        return try answered.futureResult.wait()
    }

    enum HealthError: Error, CustomStringConvertible {
        case timedOut
        case noResponse

        var description: String {
            switch self {
            case .timedOut: return "timed out"
            case .noResponse: return "closed without responding"
            }
        }
    }

    /// Everything here runs on the one event loop the check owns, so the
    /// `settled` flag needs no locking — and it is what keeps the promise from
    /// being completed twice, which would trap.
    private final class ResponseHandler: ChannelInboundHandler {
        typealias InboundIn = HTTPClientResponsePart

        private let answered: EventLoopPromise<HTTPResponseStatus>
        private var status: HTTPResponseStatus?
        private var settled = false

        init(answered: EventLoopPromise<HTTPResponseStatus>) {
            self.answered = answered
        }

        func channelRead(context: ChannelHandlerContext, data: NIOAny) {
            switch unwrapInboundIn(data) {
            case .head(let head):
                status = head.status
            case .body:
                // The body says `{"status":"ok"}`, but the status line is what
                // decides; reading the body only risks disagreeing with it.
                break
            case .end:
                if let status { settle(.success(status)) }
                context.close(promise: nil)
            }
        }

        func errorCaught(context: ChannelHandlerContext, error: any Error) {
            settle(.failure(error))
            context.close(promise: nil)
        }

        /// The server hung up. That is a failed check unless the response had
        /// already arrived, in which case this is just the close that follows.
        func channelInactive(context: ChannelHandlerContext) {
            settle(.failure(HealthError.noResponse))
        }

        private func settle(_ result: Result<HTTPResponseStatus, any Error>) {
            guard !settled else { return }
            settled = true
            answered.completeWith(result)
        }
    }
}
