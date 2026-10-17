import Fluent
import SQLKit
import Vapor

struct FieldError: Content, Error, Equatable {
    let field: String?
    let message: String
}

struct ValidationFailure: Error, AbortError {
    let errors: [FieldError]

    var status: HTTPResponseStatus { .unprocessableEntity }
    var reason: String { errors.map(\.message).joined(separator: "; ") }
}

/// Coerces incoming values to their field types and enforces field rules,
/// uniqueness, references, and admin-authored validation rules.
struct ValidationService {
    let db: Database
    let schema: ObjectSchema

    /// - Parameters:
    ///   - input: raw values keyed by field apiName.
    ///   - existing: current stored values when updating, `nil` when creating.
    /// - Returns: the values to persist.
    func validate(
        input: [String: JSONValue],
        existing: [String: JSONValue]?,
        recordID: UUID?,
        user: AuthContext
    ) async throws -> [String: JSONValue] {
        var errors: [FieldError] = []
        var values = existing ?? [:]

        for field in schema.fields {
            if field.isComputed || field.type == .autoNumber {
                values.removeValue(forKey: field.apiName)
                continue
            }
            let provided = input[field.apiName]
            if provided == nil && existing != nil {
                continue // untouched on update
            }
            var value = provided ?? field.defaultValue ?? .null

            do {
                value = try coerce(value, field: field)
            } catch let error as FieldError {
                errors.append(error)
                continue
            }

            if field.required && value.isBlank {
                errors.append(FieldError(field: field.apiName, message: "\(field.label) is required"))
            }
            values[field.apiName] = value
        }

        // Required fields missing entirely on create.
        if existing == nil {
            for field in schema.fields where field.required && !field.isComputed && field.type != .autoNumber {
                if (values[field.apiName] ?? .null).isBlank,
                   !errors.contains(where: { $0.field == field.apiName }) {
                    errors.append(FieldError(field: field.apiName, message: "\(field.label) is required"))
                }
            }
        }

        guard errors.isEmpty else { throw ValidationFailure(errors: errors) }

        errors += try await checkUnique(values: values, recordID: recordID)
        errors += try await checkReferences(values: values)
        guard errors.isEmpty else { throw ValidationFailure(errors: errors) }

        errors += runValidationRules(values: values, user: user)
        guard errors.isEmpty else { throw ValidationFailure(errors: errors) }

        return values
    }

    // MARK: - Type coercion

    private func coerce(_ value: JSONValue, field: FieldDef) throws -> JSONValue {
        func fail(_ message: String) -> FieldError {
            FieldError(field: field.apiName, message: message)
        }
        if value.isNull { return .null }

        switch field.type {
        case .text, .textarea, .phone:
            let string = value.displayString
            if let maxLength = field.maxLength, string.count > maxLength {
                throw fail("\(field.label) must be \(maxLength) characters or fewer")
            }
            return .string(string)

        case .email:
            let string = value.displayString.trimmingCharacters(in: .whitespaces)
            if string.isEmpty { return .null }
            guard string.contains("@"), string.split(separator: "@").count == 2, !string.hasSuffix("@") else {
                throw fail("\(field.label) must be a valid email address")
            }
            return .string(string.lowercased())

        case .url:
            let string = value.displayString.trimmingCharacters(in: .whitespaces)
            if string.isEmpty { return .null }
            guard URL(string: string) != nil else {
                throw fail("\(field.label) must be a valid URL")
            }
            guard LinkSafety.isSafe(string) else {
                throw fail("\(field.label) must be a web address starting with http:// or https://")
            }
            return .string(string)

        case .number, .currency, .percent:
            guard let number = value.doubleValue else {
                throw fail("\(field.label) must be a number")
            }
            if let minValue = field.minValue, number < minValue {
                throw fail("\(field.label) must be at least \(minValue)")
            }
            if let maxValue = field.maxValue, number > maxValue {
                throw fail("\(field.label) must be at most \(maxValue)")
            }
            if let scale = field.scale {
                let factor = pow(10.0, Double(scale))
                return .number((number * factor).rounded() / factor)
            }
            return .number(number)

        case .checkbox:
            return .bool(value.boolValue ?? false)

        case .date:
            let string = value.displayString.prefix(10)
            guard DateFormat.date.date(from: String(string)) != nil else {
                throw fail("\(field.label) must be a date (YYYY-MM-DD)")
            }
            return .string(String(string))

        case .datetime:
            guard let date = DateFormat.parse(value.displayString) else {
                throw fail("\(field.label) must be a date and time")
            }
            return .string(DateFormat.dateTime.string(from: date))

        case .picklist:
            let string = value.displayString
            if string.isEmpty { return .null }
            if field.restrictedPicklist ?? true,
               let allowed = field.picklistValues,
               !allowed.contains(where: { $0.value == string && $0.active }) {
                throw fail("\(string) is not a valid value for \(field.label)")
            }
            return .string(string)

        case .multipicklist:
            let selected: [String]
            if let array = value.arrayValue {
                selected = array.map(\.displayString)
            } else {
                selected = value.displayString.split(separator: ";").map(String.init)
            }
            if field.restrictedPicklist ?? true, let allowed = field.picklistValues {
                let valid = Set(allowed.filter(\.active).map(\.value))
                if let bad = selected.first(where: { !valid.contains($0) }) {
                    throw fail("\(bad) is not a valid value for \(field.label)")
                }
            }
            return .array(selected.map { .string($0) })

        case .reference:
            let string = value.displayString
            if string.isEmpty { return .null }
            guard UUID(uuidString: string) != nil else {
                throw fail("\(field.label) must reference a valid record")
            }
            return .string(string)

        case .autoNumber, .formula:
            return .null
        }
    }

    // MARK: - Cross-record checks

