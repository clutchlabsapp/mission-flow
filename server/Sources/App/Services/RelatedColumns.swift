import Fluent
import Vapor

/// View columns read through a lookup — `person.email` on a Transaction.
///
/// They are display only. Filters, sorts and groups run in SQL over the
/// record's own JSON, so a value that lives on another record cannot take
/// part; the builder offers related fields as columns and nowhere else.
enum RelatedColumns {
    static func isPath(_ column: String) -> Bool { column.contains(".") }

    /// The field a path lands on, or a reason it cannot be a column.
    @discardableResult
    static func validate(
        _ path: String,
        schema: ObjectSchema,
        schemas: [String: ObjectSchema]
    ) throws -> FieldDef {
        let field = try FormulaPaths.resolve(path: path, from: schema, schemas: schemas)
        // The related record's lookups carry no display label at this depth,
        // so the column would show a bare id.
        guard field.type != .reference else {
            throw Abort(.badRequest, reason: "'\(path)' ends on a lookup; pick a field on the record it points at instead")
        }
        return field
    }

    /// The definition's columns as fields, in the order chosen, without the
    /// ones this user may not see. A related column is the field it lands on,
    /// renamed to its path and labelled with the lookups that lead there:
    /// "Person › Email".
    static func fieldDefs(
        for definition: ViewDef,
        schema: ObjectSchema,
        schemas: [String: ObjectSchema],
        user: AuthContext
    ) -> [FieldDef] {
        definition.columns.compactMap { column in
            guard isPath(column) else {
                guard let field = schema.field(column),
                      user.fieldAccess(object: schema.apiName, field: column) != .hidden else { return nil }
                return field
            }
            return relatedField(column, schema: schema, schemas: schemas, user: user)
        }
    }

    private static func relatedField(
        _ path: String,
        schema: ObjectSchema,
        schemas: [String: ObjectSchema],
        user: AuthContext
    ) -> FieldDef? {
        let segments = path.split(separator: ".").map(String.init)
        var current = schema
        var labels: [String] = []
        for segment in segments.dropLast() {
            guard let lookup = current.field(segment), lookup.type == .reference,
                  user.fieldAccess(object: current.apiName, field: segment) != .hidden,
                  let target = lookup.referenceTo, let next = schemas[target],
                  user.object(target).read else { return nil }
            labels.append(lookup.label)
            current = next
        }
        guard let last = segments.last, var field = current.field(last), !field.isComputed,
              field.type != .reference,
              user.fieldAccess(object: current.apiName, field: last) != .hidden else { return nil }
        labels.append(field.label)
        field.apiName = path
        field.label = labels.joined(separator: " › ")
        // A required or unique flag describes the other object's records.
        field.required = false
        field.unique = false
        return field
    }

    /// Writes each related column's value into the records' `data` under its
    /// path, the way an own field's value sits there. Reads go through the
    /// formula resolver, so a related record or field the user cannot see
    /// comes back blank.
    static func fill(
        _ records: inout [RecordDTO],
        definition: ViewDef,
        schema: ObjectSchema,
        db: Database,
        user: AuthContext
    ) async throws {
        let paths = Set(definition.columns.filter(isPath))
        guard !paths.isEmpty, !records.isEmpty else { return }
        let values = try await RelatedValueResolver(db: db, user: user).resolve(
            paths: paths,
            schema: schema,
            records: records.map { ($0.id, $0.data) }
        )
        for index in records.indices {
            let found = values[records[index].id] ?? [:]
            for path in paths {
                records[index].data[path] = found[path] ?? .null
            }
        }
    }
}
