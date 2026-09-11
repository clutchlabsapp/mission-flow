import Foundation

/// Values available to a formula: record fields plus `$`-prefixed context
/// variables such as `$User.id`.
struct FormulaContext {
    var fields: [String: JSONValue]
    var variables: [String: JSONValue]

    init(fields: [String: JSONValue], variables: [String: JSONValue] = [:]) {
        self.fields = fields
        self.variables = variables
    }
}

enum Evaluator {
    static func evaluate(_ source: String, context: FormulaContext) throws -> JSONValue {
        try evaluate(expr: try Parser.parse(source), context: context)
    }

    static func evaluate(expr: Expr, context: FormulaContext) throws -> JSONValue {
        switch expr {
        case .literal(let value):
            return value

        case .identifier(let name):
            if name.hasPrefix("$") {
                guard let value = context.variables[name] else {
                    throw FormulaError.unknownIdentifier(name)
                }
                return value
            }
            guard let value = context.fields[name] else {
                throw FormulaError.unknownIdentifier(name)
            }
            return value

        case .unary(let op, let operand):
            let value = try evaluate(expr: operand, context: context)
            switch op {
            case "NOT": return .bool(!truthy(value))
            case "-":
                guard let number = value.doubleValue else {
                    throw FormulaError.type("cannot negate '\(value.displayString)'")
                }
                return .number(-number)
            default: throw FormulaError.syntax("unknown unary operator '\(op)'")
            }

        case .binary(let op, let lhs, let rhs):
            // Short-circuit the logical operators.
            if op == "AND" {
                if !truthy(try evaluate(expr: lhs, context: context)) { return .bool(false) }
                return .bool(truthy(try evaluate(expr: rhs, context: context)))
            }
            if op == "OR" {
                if truthy(try evaluate(expr: lhs, context: context)) { return .bool(true) }
                return .bool(truthy(try evaluate(expr: rhs, context: context)))
            }
            let l = try evaluate(expr: lhs, context: context)
            let r = try evaluate(expr: rhs, context: context)
            return try applyBinary(op, l, r)

        case .call(let name, let args):
            return try callFunction(name, args, context: context)
        }
    }

    // MARK: - Operators

    private static func applyBinary(_ op: String, _ l: JSONValue, _ r: JSONValue) throws -> JSONValue {
        switch op {
        case "&":
            return .string(l.displayString + r.displayString)
        case "==":
            return .bool(equals(l, r))
        case "!=":
            return .bool(!equals(l, r))
        case "<", "<=", ">", ">=":
            // A blank compares as zero against a number, the same way
            // arithmetic already treats it. Without this, `amount < 0` on an
            // empty amount fell through to comparing "" against "0" as text,
            // which is true — so the rule fired on every blank field.
            if let a = numericForComparison(l), let b = numericForComparison(r),
               l.doubleValue != nil || r.doubleValue != nil {
                return .bool(compare(op, a, b))
            }
            // ISO date/datetime strings order correctly as text.
            let a = l.displayString, b = r.displayString
            switch op {
            case "<": return .bool(a < b)
            case "<=": return .bool(a <= b)
            case ">": return .bool(a > b)
            default: return .bool(a >= b)
            }
        case "+":
            if case .string = l { return .string(l.displayString + r.displayString) }
            if case .string = r { return .string(l.displayString + r.displayString) }
            return .number(try number(l) + number(r))
        case "-":
            return .number(try number(l) - number(r))
        case "*":
            return .number(try number(l) * number(r))
        case "/":
            let divisor = try number(r)
            guard divisor != 0 else { throw FormulaError.type("division by zero") }
            return .number(try number(l) / divisor)
        default:
            throw FormulaError.syntax("unknown operator '\(op)'")
        }
    }

    /// A number, or zero for a blank. `nil` for text that is neither.
    private static func numericForComparison(_ value: JSONValue) -> Double? {
        if let number = value.doubleValue { return number }
        return value.isBlank ? 0 : nil
    }

    private static func compare(_ op: String, _ a: Double, _ b: Double) -> Bool {
        switch op {
        case "<": return a < b
        case "<=": return a <= b
        case ">": return a > b
        default: return a >= b
        }
    }

    private static func equals(_ l: JSONValue, _ r: JSONValue) -> Bool {
        if l == r { return true }
        if l.isBlank && r.isBlank { return true }
        if let a = l.doubleValue, let b = r.doubleValue { return a == b }
        return l.displayString == r.displayString
    }

    private static func number(_ value: JSONValue) throws -> Double {
        if value.isNull { return 0 }
        guard let number = value.doubleValue else {
            throw FormulaError.type("'\(value.displayString)' is not a number")
        }
        return number
    }

    static func truthy(_ value: JSONValue) -> Bool {
        value.boolValue ?? !value.isBlank
    }

    // MARK: - Functions

