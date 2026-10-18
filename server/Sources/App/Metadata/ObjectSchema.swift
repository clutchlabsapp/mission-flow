import Foundation

public enum FieldType: String, Codable, Sendable, CaseIterable {
    case text, textarea, email, phone, url
    case number, currency, percent
    case checkbox
    case date, datetime
    case picklist, multipicklist
    case reference
    case autoNumber
    case formula
}

public struct PicklistValue: Codable, Sendable, Equatable {
    public var value: String
    public var label: String
    public var active: Bool

    public init(value: String, label: String, active: Bool = true) {
        self.value = value
        self.label = label
        self.active = active
    }
}

/// What happens to child records when the referenced parent is deleted.
public enum DeleteConstraint: String, Codable, Sendable {
    case cascade    // delete the children too (master-detail style)
    case restrict   // block the parent delete
    case setNull    // clear the lookup (default)
}

public struct FieldDef: Codable, Sendable, Equatable {
    public var apiName: String
    public var label: String
    public var type: FieldType
    public var required: Bool
    public var unique: Bool
    /// Gives this field its own database index, so filters and sorts on it stop
    /// scanning every record of the object.
    public var indexed: Bool
    public var helpText: String?
    public var defaultValue: JSONValue?
    /// Whether changes to this field are kept in the permanent audit trail.
    /// Absent means yes: history is opt-out, because a field nobody thought to
    /// tick is exactly the one an auditor asks about later.
    public var trackHistory: Bool?
    /// Stored encrypted with ENCRYPTION_KEY. Such a field can be read and
    /// edited like any other, but not searched, filtered, sorted, grouped,
    /// totalled, indexed or kept unique. Text-like types only.
    public var encrypted: Bool

    // text
    public var maxLength: Int?
    // number / currency / percent
    public var precision: Int?
    public var scale: Int?
    public var minValue: Double?
    public var maxValue: Double?
    // picklist
    public var picklistValues: [PicklistValue]?
    public var restrictedPicklist: Bool?
    // reference
    public var referenceTo: String?
    public var relationshipName: String?
    public var deleteConstraint: DeleteConstraint?
    // formula
    public var formula: String?
    public var formulaReturnType: FieldType?

    public init(
        apiName: String,
        label: String,
        type: FieldType,
        required: Bool = false,
        unique: Bool = false,
        indexed: Bool = false,
        helpText: String? = nil,
        defaultValue: JSONValue? = nil,
        trackHistory: Bool? = nil,
        encrypted: Bool = false,
        maxLength: Int? = nil,
        precision: Int? = nil,
        scale: Int? = nil,
        minValue: Double? = nil,
        maxValue: Double? = nil,
        picklistValues: [PicklistValue]? = nil,
        restrictedPicklist: Bool? = nil,
        referenceTo: String? = nil,
        relationshipName: String? = nil,
        deleteConstraint: DeleteConstraint? = nil,
        formula: String? = nil,
        formulaReturnType: FieldType? = nil
    ) {
        self.apiName = apiName
        self.label = label
        self.type = type
        self.required = required
        self.unique = unique
        self.indexed = indexed
        self.helpText = helpText
        self.defaultValue = defaultValue
        self.trackHistory = trackHistory
        self.encrypted = encrypted
        self.maxLength = maxLength
        self.precision = precision
        self.scale = scale
        self.minValue = minValue
        self.maxValue = maxValue
        self.picklistValues = picklistValues
        self.restrictedPicklist = restrictedPicklist
        self.referenceTo = referenceTo
        self.relationshipName = relationshipName
        self.deleteConstraint = deleteConstraint
        self.formula = formula
        self.formulaReturnType = formulaReturnType
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        apiName = try c.decode(String.self, forKey: .apiName)
        label = try c.decode(String.self, forKey: .label)
        type = try c.decode(FieldType.self, forKey: .type)
        required = try c.decodeIfPresent(Bool.self, forKey: .required) ?? false
        unique = try c.decodeIfPresent(Bool.self, forKey: .unique) ?? false
        indexed = try c.decodeIfPresent(Bool.self, forKey: .indexed) ?? false
        helpText = try c.decodeIfPresent(String.self, forKey: .helpText)
        defaultValue = try c.decodeIfPresent(JSONValue.self, forKey: .defaultValue)
        trackHistory = try c.decodeIfPresent(Bool.self, forKey: .trackHistory)
        encrypted = try c.decodeIfPresent(Bool.self, forKey: .encrypted) ?? false
        maxLength = try c.decodeIfPresent(Int.self, forKey: .maxLength)
        precision = try c.decodeIfPresent(Int.self, forKey: .precision)
        scale = try c.decodeIfPresent(Int.self, forKey: .scale)
        minValue = try c.decodeIfPresent(Double.self, forKey: .minValue)
        maxValue = try c.decodeIfPresent(Double.self, forKey: .maxValue)
        picklistValues = try c.decodeIfPresent([PicklistValue].self, forKey: .picklistValues)
        restrictedPicklist = try c.decodeIfPresent(Bool.self, forKey: .restrictedPicklist)
        referenceTo = try c.decodeIfPresent(String.self, forKey: .referenceTo)
        relationshipName = try c.decodeIfPresent(String.self, forKey: .relationshipName)
        deleteConstraint = try c.decodeIfPresent(DeleteConstraint.self, forKey: .deleteConstraint)
        formula = try c.decodeIfPresent(String.self, forKey: .formula)
        formulaReturnType = try c.decodeIfPresent(FieldType.self, forKey: .formulaReturnType)
    }

