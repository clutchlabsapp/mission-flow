import Vapor

// Metadata types are returned directly from routes and posted by the admin UI.
extension ObjectSchema: Content {}
extension FieldDef: Content {}
extension ValidationRule: Content {}
extension PicklistValue: Content {}
extension LayoutDef: Content {}
extension LayoutSection: Content {}
extension LayoutFieldRef: Content {}
extension RelatedList: Content {}
extension ReportDef: Content {}
extension ReportFilter: Content {}
extension ReportSort: Content {}
extension PermissionSet: Content {}
extension ObjectPermission: Content {}
extension JSONValue: Content {}
