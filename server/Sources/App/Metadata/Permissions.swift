import Foundation

public struct ObjectPermission: Codable, Sendable, Equatable {
    public var create: Bool
    public var read: Bool
    public var edit: Bool
    public var delete: Bool
    /// See every record of the object regardless of ownership or sharing model.
    public var viewAll: Bool
    /// Edit and delete every record of the object.
    public var modifyAll: Bool

    public init(create: Bool = false, read: Bool = false, edit: Bool = false, delete: Bool = false, viewAll: Bool = false, modifyAll: Bool = false) {
        self.create = create
        self.read = read
        self.edit = edit
        self.delete = delete
        self.viewAll = viewAll
        self.modifyAll = modifyAll
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        create = try c.decodeIfPresent(Bool.self, forKey: .create) ?? false
        read = try c.decodeIfPresent(Bool.self, forKey: .read) ?? false
        edit = try c.decodeIfPresent(Bool.self, forKey: .edit) ?? false
        delete = try c.decodeIfPresent(Bool.self, forKey: .delete) ?? false
        viewAll = try c.decodeIfPresent(Bool.self, forKey: .viewAll) ?? false
        modifyAll = try c.decodeIfPresent(Bool.self, forKey: .modifyAll) ?? false
    }

    public static let none = ObjectPermission()
    public static let full = ObjectPermission(create: true, read: true, edit: true, delete: true, viewAll: true, modifyAll: true)
}

public enum FieldAccess: String, Codable, Sendable {
    case hidden, read, edit
}

/// Everything a profile is allowed to do. Admins bypass this entirely.
public struct PermissionSet: Codable, Sendable, Equatable {
    /// Keyed by object apiName.
    public var objects: [String: ObjectPermission]
    /// Keyed by "objectApiName.fieldApiName". Missing entries default to `.edit`.
    public var fields: [String: FieldAccess]

    public init(objects: [String: ObjectPermission] = [:], fields: [String: FieldAccess] = [:]) {
        self.objects = objects
        self.fields = fields
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        objects = try c.decodeIfPresent([String: ObjectPermission].self, forKey: .objects) ?? [:]
        fields = try c.decodeIfPresent([String: FieldAccess].self, forKey: .fields) ?? [:]
    }

    public func object(_ apiName: String) -> ObjectPermission {
        objects[apiName] ?? .none
    }

    public func fieldAccess(object: String, field: String) -> FieldAccess {
        fields["\(object).\(field)"] ?? .edit
    }
}