    /// Formula fields are computed on read and never stored.
    public var isComputed: Bool { type == .formula }

    /// A formula field has no stored value to have changed, so it is never
    /// tracked whatever the flag says.
    public var tracksHistory: Bool { !isComputed && (trackHistory ?? true) }

    /// Lookups back related lists, unique fields are checked on every save, and
    /// auto-numbers need their high-water mark — all three are indexed whether
    /// or not an admin ticked the box.
    public var needsIndex: Bool {
        guard !isComputed else { return false }
        return indexed || unique || type == .reference || type == .autoNumber
    }
}

/// Blocks a save when `condition` evaluates to true.
public struct ValidationRule: Codable, Sendable, Equatable {
    public var apiName: String
    public var label: String
    public var condition: String
    public var errorMessage: String
    /// When set, the error is attached to this field instead of the whole record.
    public var errorField: String?
    public var active: Bool

    public init(apiName: String, label: String, condition: String, errorMessage: String, errorField: String? = nil, active: Bool = true) {
        self.apiName = apiName
        self.label = label
        self.condition = condition
        self.errorMessage = errorMessage
        self.errorField = errorField
        self.active = active
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        apiName = try c.decode(String.self, forKey: .apiName)
        label = try c.decode(String.self, forKey: .label)
        condition = try c.decode(String.self, forKey: .condition)
        errorMessage = try c.decode(String.self, forKey: .errorMessage)
        errorField = try c.decodeIfPresent(String.self, forKey: .errorField)
        active = try c.decodeIfPresent(Bool.self, forKey: .active) ?? true
    }
}

/// Org-wide default visibility for records of an object.
public enum SharingModel: String, Codable, Sendable {
    case privateAccess = "private"   // only the owner (and viewAll holders) can see it
    case publicRead = "publicRead"
    case publicReadWrite = "publicReadWrite"
}

public struct ObjectSchema: Codable, Sendable, Equatable {
    public var apiName: String
    public var label: String
    public var labelPlural: String
    public var description: String?
    /// Field whose value titles the record in lists, lookups and page headers.
    public var nameField: String
    public var sharingModel: SharingModel
    /// Junction objects are reached through related lists, not the nav bar.
    public var showInNavigation: Bool
    /// Lower numbers sort first in the nav; unset sorts last, alphabetically.
    public var displayOrder: Int?
    public var fields: [FieldDef]
    public var validationRules: [ValidationRule]

    public init(
        apiName: String,
        label: String,
        labelPlural: String,
        description: String? = nil,
        nameField: String,
        sharingModel: SharingModel = .publicRead,
        showInNavigation: Bool = true,
        displayOrder: Int? = nil,
        fields: [FieldDef],
        validationRules: [ValidationRule] = []
    ) {
        self.apiName = apiName
        self.label = label
        self.labelPlural = labelPlural
        self.description = description
        self.nameField = nameField
        self.sharingModel = sharingModel
        self.showInNavigation = showInNavigation
        self.displayOrder = displayOrder
        self.fields = fields
        self.validationRules = validationRules
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        apiName = try c.decode(String.self, forKey: .apiName)
        label = try c.decode(String.self, forKey: .label)
        labelPlural = try c.decode(String.self, forKey: .labelPlural)
        description = try c.decodeIfPresent(String.self, forKey: .description)
        nameField = try c.decode(String.self, forKey: .nameField)
        sharingModel = try c.decodeIfPresent(SharingModel.self, forKey: .sharingModel) ?? .publicRead
        showInNavigation = try c.decodeIfPresent(Bool.self, forKey: .showInNavigation) ?? true
        displayOrder = try c.decodeIfPresent(Int.self, forKey: .displayOrder)
        fields = try c.decode([FieldDef].self, forKey: .fields)
        validationRules = try c.decodeIfPresent([ValidationRule].self, forKey: .validationRules) ?? []
    }

    public func field(_ apiName: String) -> FieldDef? {
        fields.first { $0.apiName == apiName }
    }

    public var referenceFields: [FieldDef] {
        fields.filter { $0.type == .reference }
    }

    public var trackedFields: [FieldDef] {
        fields.filter(\.tracksHistory)
    }

    /// The fields list-view search covers: the name field when it is stored, or
    /// every stored text-like field when the name is calculated.
    ///
    /// One definition, used by the search query, the SQLite search index and
    /// the Postgres trigram indexes, so the three cannot disagree about what
    /// "searchable" means.
    public var searchableFields: [FieldDef] {
        if let name = field(nameField), !name.isComputed, !name.encrypted {
            return [name]
        }
        // An encrypted value is different every time it is stored, so there
        // is nothing in the database to match a search term against.
        return fields.filter {
            !$0.isComputed && !$0.encrypted
                && [.text, .textarea, .email, .phone, .url, .picklist, .autoNumber].contains($0.type)
        }
    }
}
