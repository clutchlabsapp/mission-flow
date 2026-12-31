import type { AdminType } from './adminTypes.ts'

export type FieldType =
  | 'text' | 'textarea' | 'email' | 'phone' | 'url'
  | 'number' | 'currency' | 'percent'
  | 'checkbox' | 'date' | 'datetime'
  | 'picklist' | 'multipicklist'
  | 'reference' | 'autoNumber' | 'formula'
  /** A count or total of related records, kept up to date by the server. */
  | 'rollup'
  /** A repeating section: a list of rows kept inside the record. */
  | 'repeat'

export interface PicklistValue {
  value: string
  label: string
  active: boolean
  /** On a list of relationships, the value the other person's side takes:
   *  child for parent. */
  reverse?: string
}

/** Only text-like fields can be encrypted: their values are for reading,
 * never for counting, totalling or sorting by. */
export const ENCRYPTABLE: FieldType[] = ['text', 'textarea', 'email', 'phone', 'url']

/** Whether the server has a key, from /admin/encryption. */
export interface EncryptionStatus { configured: boolean; minimumKeyLength: number }

export interface FieldDef {
  apiName: string
  label: string
  type: FieldType
  required?: boolean
  unique?: boolean
  indexed?: boolean
  helpText?: string
  defaultValue?: unknown
  /** Absent means tracked: field history is opt-out. */
  trackHistory?: boolean
  /** Stored encrypted; cannot be searched, filtered, sorted, grouped or totalled. */
  encrypted?: boolean
  maxLength?: number
  precision?: number
  scale?: number
  minValue?: number
  maxValue?: number
  picklistValues?: PicklistValue[]
  restrictedPicklist?: boolean
  /** A built-in list the screen offers: country codes, pronouns, genders or
   *  relationships (each naming its reverse) on a picklist, races and
   *  ethnicities on a multi-select, or a country's states on a text field. */
  valueList?: 'countries' | 'subdivisions' | 'pronouns' | 'genders' | 'raceEthnicity' | 'relationships'
  referenceTo?: string
  relationshipName?: string
  deleteConstraint?: 'cascade' | 'restrict' | 'setNull'
  formula?: string
  formulaReturnType?: FieldType
  rollup?: RollupDef
  /** A repeating section's own fields: the columns of each row. */
  fields?: FieldDef[]
  maxRows?: number
}

/** What a roll-up counts or totals: the records of a child object whose
 *  lookup (via) points at this record, narrowed by filters. */
export interface RollupDef {
  object: string
  via: string
  function: RollupFunction
  /** The child field totalled, compared or taken; absent for a count. */
  field?: string | null
  /** For first and last: the child's date that says which record is first. */
  orderBy?: string | null
  filters?: ViewFilter[]
  /** What the result is, set by the server: number for a count, otherwise
   *  the type of field. */
  resultType?: FieldType
  /** Set by the server for first and last: the taken field's choices, or
   *  the object its lookup points at, so the value shows as that field. */
  resultPicklistValues?: PicklistValue[]
  resultReferenceTo?: string | null
}

/** A roll-up can also take the first or last related record's value. */
export type RollupFunction = AggregateFunction | 'first' | 'last'

/** How a roll-up's value shows: as the field it took, for first and last. */
export function shownAs(field: FieldDef): FieldDef {
  if (field.type !== 'rollup' || !field.rollup) return field
  const kind = valueType(field) ?? 'number'
  return {
    ...field,
    type: kind,
    picklistValues: field.rollup.resultPicklistValues ?? field.picklistValues,
    referenceTo: field.rollup.resultReferenceTo ?? undefined,
  }
}

/** The kind of value a field holds: a formula's or roll-up's by what it gives. */
export function valueType(field?: FieldDef | null): FieldType | undefined {
  if (field?.type === 'formula') return field.formulaReturnType
  if (field?.type === 'rollup') return field.rollup?.resultType ?? 'number'
  return field?.type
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
  /** Share a private object's records with groups. */
  accessRules?: AccessRule[]
}

/** Shares a private object's records with groups: every record, or those
 *  passing all the filters. */
