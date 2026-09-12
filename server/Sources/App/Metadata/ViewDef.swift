import Foundation

public enum FilterOperator: String, Codable, Sendable {
    case eq, ne, lt, lte, gt, gte
    case contains, startsWith
    case includes          // any of the given values (picklist / multipicklist)
    case isNull, notNull
}

public struct ViewFilter: Codable, Sendable, Equatable {
    public var field: String
    public var op: FilterOperator
    public var value: JSONValue?

    public init(field: String, op: FilterOperator, value: JSONValue? = nil) {
        self.field = field
        self.op = op
        self.value = value
    }
}

public enum SortDirection: String, Codable, Sendable {
    case asc, desc
}

public struct ViewSort: Codable, Sendable, Equatable {
    public var field: String
    public var direction: SortDirection

    public init(field: String, direction: SortDirection = .asc) {
        self.field = field
        self.direction = direction
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        field = try c.decode(String.self, forKey: .field)
        direction = try c.decodeIfPresent(SortDirection.self, forKey: .direction) ?? .asc
    }
}

/// What a summarized view works out for each group. `count` needs no field;
/// the rest need a number.
public enum AggregateFunction: String, Codable, Sendable {
    case count, sum, avg, min, max
}

public struct ViewAggregate: Codable, Sendable, Equatable {
    public var function: AggregateFunction
    /// Absent for `count`, which counts records rather than values.
    public var field: String?

    public init(function: AggregateFunction, field: String? = nil) {
        self.function = function
        self.field = field
    }

    /// The key this aggregate's value is returned under.
    public var key: String {
        field.map { "\(function.rawValue):\($0)" } ?? function.rawValue
    }
}

/// A view is one saved question about one object: which records, which columns,
/// in what order, and — when it is summarized — grouped by what.
///
/// Filters are combined with AND unless `filterLogic` supplies an expression
/// over 1-based filter indexes, e.g. "1 AND (2 OR 3)".
public struct ViewDef: Codable, Sendable, Equatable {
    public var objectApiName: String
    public var columns: [String]
    public var filters: [ViewFilter]
    public var filterLogic: String?
    public var sorts: [ViewSort]
    public var rowLimit: Int
    /// Up to two levels of grouping. Empty means a plain list.
    public var summarizeBy: [String]
    public var aggregates: [ViewAggregate]
    /// With a summary, whether the records themselves stay on screen under
    /// their group headings, or the view collapses to one row per group.
    public var showRows: Bool

    public static let maximumGroupings = 2

    public var isSummarized: Bool { !summarizeBy.isEmpty }

    public init(
        objectApiName: String,
        columns: [String],
        filters: [ViewFilter] = [],
        filterLogic: String? = nil,
        sorts: [ViewSort] = [],
        rowLimit: Int = 500,
        summarizeBy: [String] = [],
        aggregates: [ViewAggregate] = [],
        showRows: Bool = true
    ) {
        self.objectApiName = objectApiName
        self.columns = columns
        self.filters = filters
        self.filterLogic = filterLogic
        self.sorts = sorts
        self.rowLimit = rowLimit
        self.summarizeBy = summarizeBy
        self.aggregates = aggregates
        self.showRows = showRows
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        objectApiName = try c.decode(String.self, forKey: .objectApiName)
        columns = try c.decode([String].self, forKey: .columns)
        filters = try c.decodeIfPresent([ViewFilter].self, forKey: .filters) ?? []
        filterLogic = try c.decodeIfPresent(String.self, forKey: .filterLogic)
        sorts = try c.decodeIfPresent([ViewSort].self, forKey: .sorts) ?? []
        rowLimit = try c.decodeIfPresent(Int.self, forKey: .rowLimit) ?? 500
        summarizeBy = try c.decodeIfPresent([String].self, forKey: .summarizeBy) ?? []
        aggregates = try c.decodeIfPresent([ViewAggregate].self, forKey: .aggregates) ?? []
        showRows = try c.decodeIfPresent(Bool.self, forKey: .showRows) ?? true
    }
}
