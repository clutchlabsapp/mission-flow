import Foundation

/// A group's identity, worked out once for both halves of a summary.
///
/// Counts and totals come from SQL, where a checkbox reads as `true` on one
/// engine and `1` on the other and a number may arrive as `500` or `500.0`.
/// The records come from Swift, where the same value is a `JSONValue`. Both
/// sides are put through here so a row lands under the heading its own group
/// header describes.
enum GroupKey {
    /// The key as the database returned it.
    static func canonical(sql value: String?, field: FieldDef?) -> String? {
        guard let value, !value.isEmpty else { return nil }
        switch field?.type {
        case .checkbox:
            return ["true", "1", "t", "yes"].contains(value.lowercased()) ? "true" : "false"
        case .number, .currency, .percent:
            return Double(value).map(number) ?? value
        default:
            return value
        }
    }

    /// The key as the record carries it.
    static func canonical(value: JSONValue?, field: FieldDef?) -> String? {
        switch value {
        case .none, .null: return nil
        case .bool(let flag): return flag ? "true" : "false"
        case .number(let value): return number(value)
        case .string(let text): return text.isEmpty ? nil : text
        case .array, .object:
            // Multi-selects and objects have no single value to group by; the
            // definition refuses them before it gets here.
            return nil
        }
    }

    /// Numbers print without a trailing `.0`, so 500 and 500.0 are one group.
    private static func number(_ value: Double) -> String {
        value == value.rounded() && abs(value) < 1e15
            ? String(Int64(value))
            : String(value)
    }
}