export interface AccessRule {
  apiName: string
  label: string
  /** Ids of the groups the records are shared with. */
  groups: string[]
  access: 'read' | 'edit'
  filters?: ViewFilter[]
  active: boolean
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
  /** Set when more records matched than were read to work out calculated fields. */
  checkedOnly?: number
}

export type FilterOperator =
  | 'eq' | 'ne' | 'lt' | 'lte' | 'gt' | 'gte'
  | 'contains' | 'startsWith' | 'includes' | 'isNull' | 'notNull'
  | 'today' | 'lastDays' | 'nextDays' | 'thisWeek' | 'thisMonth' | 'thisYear' | 'beforeToday' | 'afterToday'

export interface ViewFilter {
  field: string
  op: FilterOperator
  value?: unknown
}

export type AggregateFunction = 'count' | 'sum' | 'avg' | 'min' | 'max'

export interface ViewAggregate {
  function: AggregateFunction
  field?: string | null
}

/** A form whose entries a view reads instead of an object's records; rows,
 *  when set, is a repeating question to show a line per row of. */
export interface ViewForm {
  id: string
  rows?: string
}

export interface ViewDef {
  /** Blank for a view of a form's entries. */
  objectApiName: string
  form?: ViewForm | null
  columns: string[]
  filters: ViewFilter[]
  filterLogic?: string | null
  sorts: ColumnSort[]
  rowLimit: number
  summarizeBy: string[]
  aggregates: ViewAggregate[]
  /// Whether the records stay on screen under their group headings.
  showRows: boolean
  /** How the records are drawn. Absent is a table. */
  layout?: ViewLayout
  /** What a kanban groups by, a picklist, or where a calendar puts each
   *  record, a date or a date and time. */
  layoutField?: string
  /** When each record on a calendar ends. */
  endField?: string
}

export type ViewLayout = 'table' | 'kanban' | 'calendar' | 'grid'

export type ViewVisibility = 'private' | 'shared' | 'profiles'

export interface SavedView {
  id: string
  name: string
  description?: string | null
  objectApiName: string
  definition: ViewDef
  visibility: ViewVisibility
  visibleToProfiles: string[]
  isDefault: boolean
  createdBy?: string | null
  canEdit: boolean
  /** True for the view the caller's list of this object opens on. */
  pinned?: boolean
  updatedAt?: string
}

export interface ViewGroup {
  keys: (string | null)[]
  count: number
  values: Record<string, number | null>
  records: RecordDTO[]
}

export interface ViewSummaryResult {
  groups: ViewGroup[]
  total: ViewGroup
}

export interface ViewResult {
  definition: ViewDef
  columns: FieldDef[]
  /** Every field a view of a form's entries can use. */
  fields?: FieldDef[]
  /** Names of the records a form view's lookups point at, by id. */
  labels?: Record<string, string>
  page: RecordPage
  summary: ViewSummaryResult | null
}

/** An empty view of an object, for the builder to start from. */
export function blankView(objectApiName: string, columns: string[] = []): ViewDef {
  return {
    objectApiName,
    columns,
    filters: [],
    filterLogic: null,
    sorts: [],
    rowLimit: 50,
    summarizeBy: [],
    aggregates: [],
    showRows: true,
  }
}

/** A named set of people and other groups, which access rules share with. */
export interface UserGroup {
  id: string
  name: string
  description?: string | null
  /** Ids of the people directly in the group. */
  users: string[]
  /** Ids of the groups directly inside it. */
  groups: string[]
}

export interface UserPublic {
  id: string
  email: string
  name: string
  isAdmin: boolean
  /** Holds an admin permission type: only Profiles may change them. */
  holdsAdmin?: boolean
  isActive: boolean
  profileID?: string | null
  profileName?: string | null
  /** Two-step sign-in is set up; the profile requires it. */
  mfaEnabled?: boolean
  mfaRequired?: boolean
  pronouns?: string
  namePronunciation?: string
  /** The language they chose for themselves; blank means their browser decides. */
  language?: string
  /** When a password someone else gave them stops working; unset for their own. */
  passwordExpiresAt?: string | null
}

