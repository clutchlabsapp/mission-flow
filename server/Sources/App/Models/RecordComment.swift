import Fluent
import Vapor

/// One comment in a record's feed. The body is plain text in which a mention
/// of another record is written `@[Label](object/uuid)`.
final class RecordComment: Model, @unchecked Sendable {
    static let schema = "record_comments"

    @ID(key: .id) var id: UUID?
    @Field(key: "object_api_name") var objectApiName: String
    @Field(key: "record_id") var recordID: UUID
    @Field(key: "body") var body: String
    @OptionalField(key: "author_id") var authorID: UUID?
    @Timestamp(key: "created_at", on: .create) var createdAt: Date?

    init() {}

    init(objectApiName: String, recordID: UUID, body: String, authorID: UUID?) {
        self.objectApiName = objectApiName
        self.recordID = recordID
        self.body = body
        self.authorID = authorID
    }
}

/// A record a comment mentions, so its own feed can show the comment too.
final class CommentMention: Model, @unchecked Sendable {
    static let schema = "comment_mentions"

    @ID(key: .id) var id: UUID?
    @Parent(key: "comment_id") var comment: RecordComment
    @Field(key: "object_api_name") var objectApiName: String
    @Field(key: "record_id") var recordID: UUID

    init() {}

    init(commentID: UUID, objectApiName: String, recordID: UUID) {
        self.$comment.id = commentID
        self.objectApiName = objectApiName
        self.recordID = recordID
    }
}
