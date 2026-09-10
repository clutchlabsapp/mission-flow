import Foundation

/// A dynamically-typed JSON value. Record data and metadata definitions are
/// stored as JSONB, so values are not known at compile time.
public enum JSONValue: Codable, Equatable, Sendable {
    case null
    case bool(Bool)
    case number(Double)
    case string(String)
    case array([JSONValue])
    case object([String: JSONValue])

    public init(from decoder: Decoder) throws {
        let c = try decoder.singleValueContainer()
        if c.decodeNil() {
            self = .null
        } else if let v = try? c.decode(Bool.self) {
            self = .bool(v)
        } else if let v = try? c.decode(Double.self) {
            self = .number(v)
        } else if let v = try? c.decode(String.self) {
            self = .string(v)
        } else if let v = try? c.decode([JSONValue].self) {
            self = .array(v)
        } else if let v = try? c.decode([String: JSONValue].self) {
            self = .object(v)
        } else {
            throw DecodingError.dataCorruptedError(in: c, debugDescription: "Unsupported JSON value")
        }
    }

    public func encode(to encoder: Encoder) throws {
        var c = encoder.singleValueContainer()
        switch self {
        case .null: try c.encodeNil()
        case .bool(let v): try c.encode(v)
        case .number(let v):
            if v == v.rounded() && abs(v) < 9_007_199_254_740_992 {
                try c.encode(Int(v))
            } else {
                try c.encode(v)
            }
        case .string(let v): try c.encode(v)
        case .array(let v): try c.encode(v)
        case .object(let v): try c.encode(v)
        }
    }

    // MARK: - Accessors

    public var isNull: Bool { self == .null }

    public var stringValue: String? {
        if case .string(let v) = self { return v }
        return nil
    }

    public var doubleValue: Double? {
        switch self {
        case .number(let v): return v
        case .string(let v): return Double(v)
        default: return nil
        }
    }

    public var boolValue: Bool? {
        switch self {
        case .bool(let v): return v
        case .string(let v): return ["true", "yes", "1"].contains(v.lowercased()) ? true : (["false", "no", "0"].contains(v.lowercased()) ? false : nil)
        case .number(let v): return v != 0
        default: return nil
        }
    }

    public var arrayValue: [JSONValue]? {
        if case .array(let v) = self { return v }
        return nil
    }

    public var objectValue: [String: JSONValue]? {
        if case .object(let v) = self { return v }
        return nil
    }

    /// Human readable rendering, used by formulas and report exports.
    public var displayString: String {
        switch self {
        case .null: return ""
        case .bool(let v): return v ? "true" : "false"
        case .number(let v): return v == v.rounded() ? String(Int(v)) : String(v)
        case .string(let v): return v
        case .array(let v): return v.map(\.displayString).joined(separator: ";")
        case .object: return "[object]"
        }
    }

    /// `true` when the value should be treated as "blank" by validation.
    public var isBlank: Bool {
        switch self {
        case .null: return true
        case .string(let v): return v.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        case .array(let v): return v.isEmpty
        default: return false
        }
    }
}
