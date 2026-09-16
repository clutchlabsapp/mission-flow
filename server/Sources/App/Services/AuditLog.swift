import Fluent
import Vapor

/// The actions worth keeping for ever. Names are dotted so the admin screen can
/// group them and so a new one never collides with an existing string.
enum AuditAction {
    static let signIn = "auth.signIn"
    static let signInFailed = "auth.signInFailed"
    static let signOut = "auth.signOut"

    static let objectCreated = "object.created"
    static let objectUpdated = "object.updated"
    static let objectDeleted = "object.deleted"
    static let layoutSaved = "layout.saved"

    static let userCreated = "user.created"
    static let userUpdated = "user.updated"
    static let profileCreated = "profile.created"
    static let profileUpdated = "profile.updated"
    static let profileDeleted = "profile.deleted"

    static let dataImported = "data.imported"

    static let recordRestored = "record.restored"
    /// The one delete nothing can undo.
    static let recordPurged = "record.purged"

    static let fileAttached = "file.attached"
    static let fileDetached = "file.detached"

    static let tokenCreated = "token.created"
    static let tokenUpdated = "token.updated"
    static let tokenRevoked = "token.revoked"

    /// Not "view run": a view backs every list screen, so runs fire on ordinary
    /// browsing. The export is the deliberate act worth recording.
    static let viewExported = "view.exported"
}

extension Request {
    /// Records an administrative or security event.
    ///
    /// Best effort by design: an audit write must never fail the action it
    /// describes. In practice both hit the same database, so a failure here
    /// means the action failed too — but a warning is logged either way, since
    /// a silently missing audit entry is worse than a noisy one.
    func audit(
        _ action: String,
        target: String? = nil,
        targetID: String? = nil,
        detail: [String: JSONValue] = [:],
        actorEmail: String? = nil
    ) async {
        let context = authContext
        let row = AuditLogRow(
            actorID: context?.userID,
            actorEmail: context?.email ?? actorEmail,
            action: action,
            targetType: target,
            targetID: targetID,
            detail: attributed(detail, context: context),
            ip: clientIP
        )
        do {
            try await row.save(on: db)
        } catch {
            logger.warning("Could not write audit entry for \(action): \(String(reflecting: error))")
        }
    }

    /// An action taken with an API token is attributed to the token as well as
    /// to the user it acts as, since the two are revoked separately.
    private func attributed(_ detail: [String: JSONValue], context: AuthContext?) -> [String: JSONValue] {
        guard let tokenID = context?.tokenID else { return detail }
        var result = detail
        result["viaApiToken"] = .string(tokenID.uuidString)
        return result
    }

    /// The caller's address.
    ///
    /// `X-Forwarded-For` is only believed when the deployment says a proxy sets
    /// it. Anyone can send that header, so trusting it unconditionally would
    /// let a caller write whatever address they liked into the audit log — and
    /// this server can now be reached directly, without a proxy in front.
    private var clientIP: String? {
        if TrustedProxy.isConfigured,
           let forwarded = headers.first(name: .xForwardedFor)?
               .split(separator: ",").first?
               .trimmingCharacters(in: .whitespaces), !forwarded.isEmpty {
            return forwarded
        }
        return peerAddress?.ipAddress
    }
}

/// Whether a reverse proxy in front of this server sets the forwarding
/// headers.
///
/// Deployments that terminate TLS elsewhere — which is every public one — set
/// `TRUSTED_PROXY=true`, and the compose file does it for them. A server
/// reached directly falls back to the connection's own address, which cannot
/// be forged.
enum TrustedProxy {
    static var isConfigured: Bool {
        ["true", "1", "yes"].contains((Environment.get("TRUSTED_PROXY") ?? "").lowercased())
    }
}

/// Summarises what a schema edit did, so the audit entry says "removed the
/// amount field" rather than storing two copies of the whole schema.
enum SchemaDiff {
    static func detail(from previous: ObjectSchema, to updated: ObjectSchema) -> [String: JSONValue] {
        let before = Dictionary(uniqueKeysWithValues: previous.fields.map { ($0.apiName, $0) })
        let after = Dictionary(uniqueKeysWithValues: updated.fields.map { ($0.apiName, $0) })

        let added = after.keys.filter { before[$0] == nil }.sorted()
        let removed = before.keys.filter { after[$0] == nil }.sorted()
        let changed = after.keys.filter { key in
            guard let old = before[key] else { return false }
            return old != after[key]
        }.sorted()

        let previousRules = Set(previous.validationRules.map(\.apiName))
        let updatedRules = Set(updated.validationRules.map(\.apiName))

        var detail: [String: JSONValue] = [:]
        if !added.isEmpty { detail["fieldsAdded"] = .array(added.map { .string($0) }) }
        if !removed.isEmpty { detail["fieldsRemoved"] = .array(removed.map { .string($0) }) }
        if !changed.isEmpty { detail["fieldsChanged"] = .array(changed.map { .string($0) }) }
        if updatedRules != previousRules {
            detail["rulesAdded"] = .array(updatedRules.subtracting(previousRules).sorted().map { .string($0) })
            detail["rulesRemoved"] = .array(previousRules.subtracting(updatedRules).sorted().map { .string($0) })
        }
        if previous.sharingModel != updated.sharingModel {
            detail["sharingModel"] = .string(updated.sharingModel.rawValue)
        }
        if previous.label != updated.label {
            detail["label"] = .string(updated.label)
        }
        return detail
    }
}
