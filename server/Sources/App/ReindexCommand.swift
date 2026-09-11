import Fluent
import Vapor

/// `swift run App reindex` — brings every object's field indexes in line with
/// the saved schemas. Safe to re-run; it only touches what differs.
struct ReindexCommand: AsyncCommand {
    struct Signature: CommandSignature {}

    var help: String { "Creates missing per-field indexes and drops ones no longer wanted" }

    func run(using context: CommandContext, signature: Signature) async throws {
        let logger = context.application.logger
        let reports = try await RecordIndexService(db: context.application.db, logger: logger).syncAll()

        for (object, report) in reports.sorted(by: { $0.key < $1.key }) {
            logger.info("""
                \(object): \(report.created.count) created, \(report.dropped.count) dropped, \
                \(report.unchanged.count) unchanged\(report.failed.isEmpty ? "" : ", \(report.failed.count) FAILED")
                """)
        }
    }
}