/** A language an administrator offers: its code, the name to show its
 *  people, and whether it may be chosen yet. A language being translated is
 *  listed so its progress shows, and left unpickable until it is ready. */
export interface OfferedLanguage {
  code: string
  label: string
  enabled: boolean
  /** Moves when an administrator changes its words; absent when none are saved. */
  stamp?: number
}

/** Setup › Languages: the list, and what has been written so far. */
export interface AdminLanguages {
  default: string
  offered: OfferedLanguage[]
  /** How many words the organization's own setup has to translate. */
  orgWords: number
  /** The keys written for each language. */
  saved: Record<string, string[]>
}

/** One word of the interface as an administrator has rewritten it: the text
 *  they typed, the English it was translated from, and whether they have
 *  checked it themselves. The English is kept so a word the app has since
 *  changed can be shown as out of date rather than quietly wrong. */
export interface TranslationRow {
  key: string
  text: string
  source: string
  reviewed: boolean
}

/** One language's words as the server knows them: the English everything
 *  here is translated from, one key to its text, and what has been saved
 *  over it. */
export interface TranslationWords {
  source: Record<string, string>
  saved: TranslationRow[]
}

/** The signed-in person's two-step sign-in. */
export interface MfaStatus {
  /** False on a server without ENCRYPTION_KEY: it cannot be set up. */
  available: boolean
  enabled: boolean
  required: boolean
  recoveryCodesLeft: number
}

/** The password step's answer when a code is needed next: type a code, or
 *  set two-step sign-in up because the profile requires it. */
export interface MfaChallenge {
  mfa: 'code' | 'enroll'
  ticket: string
}

/** A new secret being set up: a QR code to scan, and the same secret as
 *  text to type in by hand. */
export interface MfaSetupInfo {
  secret: string
  url: string
  qr: string
  issuer: string
  account: string
}

/** Recovery codes, shown once; and the person, when setup signed them in. */
export interface MfaConfirmed {
  recoveryCodes: string[]
  user?: UserPublic
}

export interface PermissionSet {
  objects: Record<string, ObjectPermission>
  fields: Record<string, FieldAccess>
  /** Give back payments made on forms whose entries they see. */
  refundPayments?: boolean
  /** The parts of Setup the profile opens. */
  adminTypes?: AdminType[]
}

export type ThemeMode = 'light' | 'dark' | 'system'

export interface Palette {
  accent: string
  sidebar: string
}

export interface Branding {
  /** The languages this install offers, sent with its look. */
  languages?: { default: string; offered: OfferedLanguage[] }
  /** The organization's time zone, such as America/Chicago. */
  timeZone?: string
  appName: string
  defaultMode: ThemeMode
  light: Palette
  dark: Palette
  hasLogo: boolean
  logoIsSvg: boolean
  logoVersion: string | null
}

/** Words by their whole key, such as `nav.page.home`. */
export type Words = Record<string, string>

export type TileKind = 'metric' | 'gauge' | 'bar' | 'column' | 'line' | 'pie' | 'donut' | 'table'

export interface DashboardTile {
  id: string
  viewId: string
  title?: string | null
  kind: TileKind
  /** An aggregate's key, or `count` for the record count every group carries. */
  measure: string
  target?: number | null
  width: number
}

export interface Dashboard {
  id: string
  name: string
  description?: string | null
  tiles: DashboardTile[]
  visibility: ViewVisibility
  visibleToProfiles: string[]
  createdBy?: string | null
  canEdit: boolean
  updatedAt?: string
}

/** What one tile drew, or why it couldn't. */
export interface TileResult {
  tileId: string
  viewName?: string
  objectApiName?: string
  definition?: ViewDef
  columns?: FieldDef[]
  fields?: FieldDef[]
  labels?: Record<string, string>
  page?: RecordPage
  summary?: ViewSummaryResult | null
  error?: string
}

export type AttachmentRole = 'attachment' | 'inline'

