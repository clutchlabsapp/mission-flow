import Fluent
import Vapor

/// A record's comment feed: what was posted on it, and what was posted
/// elsewhere that mentions it — the way Salesforce Chatter works.
///
/// Anyone who can read a record can comment on it. A mention only counts if
/// the author can read the record mentioned, and a comment only reaches a
/// mentioned record's feed for readers who can also see where it was posted.
struct CommentService {
    let db: Database
    let user: AuthContext

    static let maximumLength = 5000
    static let feedLimit = 100

    struct Listed: Content {
        let id: UUID
        let body: String
        let authorId: UUID?
        let authorName: String?
        let createdAt: Date?
        /// Where it was posted. Differs from the record being viewed when the
        /// comment is here because it mentions this record.
        let objectApiName: String
        let recordId: UUID
        let recordLabel: String?
        let mentionsThis: Bool
        let canDelete: Bool
    }

    // `@[Label](object/uuid)`
    private static let mentionPattern = try! NSRegularExpression(
        pattern: #"@\[([^\]\n]{1,200})\]\(([A-Za-z][A-Za-z0-9_]*)/([0-9A-Fa-f-]{36})\)"#
    )

    struct Mention: Hashable {
        let objectApiName: String
        let recordID: UUID
    }

    static func mentions(in body: String) -> [Mention] {
        let range = NSRange(body.startIndex..., in: body)
        var seen = Set<Mention>()
        var ordered: [Mention] = []
        for match in mentionPattern.matches(in: body, range: range) {
            guard let objectRange = Range(match.range(at: 2), in: body),
                  let idRange = Range(match.range(at: 3), in: body),
                  let id = UUID(uuidString: String(body[idRange])) else { continue }
            let mention = Mention(objectApiName: String(body[objectRange]), recordID: id)
            if seen.insert(mention).inserted { ordered.append(mention) }
        }
        return ordered
    }

    // MARK: - Reading

    func feed(schema: ObjectSchema, record: UUID) async throws -> [Listed] {
        _ = try await RecordService(db: db, user: user).get(schema: schema, id: record)

        let posted = try await RecordComment.query(on: db)
            .filter(\.$objectApiName == schema.apiName)
            .filter(\.$recordID == record)
            .sort(\.$createdAt, .descending)
            .limit(Self.feedLimit)
            .all()

        let mentioningIDs = try await CommentMention.query(on: db)
            .filter(\.$objectApiName == schema.apiName)
            .filter(\.$recordID == record)
            .all()
            .map(\.$comment.id)
        let mentioning = mentioningIDs.isEmpty ? [] : try await RecordComment.query(on: db)
            .filter(\.$id ~~ mentioningIDs)
            .sort(\.$createdAt, .descending)
            .limit(Self.feedLimit)
            .all()

        // Comments elsewhere show only where this reader can see the host.
        var hostLabels: [Mention: String] = [:]
        var visibleMentioning: [RecordComment] = []
        for comment in mentioning {
            let host = Mention(objectApiName: comment.objectApiName, recordID: comment.recordID)
            if host == Mention(objectApiName: schema.apiName, recordID: record) { continue }
            if hostLabels[host] == nil {
                guard let label = try await readableLabel(host) else { continue }
                hostLabels[host] = label
            }
            visibleMentioning.append(comment)
        }

        let all = (posted + visibleMentioning)
            .sorted { ($0.createdAt ?? .distantPast) > ($1.createdAt ?? .distantPast) }
            .prefix(Self.feedLimit)
        let names = try await authorNames(Set(all.compactMap(\.authorID)))
        return try all.map { comment in
            let elsewhere = comment.objectApiName != schema.apiName || comment.recordID != record
            return Listed(
                id: try comment.requireID(),
                body: comment.body,
                authorId: comment.authorID,
                authorName: comment.authorID.flatMap { names[$0] },
                createdAt: comment.createdAt,
                objectApiName: comment.objectApiName,
                recordId: comment.recordID,
                recordLabel: elsewhere ? hostLabels[Mention(objectApiName: comment.objectApiName, recordID: comment.recordID)] : nil,
                mentionsThis: elsewhere,
                canDelete: canDelete(comment)
            )
        }
    }

    // MARK: - Writing

