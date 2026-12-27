// The shape of a model: what an admin builds for it through Setup. Each
// model's spec.ts fills these in; lib/admin/ turns them into clicks.

export type FieldType =
  | 'text' | 'textarea' | 'email' | 'phone' | 'url'
  | 'number' | 'currency' | 'percent' | 'checkbox'
  | 'date' | 'datetime' | 'picklist' | 'multipicklist'
  | 'reference' | 'autoNumber' | 'formula' | 'rollup'

/** A roll-up: a count or total of the related records that look this
 *  record up, as the roll-up editor words it. */
export interface RollupSpec {
  /** The related records, by plural label, such as "Enrollments". */
  of: string
  /** The lookup on them that points here, by label, when there are two. */
  via?: string
  fn: 'Count' | 'Sum' | 'Average' | 'Smallest' | 'Largest' | 'First' | 'Last'
  /** The field summed, averaged or compared, by label. */
  field?: string
  /** For First or Last: the field the related records are ordered by, by
   *  label, in the "Earliest by" or "Latest by" box. */
  by?: string
  /** Only count related records where these match. */
  filters?: FilterSpec[]
}

export interface FieldSpec {
  apiName: string
  label: string
  type: FieldType
  required?: boolean
  /** Picklist values, as labels; each value's name is made from its label. */
  options?: string[]
  /** For a reference: the object it points at. */
  referenceTo?: string
  /** For a formula. */
  formula?: string
  /** For a roll-up. */
  rollup?: RollupSpec
  helpText?: string
}

/** A rule that blocks a save when its condition is true. */
export interface RuleSpec {
  apiName: string
  label: string
  condition: string
  message: string
  /** The field the message shows on, by label; else the whole record. */
  field?: string
}

export interface ObjectSpec {
  apiName: string
  label: string
  plural: string
  /** The Name field every new object starts with, relabelled; or replaced by
   *  another field as the record's name. */
  name?: { label?: string; field?: string }
  fields: FieldSpec[]
  /** Fields to add to an object that already exists, such as Person. */
  existing?: boolean
  /** Who sees records someone else owns; public read/write when left out. */
  sharing?: 'private' | 'publicRead' | 'publicReadWrite'
  rules?: RuleSpec[]
  /** Access rules, which only apply while the object is private. */
  accessRules?: AccessRuleSpec[]
}

/** c, r, e, d for create, read, edit, delete; V and M for view all and
 *  modify all. "re" reads and edits. */
export type Access = string

export interface ProfileSpec {
  name: string
  /** By plural label, as the profile screen lists them: { People: "cre" }. */
  objects: Record<string, Access>
}

export interface UserSpec {
  /** Who they are in the model, such as "Front desk". */
  role: string
  name: string
  email: string
  profile: string
}

/** Fields are named by their labels, as the view builder shows them. */
export interface FilterSpec {
  field: string
  /** As the builder words it: equals, not equal to, less than, at most,
   *  greater than, at least, contains, starts with, includes, is blank,
   *  is not blank. */
  op: string
  value?: string
}

/** An access rule on a private object: which user groups get to see its
 *  records, and which of them. */
export interface AccessRuleSpec {
  label: string
  /** User groups by name; a group's own groups count too, so a member of
   *  one of those gets the access as well. */
  groups: string[]
  access: 'Read only' | 'Read and edit'
  filters?: FilterSpec[]
  /** Unticked "Active", so the rule is kept but switched off. */
  inactive?: boolean
}

/** The usual rule on a form: a group works through every entry, moving
 *  each along its statuses. */
export const worksEntries = (group: string): AccessRuleSpec => ({
  label: `${group} work through the entries`, groups: [group], access: 'Read and edit',
})

export interface ViewSpec {
  name: string
  /** The object's API name. */
  object: string
  columns: string[]
  filters?: FilterSpec[]
  groupBy?: string[]
  totals?: { fn: 'count' | 'sum' | 'avg' | 'min' | 'max'; field: string }[]
  sort?: { field: string; direction: 'asc' | 'desc' }
  /** Profiles it is shared with; none keeps it to admins. */
  sharedWith?: string[]
  /** How it draws its records, as the builder words it, with the field a
   *  kanban makes columns from or a calendar puts records on, and a
   *  calendar's end. A table when absent. */
  layout?: { as: 'Kanban board' | 'Calendar' | 'Editable grid'; field?: string; end?: string }
}

export interface TileSpec {
  view: string
  /** As the builder words it: Big number, Progress to a target, Column
   *  chart, Bar chart, Line chart, Pie chart, Donut chart, The view’s own table. */
  drawAs: string
  title?: string
  /** "count", or a total of the view's, such as "sum:paidAmount". */
  figure?: string
}