export interface AttachedFile {
  id: string
  fileId: string
  filename: string
  contentType: string
  size: number
  role: AttachmentRole
  attachedBy?: string | null
  attachedByName?: string | null
  createdAt?: string
  /** How many *other* records share these bytes. */
  attachedElsewhere: number
}

/** A comment in a record's feed. Mentions sit in the body as `@[Label](object/id)`. */
export interface RecordComment {
  id: string
  body: string
  authorId?: string | null
  authorName?: string | null
  createdAt?: string
  /** Where it was posted. */
  objectApiName: string
  recordId: string
  /** The record it was posted on, when it is here because it mentions this one. */
  recordLabel?: string | null
  mentionsThis: boolean
  canDelete: boolean
}

/** One field to order records by, ascending or descending. */
export interface ColumnSort {
  field: string
  direction: 'asc' | 'desc'
}

/** What a form adds to a field: whether it is shown and required, each a
 *  tick box a formula can override, and where it sits on the page. */
export interface FieldRules {
  /** Kept off the page; a hidden field saves only its default or calculation. */
  hidden?: boolean
  /** When set, decides instead of hidden. */
  hiddenWhen?: string
  /** When set, decides instead of required. */
  requiredWhen?: string
  /** When set, works out the default from the other answers instead of
   *  defaultValue, followed while the field is left blank. */
  defaultFormula?: string
  /** Twelfths of a row; 0 or missing is the whole row. */
  width?: number
  /** Starts a row, even if the one before has room. */
  newRow?: boolean
}

/** One field of a repeating question's rows. */
export interface FormColumn extends FieldDef, FieldRules {
  lookup?: FormLookup
}

/** One of a lookup's filters: a record field compared with a fixed value,
 *  or with an answer, as $Form.name or, in rows, $Row.name. */
export interface LookupFilter {
  field: string
  op: FilterOperator
  value?: unknown
  answer?: string
}

/** How a lookup question finds and shows records of its object. */
export interface FormLookup {
  /** Tests on the record's fields; a record is offered while they hold. */
  filters?: LookupFilter[]
  /** Joins the filters by number, as "(1 OR 2) AND 3"; blank means all. */
  logic?: string
  /** The fields that label each choice; none means the record's name. */
  show?: string[]
  /** The fields of the picked record the form's formulas may read, as
   *  lookup.field; they are sent to the page with each choice. */
  expose?: string[]
}

/** A question on a form: a field of its own, with its rules. */
export interface FormQuestion extends Omit<FieldDef, 'fields'>, FieldRules {
  fields?: FormColumn[]
  lookup?: FormLookup
}

/** Records a lookup offers, and whether typing more would find others. */
export interface LookupChoices {
  /** fields is what the lookup lets formulas read of the record. */
  choices: { id: string; label: string; fields?: Record<string, unknown> }[]
  more: boolean
}

export interface FormSection {
  label?: string
  fields: FormQuestion[]
}

export interface FormDefinition {
  title: string
  description?: string
  sections: FormSection[]
  /** In order; a new entry takes the first. */
  statuses: string[]
  submitLabel?: string
  successMessage?: string
  /** Emailed to the person who filled it in, at the address they gave. */
  confirmationEmail?: ConfirmationEmail
  /** Asks each person to pay once their entry is saved. */
  payment?: FormPayment
}

/** A form's payment: a fixed amount, or the answer to a question. */
export interface FormPayment {
  pluginId: string
  currency: string
  amount?: string
  amountQuestion?: string
  minimum?: string
  maximum?: string
  /** What the payer sees on the checkout page. */
  description: string
}

/** An installed plugin that takes payments. */
export interface PaymentPlugin { id: string; name: string; currencies: string[]; ready: boolean; enabled: boolean }

/** A payment on a form entry, as staff see it. */
export interface EntryPayment {
  id: string
  status: 'created' | 'pending' | 'completed' | 'failed' | 'cancelled' | 'expired' | 'mismatch' | 'refunded'
  amount: string
  currency: string
  externalId?: string
  error?: string
  plugin: string
  steps: { at: string; status: string; note?: string; by?: string }[]
  createdAt: string
  canRefund: boolean
}

