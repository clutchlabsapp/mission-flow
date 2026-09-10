import Foundation

public struct LayoutFieldRef: Codable, Sendable, Equatable {
    public var fieldApiName: String
    public var readOnly: Bool
    /// Makes the field required on this layout even when the field itself is optional.
    public var required: Bool

    public init(fieldApiName: String, readOnly: Bool = false, required: Bool = false) {
        self.fieldApiName = fieldApiName
        self.readOnly = readOnly
        self.required = required
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        fieldApiName = try c.decode(String.self, forKey: .fieldApiName)
        readOnly = try c.decodeIfPresent(Bool.self, forKey: .readOnly) ?? false
        required = try c.decodeIfPresent(Bool.self, forKey: .required) ?? false
    }
}

public struct LayoutSection: Codable, Sendable, Equatable {
    public var label: String
    public var columns: Int
    public var collapsed: Bool
    public var fields: [LayoutFieldRef]

    public init(label: String, columns: Int = 2, collapsed: Bool = false, fields: [LayoutFieldRef]) {
        self.label = label
        self.columns = columns
        self.collapsed = collapsed
        self.fields = fields
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        label = try c.decode(String.self, forKey: .label)
        columns = try c.decodeIfPresent(Int.self, forKey: .columns) ?? 2
        collapsed = try c.decodeIfPresent(Bool.self, forKey: .collapsed) ?? false
        fields = try c.decode([LayoutFieldRef].self, forKey: .fields)
    }
}

/// A list of child records shown on a parent's detail page.
public struct RelatedList: Codable, Sendable, Equatable {
    public var label: String
    public var childObject: String
    /// Reference field on the child object pointing back at this record.
    public var viaField: String
    public var columns: [String]
    public var rowLimit: Int

    public init(label: String, childObject: String, viaField: String, columns: [String], rowLimit: Int = 10) {
        self.label = label
        self.childObject = childObject
        self.viaField = viaField
        self.columns = columns
        self.rowLimit = rowLimit
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        label = try c.decode(String.self, forKey: .label)
        childObject = try c.decode(String.self, forKey: .childObject)
        viaField = try c.decode(String.self, forKey: .viaField)
        columns = try c.decode([String].self, forKey: .columns)
        rowLimit = try c.decodeIfPresent(Int.self, forKey: .rowLimit) ?? 10
    }
}

public struct LayoutDef: Codable, Sendable, Equatable {
    public var sections: [LayoutSection]
    public var relatedLists: [RelatedList]
    /// Columns shown in the object's default list view.
    public var listViewColumns: [String]

    public init(sections: [LayoutSection], relatedLists: [RelatedList] = [], listViewColumns: [String] = []) {
        self.sections = sections
        self.relatedLists = relatedLists
        self.listViewColumns = listViewColumns
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        sections = try c.decode([LayoutSection].self, forKey: .sections)
        relatedLists = try c.decodeIfPresent([RelatedList].self, forKey: .relatedLists) ?? []
        listViewColumns = try c.decodeIfPresent([String].self, forKey: .listViewColumns) ?? []
    }
}
