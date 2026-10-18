import Vapor
import Logging

@main
enum Entrypoint {
    static func main() async throws {
        // Before anything else. The health check runs every few seconds inside
        // the container, and booting the application to answer it would open a
        // database pool each time.
        if CommandLine.arguments.dropFirst().first == HealthCheck.commandName {
            exit(HealthCheck.run(arguments: Array(CommandLine.arguments.dropFirst(2))))
        }
        if CommandLine.arguments.dropFirst().first == GenerateKey.commandName {
            print(GenerateKey.make())
            exit(0)
        }

        var env = try Environment.detect()
        try LoggingSystem.bootstrap(from: &env)
        let app = try await Application.make(env)
        do {
            try await configure(app)
            // `serve` is the default command when none is given.
            let command = CommandLine.arguments.dropFirst().first
            if command == nil || command == "serve" {
                try await app.prepareDatabase()
            }
            try await app.execute()
        } catch {
            // Said once, plainly, then a non-zero exit: rethrowing would end in
            // a fatal error and a stack trace that bury the reason.
            if let startup = error as? StartupError {
                app.logger.error("\(startup.description)")
            } else {
                app.logger.report(error: error)
            }
            try? await app.asyncShutdown()
            exit(1)
        }
        try await app.asyncShutdown()
    }
}