/** The same plain-text message for everyone: no answers merged in. */
export interface ConfirmationEmail {
  accountId: string
  /** The email question whose answer it goes to. */
  toQuestion: string
  subject: string
  body: string
  /** Attaches a PDF of the person's answers. */
  attachPdf?: boolean
}

/** A form anyone with its link can fill in. */
export interface FormSummary {
  id: string
  name: string
  slug: string
  definition: FormDefinition
  isActive: boolean
  entries: number
  /** The rules that share the entries with groups. Without one, only
   *  administrators see them. */
  accessRules: AccessRule[]
  updatedAt?: string
}

/** One filled-in form. */
export interface FormEntry {
  id: string
  formId: string
  status: string
  data: Record<string, unknown>
  submittedAt: string
  updatedAt?: string
  updatedBy?: string
  /** What the viewer may do with it: read, or also change its status. */
  access: 'read' | 'edit'
}

/** A help page as the list shows it, in reading order. */
export interface HelpEntry {
  id: string
  slug: string
  title: string
  parentId: string | null
  position: number
  adminOnly: boolean
  /** Came with MissionFlow, so it can be reset. */
  shipped: boolean
  /** Differs from the version it came as. */
  edited: boolean
  /** A newer version came with an update, and the page's edits kept it out. */
  updateAvailable: boolean
}

export interface HelpPage extends HelpEntry {
  /** Rendered and made safe by the server. */
  html: string
  /** The markdown, for administrators. */
  body?: string
  updatedAt?: string
}

export interface HelpFound {
  slug: string
  title: string
  snippet: string
}

/** A view of a form's entries has no object, so this stands in for one:
 *  tables, group headings and charts read its fields the same way. */
export function formDetail(fields: FieldDef[], label: string): ObjectDetail {
  return {
    schema: {
      apiName: '', label, labelPlural: label, nameField: '', sharingModel: 'private', showInNavigation: false,
      fields, validationRules: [],
    },
    permission: { create: false, read: true, edit: false, delete: false, viewAll: true, modifyAll: false },
    fieldAccess: {},
  }
}

export type HomeItemType = 'view' | 'dashboard' | 'form' | 'newRecord'

/** One piece of a home page, as an administrator sets it. */
export interface HomeItem {
  type: HomeItemType
  /** A view, dashboard or form's id, or for a new record the object's API name. */
  ref: string
  title?: string | null
  /** How many of a view's rows show. */
  rows?: number
}

/** A home page, as the builder edits it. */
export interface HomePageDef {
  id: string
  name: string
  layout: string
  regions: HomeItem[][]
  isDefault: boolean
  profiles: string[]
  updatedAt?: string
}

/** One piece of a home page as the person opening it sees it. */
export interface HomeBlock extends HomeItem {
  name: string
  object?: string
  slug?: string
}

/** The caller's home page, holding only what they may see. */
export interface HomeOut {
  id: string
  name: string
  layout: string
  regions: HomeBlock[][]
}

/** When a scheduled job runs. Times of day are in the organization's time zone. */
export interface JobSchedule {
  kind: 'interval' | 'daily' | 'weekly' | 'repeat'
  seconds?: number
  /** "HH:MM", for daily and weekly. */
  at?: string
  /** 0 for Sunday through 6 for Saturday, for weekly. */
  weekday?: number
  /** For repeat: every so many units, counting from start, which is
   *  "YYYY-MM-DDTHH:MM". */
  count?: number
  unit?: RepeatUnit
  start?: string
}

export type RepeatUnit = 'minutes' | 'hours' | 'days'

/** A scheduled job as Setup › Scheduled jobs shows it. */
export interface ScheduledJob {
  id: string
  name: string
  description: string
  /** "MissionFlow", or the name of the plugin it comes from. */
  source: string
  schedule: JobSchedule
  default: JobSchedule
  custom: boolean
  paused: boolean
  running: boolean
  lastStarted: string | null
  lastStatus?: 'ok' | 'failed'
  lastError?: string
  durationMs: number
  nextRun: string | null
}
