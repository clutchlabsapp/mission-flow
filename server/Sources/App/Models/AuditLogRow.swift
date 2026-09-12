import Fluent
import Vapor

/// One administrative or security event: a schema change, a permission grant, a
/// sign-in, a report run.
///
/// Distinct from field history, which covers record data. The questions an
/// auditor asks about a CRM are rarely "who edited this donation" and usually
/// "who granted this person access", "who removed that validation rule", and
/// "who pulled the donor list" — none of which are record changes at all.
final class AuditLogRow: Model, @unchecked Sendable {
    static let schema = "audit_log"

    @ID(custom: "id", generatedBy: .database) var id: Int?
    @Field(key: "at") var at: Date
    @OptionalField(key: "actor_id") var actorID: UUID?
    /// Denormalised on purpose: the account may be deleted later, and "who did
    /// this" has to outlive it.
    @OptionalField(key: "actor_email") var actorEmail: String?
    @Field(key: "action") var action: String
    @OptionalField(key: "target_type") var targetType: String?
    /// Text rather than a UUID: targets are addressed by id or by API name.
    @OptionalField(key: "target_id") var targetID: String?
    @Field(key: "detail") var detail: [String: JSONValue]
    @OptionalField(key: "ip") var ip: String?

    init() {}

    init(
        at: Date = Date(),
        actorID: UUID?,
        actorEmail: String?,
        action: String,
        targetType: String? = nil,
        targetID: String? = nil,
        detail: [String: JSONValue] = [:],
        ip: String? = nil
    ) {
        self.at = at
        self.actorID = actorID
        self.actorEmail = actorEmail
        self.action = action
        self.targetType = targetType
        self.targetID = targetID
        self.detail = detail
        self.ip = ip
    }
}
