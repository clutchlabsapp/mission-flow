import Vapor

/// Static analysis of formulas: which identifiers they use, and whether the
/// relationship paths among them actually exist in the schema graph.
enum FormulaPaths {
    /// `a.b` is one hop, `a.b.c` two. Each hop is another batch of queries at
    /// read time, so the ceiling is deliberately low.
    static let maxHops = 3

    static func identifiers(in expr: Expr) -> Set<String> {
        switch expr {
        case .literal:
            return []
        case .identifier(let name):
            return [name]
        case .unary(_, let operand):
            return identifiers(in: operand)
        case .binary(_, let lhs, let rhs):
            return identifiers(in: lhs).union(identifiers(in: rhs))
        case .call(_, let args):
            return args.reduce(into: Set<String>()) { $0.formUnion(identifiers(in: $1)) }
        }
    }

    /// Identifiers that walk a lookup, e.g. `primaryGroup.name`. Context
    /// variables such as `$User.name` contain a dot but are not paths.
    static func relationshipPaths(in expr: Expr) -> Set<String> {
        identifiers(in: expr).filter { !$0.hasPrefix("$") && $0.contains(".") }
    }

    static func relationshipPaths(in source: String) -> Set<String> {
        guard let expr = try? Parser.parse(source) else { return [] }
        return relationshipPaths(in: expr)
    }

    /// Walks a path through the schema graph, returning the field it lands on.
    /// Throws a user-facing reason when the path cannot exist.
    @discardableResult
    static func resolve(
        path: String,
        from schema: ObjectSchema,
        schemas: [String: ObjectSchema]
    ) throws -> FieldDef {
        let segments = path.split(separator: ".").map(String.init)
        guard segments.count >= 2 else {
            throw Abort(.badRequest, reason: "'\(path)' is not a relationship path")
        }
        guard segments.count - 1 <= maxHops else {
            throw Abort(.badRequest, reason: "'\(path)' follows \(segments.count - 1) lookups; at most \(maxHops) are allowed")
        }

        var current = schema
        for segment in segments.dropLast() {
            guard let field = current.field(segment) else {
                throw Abort(.badRequest, reason: "'\(segment)' is not a field on \(current.label)")
            }
            guard field.type == .reference, let target = field.referenceTo else {
                throw Abort(.badRequest, reason: "'\(segment)' on \(current.label) is not a lookup, so nothing can be read through it")
            }
            guard let next = schemas[target] else {
                throw Abort(.badRequest, reason: "'\(segment)' points at unknown object '\(target)'")
            }
            current = next
        }

        let last = segments[segments.count - 1]
        guard let field = current.field(last) else {
            throw Abort(.badRequest, reason: "'\(last)' is not a field on \(current.label)")
        }
        guard !field.isComputed else {
            throw Abort(.badRequest, reason: "'\(path)' reads \(current.label)'s formula field '\(field.label)'. Formulas cannot read other formulas; reference the fields it is built from instead")
        }
        return field
    }
}

/// Compiles an expression against an object, so both the schema guardrails and
/// the admin UI's syntax check report the same reasons.
enum FormulaChecker {
    /// - Parameters:
    ///   - allowRelationships: formula fields may traverse lookups; validation
    ///     rules may not, because a masked related value would silently weaken
    ///     the rule for users who cannot see it.
    ///   - excluding: a formula field cannot reference itself.
    @discardableResult
    static func check(
        _ source: String,
        schema: ObjectSchema,
        schemas: [String: ObjectSchema],
        allowRelationships: Bool,
        excluding fieldApiName: String? = nil,
        variables: [String: JSONValue]
    ) throws -> JSONValue {
        let expr: Expr
        do {
            expr = try Parser.parse(source)
        } catch let error as FormulaError {
            throw Abort(.badRequest, reason: error.description)
        }

        var fields = FormulaSupport.fieldContext(schema: schema, values: [:])
        if let fieldApiName {
            fields.removeValue(forKey: fieldApiName)
        }

        for identifier in FormulaPaths.identifiers(in: expr) where !identifier.hasPrefix("$") {
            if identifier.contains(".") {
                guard allowRelationships else {
                    throw Abort(.badRequest, reason: "'\(identifier)' reads a related record. Validation rules can only use fields on this record — add a formula field for it and test that instead")
                }
                try FormulaPaths.resolve(path: identifier, from: schema, schemas: schemas)
                fields[identifier] = .null
            } else if let local = schema.field(identifier), local.isComputed, local.apiName != fieldApiName {
                throw Abort(.badRequest, reason: "'\(identifier)' is a formula field. Formulas cannot read other formulas; reference the fields it is built from instead")
            }
        }

        do {
            return try Evaluator.evaluate(expr: expr, context: FormulaContext(fields: fields, variables: variables))
        } catch let error as FormulaError {
            throw Abort(.badRequest, reason: error.description)
        }
    }
}
