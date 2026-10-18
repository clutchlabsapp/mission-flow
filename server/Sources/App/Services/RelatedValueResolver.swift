import Fluent
import Vapor

/// Reads values through lookups for formula evaluation.
///
/// Resolution is breadth-first: every record's paths advance one hop together,
/// so a page of 50 records costs one query per referenced object per hop rather
/// than one query per record.
///
/// Access is re-checked at every hop. A record the user cannot read, or a field
/// their profile hides, yields `null` rather than a value — a formula never
/// becomes a way around permissions.
struct RelatedValueResolver {
    let db: Database
    let user: AuthContext

    private struct Step {
        let recordID: UUID
        let path: String
        let segments: [String]
        let index: Int
        let objectApiName: String
        let data: [String: JSONValue]
    }

    /// - Returns: for each record id, the value found at each path. Paths that
    ///   could not be resolved are absent; callers treat those as `null`.
    func resolve(
        paths: Set<String>,
        schema: ObjectSchema,
        records: [(id: UUID, data: [String: JSONValue])]
    ) async throws -> [UUID: [String: JSONValue]] {
        guard !paths.isEmpty, !records.isEmpty else { return [:] }

        let schemas = try await MetadataService(db: db).allSchemas()
            .reduce(into: [String: ObjectSchema]()) { $0[$1.apiName] = $1 }

        var results: [UUID: [String: JSONValue]] = [:]
        var frontier: [Step] = []
        for record in records {
            for path in paths {
                frontier.append(Step(
                    recordID: record.id,
                    path: path,
                    segments: path.split(separator: ".").map(String.init),
                    index: 0,
                    objectApiName: schema.apiName,
                    data: record.data
                ))
            }
        }

        var hop = 0
        while !frontier.isEmpty, hop <= FormulaPaths.maxHops {
            var needed: [String: Set<UUID>] = [:]
            var staged: [(step: Step, object: String, id: UUID)] = []

            for step in frontier {
                guard let current = schemas[step.objectApiName] else { continue }
                let segment = step.segments[step.index]

                // Field-level security, at every hop including the last.
                guard let field = current.field(segment),
                      user.fieldAccess(object: current.apiName, field: segment) != .hidden else { continue }

                if step.index == step.segments.count - 1 {
                    results[step.recordID, default: [:]][step.path] = step.data[segment] ?? .null
                    continue
                }

                guard field.type == .reference,
                      let target = field.referenceTo,
                      schemas[target] != nil,
                      user.object(target).read,
                      let value = (step.data[segment] ?? .null).stringValue,
                      let targetID = UUID(uuidString: value) else { continue }

                needed[target, default: []].insert(targetID)
                staged.append((step, target, targetID))
            }

            guard !staged.isEmpty else { break }

            var fetched: [String: [UUID: RecordRow]] = [:]
            for (object, ids) in needed {
                let rows = try await RecordRow.query(on: db)
                    .filter(\.$objectApiName == object)
                    .filter(\.$id ~~ Array(ids))
                    .all()
                fetched[object] = rows.reduce(into: [UUID: RecordRow]()) { map, row in
                    if let id = row.id { map[id] = row }
                }
            }

            var next: [Step] = []
            for entry in staged {
                guard let row = fetched[entry.object]?[entry.id],
                      let targetSchema = schemas[entry.object],
                      canRead(targetSchema, ownerID: row.$owner.id) else { continue }
                next.append(Step(
                    recordID: entry.step.recordID,
                    path: entry.step.path,
                    segments: entry.step.segments,
                    index: entry.step.index + 1,
                    objectApiName: entry.object,
                    data: FieldCipher.shared.open(row.data, schema: targetSchema)
                ))
            }

            frontier = next
            hop += 1
        }

        return results
    }

    /// Record-level visibility for the object being traversed into.
    private func canRead(_ schema: ObjectSchema, ownerID: UUID?) -> Bool {
        let permission = user.object(schema.apiName)
        guard permission.read else { return false }
        if user.isAdmin || permission.viewAll || permission.modifyAll { return true }
        if schema.sharingModel == .privateAccess { return ownerID == user.userID }
        return true
    }
}
