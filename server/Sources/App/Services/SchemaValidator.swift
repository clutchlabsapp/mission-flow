import Vapor

/// Guards object metadata before it is saved: names, references, formulas, and
/// changes that would strand existing data.
enum SchemaValidator {
    static let reservedNames: Set<String> = ["id", "ownerId", "createdAt", "updatedAt", "createdBy", "updatedBy", "objectApiName"]

    static func validate(_ schema: ObjectSchema, previous: ObjectSchema?, others: [ObjectSchema]) throws {
        try checkApiName(schema.apiName, what: "Object")
        guard !schema.fields.isEmpty else {
            throw Abort(.badRequest, reason: "An object needs at least one field")
        }

        var seen = Set<String>()
        for field in schema.fields {
            try checkApiName(field.apiName, what: "Field")
            guard !reservedNames.contains(field.apiName) else {
                throw Abort(.badRequest, reason: "'\(field.apiName)' is a reserved field name")
            }
            guard seen.insert(field.apiName).inserted else {
                throw Abort(.badRequest, reason: "Duplicate field '\(field.apiName)'")
            }
            try checkField(field, schema: schema, others: others)
        }

        guard let nameField = schema.field(schema.nameField) else {
            throw Abort(.badRequest, reason: "nameField '\(schema.nameField)' is not a field on this object")
        }
        guard nameField.type != .multipicklist else {
            throw Abort(.badRequest, reason: "The name field cannot be a multi-select picklist")
        }

        let graph = schemaGraph(schema, others: others)
        for rule in schema.validationRules {
            try checkApiName(rule.apiName, what: "Validation rule")
            do {
                _ = try FormulaChecker.check(
                    rule.condition,
                    schema: schema,
                    schemas: graph,
                    allowRelationships: false,
                    variables: sampleUserVariables
                )
            } catch let abort as AbortError {
                throw Abort(.badRequest, reason: "Validation rule '\(rule.label)': \(abort.reason)")
            } catch {
                throw Abort(.badRequest, reason: "Validation rule '\(rule.label)': \(error)")
            }
            if let errorField = rule.errorField, schema.field(errorField) == nil {
                throw Abort(.badRequest, reason: "Validation rule '\(rule.label)' targets unknown field '\(errorField)'")
            }
        }

        if let previous {
            // Changing a field's type would reinterpret stored JSON values.
            for old in previous.fields {
                guard let new = schema.field(old.apiName) else { continue }
                if new.type != old.type {
                    throw Abort(.badRequest, reason: "Field '\(old.apiName)' cannot change type from \(old.type.rawValue) to \(new.type.rawValue); create a new field instead")
                }
                if old.type == .reference, new.referenceTo != old.referenceTo {
                    throw Abort(.badRequest, reason: "Field '\(old.apiName)' cannot change what it references")
                }
            }
        }
    }

    private static var sampleUserVariables: [String: JSONValue] {
        [
            "$User.id": .string(UUID().uuidString),
            "$User.name": .string("sample"),
            "$User.email": .string("sample@example.org"),
            "$User.isAdmin": .bool(false),
        ]
    }

    static func schemaGraph(_ schema: ObjectSchema, others: [ObjectSchema]) -> [String: ObjectSchema] {
        var graph = others.reduce(into: [String: ObjectSchema]()) { $0[$1.apiName] = $1 }
        graph[schema.apiName] = schema
        return graph
    }

    private static func checkField(_ field: FieldDef, schema: ObjectSchema, others: [ObjectSchema]) throws {
        if field.encrypted {
            guard FieldDef.encryptableTypes.contains(field.type) else {
                throw Abort(.badRequest, reason: "'\(field.label)' cannot be encrypted: only text, long text, email, phone and URL fields can be")
            }
            // A fresh nonce per value means no two encrypted values compare
            // equal in the database, so there is nothing to index or check.
            guard !field.unique, !field.indexed else {
                throw Abort(.badRequest, reason: "'\(field.label)' cannot be both encrypted and unique or indexed")
            }
            guard field.apiName != schema.nameField else {
                throw Abort(.badRequest, reason: "'\(field.label)' names the record everywhere it appears, so it cannot be encrypted")
            }
        }
        switch field.type {
        case .picklist, .multipicklist:
            guard let values = field.picklistValues, !values.isEmpty else {
                throw Abort(.badRequest, reason: "Picklist '\(field.label)' needs at least one value")
            }
            var seen = Set<String>()
            for value in values where !seen.insert(value.value).inserted {
                throw Abort(.badRequest, reason: "Picklist '\(field.label)' has duplicate value '\(value.value)'")
            }
        case .reference:
            guard let target = field.referenceTo else {
                throw Abort(.badRequest, reason: "Lookup '\(field.label)' must name the object it references")
            }
            let known = others.map(\.apiName) + [schema.apiName]
            guard known.contains(target) else {
                throw Abort(.badRequest, reason: "Lookup '\(field.label)' references unknown object '\(target)'")
            }
        case .formula:
            guard let formula = field.formula, !formula.isEmpty else {
                throw Abort(.badRequest, reason: "Formula field '\(field.label)' needs an expression")
            }
            // Every field except itself, plus values read through lookups.
            do {
                _ = try FormulaChecker.check(
                    formula,
                    schema: schema,
                    schemas: schemaGraph(schema, others: others),
                    allowRelationships: true,
                    excluding: field.apiName,
                    variables: sampleUserVariables
                )
            } catch let abort as AbortError {
                throw Abort(.badRequest, reason: "Formula field '\(field.label)': \(abort.reason)")
            } catch {
                throw Abort(.badRequest, reason: "Formula field '\(field.label)': \(error)")
            }
            guard !field.required, !field.unique else {
                throw Abort(.badRequest, reason: "Formula field '\(field.label)' cannot be required or unique")
            }
        default:
            break
        }
    }

    private static func checkApiName(_ name: String, what: String) throws {
        guard !name.isEmpty, name.count <= 60 else {
            throw Abort(.badRequest, reason: "\(what) API name must be 1-60 characters")
        }
        guard let first = name.first, first.isLetter else {
            throw Abort(.badRequest, reason: "\(what) API name must start with a letter")
        }
        guard name.allSatisfy({ $0.isLetter || $0.isNumber || $0 == "_" }) else {
            throw Abort(.badRequest, reason: "\(what) API name may contain only letters, numbers and underscores")
        }
    }
}
