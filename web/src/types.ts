export type FieldType =
  | 'text' | 'textarea' | 'email' | 'phone' | 'url'
  | 'number' | 'currency' | 'percent'
  | 'checkbox' | 'date' | 'datetime'
  | 'picklist' | 'multipicklist'
  | 'reference' | 'autoNumber' | 'formula'

export interface PicklistValue {
  value: string
  label: string
  active: boolean
}

export interface FieldDef {
  apiName: string
  label: string
  type: FieldType
  required?: boolean
  unique?: boolean
  indexed?: boolean
  helpText?: string
  defaultValue?: unknown
  maxLength?: number
  precision?: number
  scale?: number
  minValue?: number
  maxValue?: number
  picklistValues?: PicklistValue[]
  restrictedPicklist?: boolean
  referenceTo?: string
  relationshipName?: string
  deleteConstraint?: 'cascade' | 'restrict' | 'setNull'
  formula?: string
  formulaReturnType?: FieldType
}

export interface ValidationRule {
  apiName: string
  label: string
  condition: string
  errorMessage: string
  errorField?: string | null
  active: boolean
}

export interface ObjectSchema {
  apiName: string
  label: string
  labelPlural: string
  description?: string
  nameField: string
  sharingModel: 'private' | 'publicRead' | 'publicReadWrite'
  showInNavigation: boolean
  displayOrder?: number | null
  fields: FieldDef[]
  validationRules: ValidationRule[]
}

export interface ObjectPermission {
  create: boolean
  read: boolean
  edit: boolean
  delete: boolean
  viewAll: boolean
  modifyAll: boolean
}

export type FieldAccess = 'hidden' | 'read' | 'edit'

export interface ObjectSummary {
  apiName: string
  label: string
  labelPlural: string
  showInNavigation: boolean
  displayOrder?: number | null
  permission: ObjectPermission
}

export interface ObjectDetail {
  schema: ObjectSchema
  permission: ObjectPermission
  fieldAccess: Record<string, FieldAccess>
}

export interface LayoutFieldRef {
  fieldApiName: string
  readOnly: boolean
  required: boolean
}

export interface LayoutSection {
  label: string
  columns: number
  collapsed: boolean
  fields: LayoutFieldRef[]
}

export interface RelatedList {
  label: string
  childObject: string
  viaField: string
  columns: string[]
  rowLimit: number
}

export interface LayoutDef {
  sections: LayoutSection[]
  relatedLists: RelatedList[]
  listViewColumns: string[]
}

export type RecordData = Record<string, unknown>

export interface RecordRef {
  id: string
  label: string
}

export interface RecordDTO {
  id: string
  objectApiName: string
  data: RecordData
  references: Record<string, RecordRef>
  ownerId?: string | null
  ownerName?: string | null
  createdAt?: string
  updatedAt?: string
  canEdit: boolean
  canDelete: boolean
}

export interface RecordPage {
  records: RecordDTO[]
  total: number
  page: number
  pageSize: number
}

export type FilterOperator =
  | 'eq' | 'ne' | 'lt' | 'lte' | 'gt' | 'gte'
  | 'contains' | 'startsWith' | 'includes' | 'isNull' | 'notNull'

export interface ReportFilter {
  field: string
  op: FilterOperator
  value?: unknown
}

export interface ReportDef {
  objectApiName: string
  columns: string[]
  filters: ReportFilter[]
  filterLogic?: string | null
  sorts: { field: string; direction: 'asc' | 'desc' }[]
  rowLimit: number
}

export interface ReportSummary {
  id: string
  name: string
  description?: string | null
  definition: ReportDef
  updatedAt?: string
}

export interface UserPublic {
  id: string
  email: string
  name: string
  isAdmin: boolean
  isActive: boolean
  profileID?: string | null
  profileName?: string | null
}

export interface PermissionSet {
  objects: Record<string, ObjectPermission>
  fields: Record<string, FieldAccess>
}

export type ThemeMode = 'light' | 'dark' | 'system'

export interface Palette {
  accent: string
  sidebar: string
}

export interface Branding {
  appName: string
  defaultMode: ThemeMode
  light: Palette
  dark: Palette
  hasLogo: boolean
  logoVersion: string | null
}