    /// One indexed lookup per unique field. This used to load every record of
    /// the object and compare in memory, which cost 11 seconds per save at 50k
    /// records and would eventually run out of memory.
    private func checkUnique(values: [String: JSONValue], recordID: UUID?) async throws -> [FieldError] {
        let uniqueFields = schema.fields.filter(\.unique)
        guard !uniqueFields.isEmpty else { return [] }
        guard let sql = db as? SQLDatabase else {
            throw Abort(.internalServerError, reason: "SQL database required")
        }

        var errors: [FieldError] = []
        for field in uniqueFields {
            let value = values[field.apiName] ?? .null
            guard !value.isBlank else { continue }

            var query: SQLQueryString = """
                SELECT 1 FROM records
                WHERE object_api_name = \(bind: schema.apiName)
                  AND deleted_at IS NULL
                  AND \(try RecordDialect(sql).text(field.apiName)) = \(bind: value.displayString)
                """
            if let recordID {
                query = "\(query) AND id <> \(bind: recordID)"
            }
            query = "\(query) LIMIT 1"

            if try await sql.raw(query).first() != nil {
                errors.append(FieldError(
                    field: field.apiName,
                    message: "\(field.label) must be unique; '\(value.displayString)' is already used"
                ))
            }
        }
        return errors
    }

    private func checkReferences(values: [String: JSONValue]) async throws -> [FieldError] {
        var errors: [FieldError] = []
        for field in schema.referenceFields {
            let value = values[field.apiName] ?? .null
            guard !value.isBlank, let id = UUID(uuidString: value.displayString), let target = field.referenceTo else { continue }
            let exists = try await RecordRow.query(on: db)
                .filter(\.$id == id)
                .filter(\.$objectApiName == target)
                .count() > 0
            if !exists {
                errors.append(FieldError(field: field.apiName, message: "\(field.label) points to a record that does not exist"))
            }
        }
        return errors
    }

    // MARK: - Admin-authored rules

    private func runValidationRules(values: [String: JSONValue], user: AuthContext) -> [FieldError] {
        var errors: [FieldError] = []
        let context = FormulaContext(
            fields: FormulaSupport.fieldContext(schema: schema, values: values),
            variables: FormulaSupport.userVariables(user)
        )
        for rule in schema.validationRules where rule.active {
            do {
                let result = try Evaluator.evaluate(rule.condition, context: context)
                if Evaluator.truthy(result) {
                    errors.append(FieldError(field: rule.errorField, message: rule.errorMessage))
                }
            } catch {
                errors.append(FieldError(field: rule.errorField, message: "Validation rule '\(rule.label)' could not be evaluated: \(error)"))
            }
        }
        return errors
    }
}

/// Which URL field values may be stored. The web app renders them as links, so
/// a `javascript:` value would run as script in the browser of whoever clicks it.
enum LinkSafety {
    static let schemes: Set<String> = ["http", "https", "mailto"]

    /// A value with no scheme ("example.org") is allowed, as it always has
    /// been; a value with one must use a scheme in `schemes`.
    static func isSafe(_ value: String) -> Bool {
        // Browsers ignore tabs and newlines inside a scheme, so "java\tscript:"
        // still runs. Strip whitespace and control characters before looking.
        let compact = String(String.UnicodeScalarView(value.unicodeScalars.filter { $0.value > 0x20 && $0.value != 0x7F }))
        guard let colon = compact.firstIndex(of: ":") else { return true }
        let scheme = compact[..<colon]
        guard let first = scheme.first, first.isASCII, first.isLetter,
              scheme.allSatisfy({ $0.isASCII && ($0.isLetter || $0.isNumber || "+-.".contains($0)) }) else {
            // What precedes the colon is no scheme ("/a:b"), so it is a path.
            return true
        }
        return schemes.contains(scheme.lowercased())
    }
}

enum FormulaSupport {
    /// Every schema field is present so formulas see nulls rather than errors.
    static func fieldContext(schema: ObjectSchema, values: [String: JSONValue]) -> [String: JSONValue] {
        var context: [String: JSONValue] = [:]
        for field in schema.fields {
            context[field.apiName] = values[field.apiName] ?? .null
        }
        return context
    }

    static func userVariables(_ user: AuthContext) -> [String: JSONValue] {
        [
            "$User.id": .string(user.userID.uuidString),
            "$User.name": .string(user.name),
            "$User.email": .string(user.email),
            "$User.isAdmin": .bool(user.isAdmin),
        ]
    }

    /// Every relationship path used by the object's formula fields.
    static func relationshipPaths(schema: ObjectSchema) -> Set<String> {
        schema.fields
            .filter { $0.isComputed }
            .compactMap(\.formula)
            .reduce(into: Set<String>()) { $0.formUnion(FormulaPaths.relationshipPaths(in: $1)) }
    }

    /// Evaluates formula fields for display. Failures render as blank.
    /// - Parameter related: values read through lookups, keyed by path. Paths
    ///   the user may not see are absent and evaluate as blank.
    static func computed(
        schema: ObjectSchema,
        values: [String: JSONValue],
        user: AuthContext,
        related: [String: JSONValue] = [:]
    ) -> [String: JSONValue] {
        let formulaFields = schema.fields.filter { $0.isComputed && $0.formula != nil }
        guard !formulaFields.isEmpty else { return values }
        var result = values
        var fields = fieldContext(schema: schema, values: values)
        for path in relationshipPaths(schema: schema) {
            fields[path] = related[path] ?? .null
        }
        let context = FormulaContext(fields: fields, variables: userVariables(user))
        for field in formulaFields {
            result[field.apiName] = (try? Evaluator.evaluate(field.formula!, context: context)) ?? .null
        }
        return result
    }
}