export interface DashboardSpec {
  name: string
  tiles: TileSpec[]
  sharedWith?: string[]
}

export interface QuestionSpec {
  label: string
  /** What formulas call it; made from the label when left out. */
  name?: string
  type: Exclude<FieldType, 'rollup'> | 'repeat'
  required?: boolean
  options?: string[]
  /** For a record lookup question: the object, the fields each choice
   *  shows, and the fields the form's formulas may read (by label). */
  lookupOf?: string
  lookupShows?: string[]
  lookupReads?: string[]
  /** For a calculated question, and how its answer is shown, such as
   *  "Amount of money". */
  formula?: string
  shownAs?: string
  /** A repeating question's own questions. */
  rows?: QuestionSpec[]
  /** Shown only when this is true, such as `concerns = "yes"`. */
  shownWhen?: string
  /** Never shown: it holds its default, which the server works out again. */
  hidden?: boolean
  /** A default worked out from the other answers, such as `qty * item.price`. */
  defaultFormula?: string
}

/** Taking a payment once an entry is saved (the form's Payment card). */
export interface PaymentSpec {
  /** The plugin, by name, such as "Square". */
  plugin: string
  currency: string
  /** What they're paying for, shown on the payment page. */
  description: string
  /** A fixed amount, or the label of the question whose answer is the amount. */
  amount?: string
  amountQuestion?: string
}

export interface FormSpec {
  name: string
  slug: string
  title: string
  questions: QuestionSpec[]
  statuses?: string[]
  /** Access rules that share its entries with user groups; with none, only
   *  administrators see them. */
  entryAccess?: AccessRuleSpec[]
  /** An email to each person who fills it in. */
  confirmation?: ConfirmationSpec
  payment?: PaymentSpec
}

export interface ConfirmationSpec {
  /** The email account it comes from, by name. */
  account: string
  /** The Email question it goes to, by label. */
  to: string
  subject: string
  message: string
  /** Attach a PDF of their answers. */
  attachPdf?: boolean
}

export type HomeItemSpec = { view: string; rows?: number } | { dashboard: string } | { form: string } | { newRecord: string }

export interface HomePageSpec {
  name: string
  /** As the builder names it: One column, Two columns, Narrow left… */
  layout: string
  /** What goes in each column, in order. */
  columns: HomeItemSpec[][]
  profiles: string[]
}

/** A sidebar link as the builder offers it: its kind and its title, such
 *  as { type: 'Object', title: 'Courses' } or { type: 'App page', title: 'Home' }. */
export interface SidebarItemSpec { type: string; title: string }

export interface SidebarSpec {
  name: string
  groups: { title: string; items: SidebarItemSpec[] }[]
  profiles: string[]
}

/** An email account staff can send from (Setup › Email). */
export interface EmailAccountSpec {
  name: string
  fromAddress: string
  fromName: string
  /** The SMTP server's name; never reached, as test runs only log email. */
  server: string
  profiles: string[]
}

/** A list of child records at the bottom of a record's page (Layout ›
 *  Related lists). */
export interface RelatedListSpec {
  /** The child object's plural label, such as "Shift Signups". */
  child: string
  /** The lookup on the child that points back, when it has more than one. */
  via?: string
  /** Columns besides the child's name. */
  columns?: string[]
}

/** A user group in Setup › User groups. People join it by name; a group
 *  can sit inside other groups, whose members then count as members too. */
export interface GroupSpec {
  name: string
  description?: string
  /** People, by the name they are entered under, such as "Jamal Reed". */
  members?: string[]
  /** Groups inside this one, by name. */
  groups?: string[]
}

export interface ModelSpec {
  name: string
  objects: ObjectSpec[]
  /** Roll-up fields, added once every object they count exists. */
  rollups?: { object: string; fields: FieldSpec[] }[]
  /** Fields put on the page of objects that already have a layout. */
  layouts: { object: string; fields: string[] }[]
  /** Related lists added to objects' pages, by object API name. */
  relatedLists?: Record<string, RelatedListSpec[]>
  profiles: ProfileSpec[]
  users: UserSpec[]
  /** User groups, made after the people in them and before the objects
   *  whose access rules name them. */
  userGroups?: GroupSpec[]
  views: ViewSpec[]
  dashboards: DashboardSpec[]
  forms: FormSpec[]
  homePages: HomePageSpec[]
  sidebars: SidebarSpec[]
  emailAccounts: EmailAccountSpec[]
}