    func post(schema: ObjectSchema, record: UUID, body raw: String) async throws -> RecordComment {
        _ = try await RecordService(db: db, user: user).get(schema: schema, id: record)
        let trimmed = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmed.isEmpty else { throw Abort(.badRequest, reason: "A comment needs some text") }
        guard trimmed.count <= Self.maximumLength else {
            throw Abort(.badRequest, reason: "Comments are limited to \(Self.maximumLength) characters")
        }

        // Each mention must name a record the author can read; its label is
        // rewritten to the record's current name, so a mention cannot pose as
        // a different record.
        var body = trimmed
        var mentions: [Mention] = []
        for mention in Self.mentions(in: trimmed) {
            guard let label = try await readableLabel(mention) else {
                throw Abort(.badRequest, reason: "A mentioned record doesn't exist or you can't see it")
            }
            body = Self.relabel(body, mention: mention, label: label)
            mentions.append(mention)
        }

        let finalBody = body
        let finalMentions = mentions
        return try await db.transaction { db in
            let comment = RecordComment(objectApiName: schema.apiName, recordID: record, body: finalBody, authorID: user.userID)
            try await comment.create(on: db)
            let id = try comment.requireID()
            for mention in finalMentions {
                try await CommentMention(commentID: id, objectApiName: mention.objectApiName, recordID: mention.recordID)
                    .create(on: db)
            }
            return comment
        }
    }

    func delete(schema: ObjectSchema, record: UUID, comment id: UUID) async throws {
        guard let comment = try await RecordComment.query(on: db)
            .filter(\.$id == id)
            .filter(\.$objectApiName == schema.apiName)
            .filter(\.$recordID == record)
            .first() else {
            throw Abort(.notFound, reason: "Comment not found")
        }
        guard canDelete(comment) else {
            throw Abort(.forbidden, reason: "Only the author or an administrator can delete a comment")
        }
        try await comment.delete(on: db)
    }

    /// When a record is purged for good: its feed, and its mentions elsewhere.
    func removeAll(objectApiName: String, recordID: UUID) async throws {
        try await RecordComment.query(on: db)
            .filter(\.$objectApiName == objectApiName)
            .filter(\.$recordID == recordID)
            .delete()
        try await CommentMention.query(on: db)
            .filter(\.$objectApiName == objectApiName)
            .filter(\.$recordID == recordID)
            .delete()
    }

    // MARK: - Helpers

    private func canDelete(_ comment: RecordComment) -> Bool {
        user.isAdmin || (comment.authorID != nil && comment.authorID == user.userID)
    }

    /// The record's name, if it exists and this user may read it.
    private func readableLabel(_ mention: Mention) async throws -> String? {
        guard let schema = try? await MetadataService(db: db).schema(mention.objectApiName) else { return nil }
        guard let record = try? await RecordService(db: db, user: user).get(schema: schema, id: mention.recordID) else {
            return nil
        }
        let label = (record.data[schema.nameField] ?? .null).displayString
        return label.isEmpty ? schema.label : label
    }

    private static func relabel(_ body: String, mention: Mention, label: String) -> String {
        let safe = label.replacingOccurrences(of: "]", with: ")").replacingOccurrences(of: "\n", with: " ")
        let target = NSRegularExpression.escapedPattern(for: "\(mention.objectApiName)/")
        guard let pattern = try? NSRegularExpression(
            pattern: #"@\[[^\]\n]{1,200}\]\("# + target + mention.recordID.uuidString + #"\)"#,
            options: .caseInsensitive
        ) else { return body }
        let replacement = NSRegularExpression.escapedTemplate(
            for: "@[\(safe)](\(mention.objectApiName)/\(mention.recordID.uuidString.lowercased()))")
        return pattern.stringByReplacingMatches(
            in: body, range: NSRange(body.startIndex..., in: body), withTemplate: replacement)
    }

    private func authorNames(_ ids: Set<UUID>) async throws -> [UUID: String] {
        guard !ids.isEmpty else { return [:] }
        return try await User.query(on: db).filter(\.$id ~~ Array(ids)).all()
            .reduce(into: [UUID: String]()) { map, user in
                if let id = user.id { map[id] = user.name }
            }
    }
}
