import Foundation

public enum FilterOperator: String, Codable, Sendable {
    case eq, ne, lt, lte, gt, gte
    case contains, startsWith
    case includes          // any of the given values (picklist / multipicklist)
    case isNull, notNull
}

public struct ReportFilter: Codable, Sendable, Equatable {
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

public struct ReportSort: Codable, Sendable, Equatable {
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

/// Filters are combined with AND unless `filterLogic` supplies an expression
/// over 1-based filter indexes, e.g. "1 AND (2 OR 3)".
public struct ReportDef: Codable, Sendable, Equatable {
    public var objectApiName: String
    public var columns: [String]
    public var filters: [ReportFilter]
    public var filterLogic: String?
    public var sorts: [ReportSort]
    public var rowLimit: Int

    public init(
        objectApiName: String,
        columns: [String],
        filters: [ReportFilter] = [],
        filterLogic: String? = nil,
        sorts: [ReportSort] = [],
        rowLimit: Int = 500
    ) {
        self.objectApiName = objectApiName
        self.columns = columns
        self.filters = filters
        self.filterLogic = filterLogic
        self.sorts = sorts
        self.rowLimit = rowLimit
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        objectApiName = try c.decode(String.self, forKey: .objectApiName)
        columns = try c.decode([String].self, forKey: .columns)
        filters = try c.decodeIfPresent([ReportFilter].self, forKey: .filters) ?? []
        filterLogic = try c.decodeIfPresent(String.self, forKey: .filterLogic)
        sorts = try c.decodeIfPresent([ReportSort].self, forKey: .sorts) ?? []
        rowLimit = try c.decodeIfPresent(Int.self, forKey: .rowLimit) ?? 500
    }
}