    private static func callFunction(_ name: String, _ args: [Expr], context: FormulaContext) throws -> JSONValue {
        func arg(_ index: Int) throws -> JSONValue {
            guard index < args.count else {
                throw FormulaError.wrongArity(name, expected: "\(index + 1)", got: args.count)
            }
            return try evaluate(expr: args[index], context: context)
        }
        func requireArity(_ count: Int) throws {
            guard args.count == count else {
                throw FormulaError.wrongArity(name, expected: "\(count)", got: args.count)
            }
        }

        switch name {
        case "IF":
            try requireArity(3)
            return truthy(try arg(0)) ? try arg(1) : try arg(2)
        case "AND":
            for index in args.indices where !truthy(try arg(index)) { return .bool(false) }
            return .bool(true)
        case "OR":
            for index in args.indices where truthy(try arg(index)) { return .bool(true) }
            return .bool(false)
        case "NOT":
            try requireArity(1)
            return .bool(!truthy(try arg(0)))
        case "ISBLANK", "ISNULL":
            try requireArity(1)
            return .bool(try arg(0).isBlank)
        case "NOTBLANK":
            try requireArity(1)
            return .bool(!(try arg(0).isBlank))
        case "LEN":
            try requireArity(1)
            return .number(Double(try arg(0).displayString.count))
        case "UPPER":
            try requireArity(1)
            return .string(try arg(0).displayString.uppercased())
        case "LOWER":
            try requireArity(1)
            return .string(try arg(0).displayString.lowercased())
        case "TRIM":
            try requireArity(1)
            return .string(try arg(0).displayString.trimmingCharacters(in: .whitespacesAndNewlines))
        case "TEXT":
            try requireArity(1)
            return .string(try arg(0).displayString)
        case "VALUE":
            try requireArity(1)
            guard let number = try arg(0).doubleValue else { return .null }
            return .number(number)
        case "CONTAINS":
            try requireArity(2)
            return .bool(try arg(0).displayString.contains(try arg(1).displayString))
        case "STARTSWITH":
            try requireArity(2)
            return .bool(try arg(0).displayString.hasPrefix(try arg(1).displayString))
        case "ENDSWITH":
            try requireArity(2)
            return .bool(try arg(0).displayString.hasSuffix(try arg(1).displayString))
        case "INCLUDES":
            // INCLUDES(multipicklistField, "value")
            try requireArity(2)
            let haystack = try arg(0)
            let needle = try arg(1).displayString
            if let values = haystack.arrayValue {
                return .bool(values.contains { $0.displayString == needle })
            }
            return .bool(haystack.displayString.split(separator: ";").map(String.init).contains(needle))
        case "ABS":
            try requireArity(1)
            return .number(abs(try number(arg(0))))
        case "ROUND":
            guard args.count == 1 || args.count == 2 else {
                throw FormulaError.wrongArity(name, expected: "1 or 2", got: args.count)
            }
            let value = try number(arg(0))
            let places = args.count == 2 ? Int(try number(arg(1))) : 0
            let factor = pow(10.0, Double(places))
            return .number((value * factor).rounded() / factor)
        case "FLOOR":
            try requireArity(1)
            return .number(try number(arg(0)).rounded(.down))
        case "CEILING":
            try requireArity(1)
            return .number(try number(arg(0)).rounded(.up))
        case "MIN":
            guard !args.isEmpty else { throw FormulaError.wrongArity(name, expected: "1+", got: 0) }
            var result = try number(arg(0))
            for index in 1..<args.count { result = Swift.min(result, try number(arg(index))) }
            return .number(result)
        case "MAX":
            guard !args.isEmpty else { throw FormulaError.wrongArity(name, expected: "1+", got: 0) }
            var result = try number(arg(0))
            for index in 1..<args.count { result = Swift.max(result, try number(arg(index))) }
            return .number(result)
        case "TODAY":
            try requireArity(0)
            return .string(DateFormat.date.string(from: Date()))
        case "NOW":
            try requireArity(0)
            return .string(DateFormat.dateTime.string(from: Date()))
        case "YEAR", "MONTH", "DAY":
            try requireArity(1)
            let parts = try arg(0).displayString.prefix(10).split(separator: "-")
            let index = name == "YEAR" ? 0 : (name == "MONTH" ? 1 : 2)
            guard parts.count == 3, let value = Double(parts[index]) else { return .null }
            return .number(value)
        case "DAYSBETWEEN":
            try requireArity(2)
            guard let start = DateFormat.parse(try arg(0).displayString),
                  let end = DateFormat.parse(try arg(1).displayString) else { return .null }
            return .number((end.timeIntervalSince(start) / 86400).rounded())
        case "BLANKVALUE":
            try requireArity(2)
            let value = try arg(0)
            return value.isBlank ? try arg(1) : value
        default:
            throw FormulaError.unknownFunction(name)
        }
    }
}

enum DateFormat {
    static let date: DateFormatter = {
        let formatter = DateFormatter()
        formatter.dateFormat = "yyyy-MM-dd"
        formatter.timeZone = TimeZone(identifier: "UTC")
        return formatter
    }()

    static let dateTime: DateFormatter = {
        let formatter = DateFormatter()
        formatter.dateFormat = "yyyy-MM-dd'T'HH:mm:ss'Z'"
        formatter.timeZone = TimeZone(identifier: "UTC")
        return formatter
    }()

    /// Browsers submit datetime-local values without seconds or a zone, so
    /// several shapes have to round-trip.
    private static let accepted: [String] = [
        "yyyy-MM-dd'T'HH:mm:ss'Z'",
        "yyyy-MM-dd'T'HH:mm:ss",
        "yyyy-MM-dd'T'HH:mm",
        "yyyy-MM-dd HH:mm:ss",
        "yyyy-MM-dd",
    ]

    static func parse(_ string: String) -> Date? {
        let trimmed = string.trimmingCharacters(in: .whitespaces)
        guard !trimmed.isEmpty else { return nil }
        for format in accepted {
            let formatter = DateFormatter()
            formatter.dateFormat = format
            formatter.timeZone = TimeZone(identifier: "UTC")
            if let date = formatter.date(from: trimmed) { return date }
        }
        return ISO8601DateFormatter().date(from: trimmed)
    }
}
