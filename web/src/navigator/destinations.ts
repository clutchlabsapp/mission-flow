/** Everything the search box can jump to: pages, objects, views, setup
 *  screens, fields, people and the actions that fit the page you are on.
 *  Only what the person may open is listed; the server still checks. */
import { holdsAny, opensSetup, type AdminType } from '../adminTypes.ts'
import { score } from './match.ts'
import { t } from '../i18n.ts'

/** The short tag beside a result, which tells apart things with the same
 *  name, such as the People object and the Users setup page. */
export type Tag =
  | 'Page' | 'Object' | 'New' | 'View' | 'Dashboard' | 'Help' | 'Setup'
  | 'Field' | 'User' | 'Profile' | 'Group' | 'Form' | 'Home page' | 'Sidebar' | 'Plugin' | 'Action' | 'Record'

const TAG_KEYS: Record<Tag, string> = {
  Page: 'tag.page', Object: 'common.object', New: 'common.new', View: 'common.view', Dashboard: 'common.dashboard', Help: 'nav.page.help', Setup: 'nav.section.setup', Field: 'common.field', User: 'common.user', Profile: 'common.profile', Group: 'tag.group', Form: 'common.form', 'Home page': 'tag.homePage', Sidebar: 'tag.sidebar', Plugin: 'common.plugin', Action: 'common.action', Record: 'common.record',
}
export const tagLabel = (tag: Tag) => t(TAG_KEYS[tag])

export interface Destination {
  key: string
  label: string
  to: string
  tag: Tag
  /** A second line: the object a view is on, a user's email. */
  detail?: string
  /** Other words people use for it: "trash" for the Recycle Bin. */
  keywords?: string[]
  /** It does or makes something, so ">" (actions only) lists it. */
  action?: boolean
}

export interface ObjectInfo {
  apiName: string
  label: string
  labelPlural: string
  permission: { read: boolean; create: boolean; edit: boolean }
}

export interface ScreenInfo { plugin: string; pluginName: string; screen: string; title: string }

export interface NavigationItem { id: string; name: string; objectApiName?: string; detail?: string; canEdit?: boolean; noEntries?: boolean }

/** What GET /api/navigation returns. */
export interface NavigationData {
  views: NavigationItem[]
  dashboards: NavigationItem[]
  help: NavigationItem[]
  forms: NavigationItem[]
  users: NavigationItem[]
  profiles: NavigationItem[]
  groups?: NavigationItem[]
  fields: NavigationItem[]
  homePages?: NavigationItem[]
  sidebars?: NavigationItem[]
}

/** The page the person is on, for the actions that fit it. */
export interface Here { name: string; params: Record<string, string> }

export interface Inputs {
  /** On the Admin profile, which may change every record. */
  isAdmin: boolean
  /** The parts of Setup the person holds. */
  adminTypes: AdminType[]
  /** In the desktop app, which adds its own setup page. */
  desktop?: boolean
  objects: ObjectInfo[]
  screens: ScreenInfo[]
  navigation: NavigationData | null
  here: Here | null
}

/** Route names the search box leads to, directly or as an action. A test
 *  holds the router to this list, so a new page cannot be forgotten. */
export const COVERED_ROUTES = [
  'home', 'object-list', 'record-new', 'record-detail', 'record-edit',
  'views', 'view-new', 'view-run', 'view-edit',
  'dashboards', 'dashboard-new', 'dashboard', 'dashboard-edit',
  'entries', 'form-entries', 'plugin-screen', 'help', 'account',
  'admin', 'admin-objects', 'admin-object', 'admin-layout',
  'admin-home-pages', 'admin-home-page-new', 'admin-home-page',
  'admin-sidebars', 'admin-sidebar-new', 'admin-sidebar', 'admin-users', 'admin-profiles', 'admin-groups', 'admin-single-sign-on', 'admin-jobs', 'admin-branding', 'admin-languages', 'admin-translations', 'admin-translations-language',
  'admin-plugins', 'admin-email', 'admin-tokens', 'admin-forms', 'admin-form-new',
  'admin-form', 'admin-import', 'admin-recycle-bin', 'admin-audit', 'admin-computer', 'admin-support',
]
/** Route names it deliberately leaves out. */
export const NOT_DESTINATIONS = [
  'login', // only for people signed out, who have no search box
  'reset-password', // the same, for someone who forgot theirs
  'public-form', // reached by a form's own link, and shown without the app
  'welcome', // the desktop app's first-run screen, before anyone signs in
]

const SETUP = ['setup', 'admin', 'settings']

interface Page { path: string; label: string; keywords: string[]; admin?: boolean; action?: boolean; desktop?: boolean }

const PAGES: Page[] = [
  { path: '/', get label() { return t('nav.page.home') }, keywords: ['start', 'welcome'] },
  { path: '/views', get label() { return t('nav.page.views') }, keywords: ['reports', 'lists', 'analyze'] },
  { path: '/views/new', get label() { return t('common.newView') }, get keywords() { return [t('destinations.createView'), t('destinations.newReport'), t('destinations.addView')] }, action: true },
  { path: '/dashboards', get label() { return t('nav.page.dashboards') }, keywords: ['charts', 'analyze'] },
  { path: '/dashboards/new', get label() { return t('destinations.newDashboard') }, get keywords() { return [t('destinations.createDashboard'), t('destinations.addDashboard')] }, action: true },
  { path: '/help', get label() { return t('nav.page.help') }, keywords: ['docs', 'documentation', 'guide', 'manual'] },
  { path: '/account', get label() { return t('common.myAccount') }, get keywords() { return ['me', t('destinations.twoStepSignIn'), 'mfa', '2fa', 'authenticator', 'security', t('destinations.recoveryCodes')] } },
  { path: '/admin', get label() { return t('destinations.setupOverview') }, get keywords() { return [...SETUP, 'overview', 'storage', t('destinations.databaseSize'), 'system'] }, admin: true },
  { path: '/admin/objects', get label() { return t('nav.admin.objects') }, keywords: [...SETUP, 'objects', 'schema', 'fields'], admin: true },
  { path: '/admin/objects?new=1', get label() { return t('common.newObject') }, get keywords() { return [t('destinations.createObject'), t('destinations.addObject'), t('destinations.newRecordType')] }, admin: true, action: true },
  { path: '/admin/home-pages', get label() { return t('nav.admin.homePages') }, keywords: [...SETUP, 'home', 'landing', 'layout'], admin: true },
  { path: '/admin/home-pages/new', get label() { return t('common.newHomePage') }, get keywords() { return [t('destinations.createHomePage'), t('destinations.addHomePage')] }, admin: true, action: true },
  { path: '/admin/sidebars', get label() { return t('nav.admin.sidebars') }, keywords: [...SETUP, 'menu', 'navigation', 'nav'], admin: true },
  { path: '/admin/sidebars/new', get label() { return t('common.newSidebar') }, get keywords() { return [t('destinations.createSidebar'), t('destinations.addSidebar'), t('destinations.newMenu')] }, admin: true, action: true },
  { path: '/admin/users', get label() { return t('nav.admin.users') }, keywords: [...SETUP, 'people', 'accounts', 'logins', 'staff'], admin: true },
  { path: '/admin/groups', get label() { return t('nav.admin.groups') }, get keywords() { return [...SETUP, 'groups', 'teams', 'sharing', t('destinations.accessRules')] }, admin: true },
  { path: '/admin/single-sign-on', get label() { return t('nav.admin.singleSignOn') }, keywords: [...SETUP, 'sso', 'oidc', 'openid', 'identity provider', 'idp', 'okta', 'entra', 'google'], admin: true },
  { path: '/admin/jobs', get label() { return t('nav.admin.jobs') }, get keywords() { return [...SETUP, 'jobs', 'schedule', 'background', t('destinations.timeZone'), 'timezone', 'cron'] }, admin: true },
  { path: '/admin/profiles', get label() { return t('nav.admin.profiles') }, keywords: [...SETUP, 'permissions', 'roles', 'access', 'security'], admin: true },
  { path: '/admin/branding', get label() { return t('nav.admin.branding') }, keywords: [...SETUP, 'logo', 'colors', 'theme', 'name'], admin: true },
  { path: '/admin/languages', get label() { return t('nav.admin.languages') }, keywords: [...SETUP, 'language', 'languages', 'spanish', 'translation', 'translate', 'locale'], admin: true },
  { path: '/admin/translations', get label() { return t('nav.admin.translations') }, keywords: [...SETUP, 'translations', 'words', 'wording', 'localize', 'localisation'], admin: true },
  { path: '/admin/email', get label() { return t('nav.admin.email') }, keywords: [...SETUP, 'mail', 'smtp', 'outbox', 'gmail', 'office 365'], admin: true },
  { path: '/admin/tokens', get label() { return t('nav.admin.tokens') }, get keywords() { return [...SETUP, 'tokens', t('destinations.apiKeys'), 'integrations'] }, admin: true },
  { path: '/admin/forms', get label() { return t('nav.admin.forms') }, get keywords() { return [...SETUP, t('destinations.publicForms'), 'surveys', t('destinations.signUp')] }, admin: true },
  { path: '/admin/forms/new', get label() { return t('common.newForm') }, get keywords() { return [t('destinations.createForm'), t('destinations.addForm'), t('destinations.newSurvey')] }, admin: true, action: true },
  { path: '/admin/computer', get label() { return t('nav.admin.computer') }, keywords: [...SETUP, 'backup', 'restore', 'key', 'update', 'version'], admin: true, desktop: true },
  { path: '/admin/support', get label() { return t('nav.admin.support') }, keywords: [...SETUP, 'help', 'version', 'environment', 'system', 'troubleshooting', 'bug', 'diagnostics'], admin: true },
  { path: '/admin/import', get label() { return t('nav.admin.import') }, keywords: [...SETUP, 'csv', 'upload', 'bulk', 'spreadsheet'], admin: true },
  { path: '/admin/plugins', get label() { return t('nav.group.plugins') }, keywords: [...SETUP, 'extensions', 'apps', 'install'], admin: true },
  { path: '/admin/recycle-bin', get label() { return t('nav.admin.recycleBin') }, keywords: [...SETUP, 'trash', 'deleted', 'restore', 'undelete', 'bin'], admin: true },
  { path: '/admin/audit', get label() { return t('nav.admin.audit') }, get keywords() { return [...SETUP, 'audit', 'log', 'activity', 'security', t('destinations.signIns')] }, admin: true },
]

/** Everything the person may jump to, apart from the actions for the page
 *  they are on. */
export function destinations(inputs: Inputs): Destination[] {
  const { adminTypes, navigation } = inputs
  const holds = (...types: AdminType[]) => holdsAny(adminTypes, types)
  const out: Destination[] = []
  for (const page of PAGES) {
    if (page.admin && !opensSetup(adminTypes, page.path)) continue
    if (page.desktop && !inputs.desktop) continue
    out.push({
      key: `page:${page.path}`, label: page.label, to: page.path, keywords: page.keywords,
      tag: page.action ? 'New' : page.admin ? 'Setup' : 'Page', action: page.action,
    })
  }

  const objects = readable(inputs)
  for (const o of objects) {
    out.push({ key: `object:${o.apiName}`, label: o.labelPlural, to: `/o/${o.apiName}`, tag: 'Object', keywords: [o.label, o.apiName] })
    if (o.permission.create) {
      out.push({
        key: `new:${o.apiName}`, label: t('common.newOf', { label: o.label }), to: `/o/${o.apiName}/new`, tag: 'New', action: true,
        keywords: [t('destinations.create', { label: o.label }), t('destinations.add', { label: o.label })],
      })
    }
    if (holds('data')) out.push(...objectSetup(o))
  }

  for (const s of inputs.screens) {
    out.push({
      key: `plugin:${s.plugin}/${s.screen}`, label: s.title, detail: s.pluginName,
      to: `/p/${s.plugin}/${s.screen}`, tag: 'Plugin',
    })
  }
  if (!navigation) return out

  const plural = new Map(inputs.objects.map((o) => [o.apiName, o.labelPlural]))
  const label = new Map(inputs.objects.map((o) => [o.apiName, o.label]))
  for (const v of navigation.views) {
    out.push({
      key: `view:${v.id}`, label: v.name, detail: plural.get(v.objectApiName ?? ''), to: `/views/${v.id}`,
      tag: 'View', keywords: ['report'],
    })
  }
  for (const d of navigation.dashboards) {
    out.push({ key: `dashboard:${d.id}`, label: d.name, to: `/dashboards/${d.id}`, tag: 'Dashboard' })
  }
  for (const h of navigation.help) {
    out.push({ key: `help:${h.id}`, label: h.name, to: `/help/${h.id}`, tag: 'Help', keywords: ['help', t('destinations.howTo')] })
  }
  // Forms are those whose entries the person may see.
  const withEntries = navigation.forms.filter((f) => !f.noEntries)
  if (withEntries.length) {
    out.push({ key: 'page:/entries', label: t('nav.page.entries'), to: '/entries', tag: 'Page', keywords: ['submissions', 'responses', 'forms'] })
  }
  for (const f of withEntries) {
    out.push({ key: `form-entries:${f.id}`, label: t('common.entriesOf', { name: f.name }), to: `/entries/${f.id}`, tag: 'Form', keywords: ['submissions', 'responses'] })
  }
  // The rest are Setup's. The server sends each only to who may open it.
  for (const f of navigation.forms) {
    if (!holds('forms')) break
    out.push({ key: `form:${f.id}`, label: f.name, to: `/admin/forms/${f.id}`, tag: 'Form', keywords: ['form'] })
  }
  for (const p of navigation.homePages ?? []) {
    out.push({ key: `home-page:${p.id}`, label: p.name, to: `/admin/home-pages/${p.id}`, tag: 'Home page', keywords: [t('destinations.homePage2')] })
  }
  for (const s of navigation.sidebars ?? []) {
    out.push({ key: `sidebar:${s.id}`, label: s.name, to: `/admin/sidebars/${s.id}`, tag: 'Sidebar', keywords: ['sidebar', 'menu'] })
  }
  for (const u of navigation.users) {
    out.push({ key: `user:${u.id}`, label: u.name, detail: u.detail, to: `/admin/users#user-${u.id}`, tag: 'User', keywords: [u.detail ?? ''] })
  }
  for (const p of navigation.profiles) {
    out.push({ key: `profile:${p.id}`, label: p.name, to: `/admin/profiles?profile=${encodeURIComponent(p.id)}`, tag: 'Profile', keywords: ['profile', 'permissions'] })
  }
  for (const g of navigation.groups ?? []) {
    out.push({ key: `group:${g.id}`, label: g.name, to: `/admin/groups?group=${encodeURIComponent(g.id)}`, tag: 'Group', keywords: ['group', 'team'] })
  }
  for (const f of navigation.fields) {
    const object = label.get(f.objectApiName ?? '') ?? f.objectApiName ?? ''
    out.push({
      key: `field:${f.objectApiName}.${f.id}`, label: `${object} › ${f.name}`,
      to: `/admin/objects/${f.objectApiName}?field=${encodeURIComponent(f.id)}`, tag: 'Field',
      keywords: [f.name, f.id, t('destinations.field2', { name: f.name })],
    })
  }
  return out
}

function readable(inputs: Inputs): ObjectInfo[] {
  return inputs.objects.filter((o) => inputs.isAdmin || o.permission.read)
}

function objectSetup(o: ObjectInfo): Destination[] {
  const base = `/admin/objects/${o.apiName}`
  const words = [...SETUP, t('destinations.objectManager2'), o.labelPlural, o.apiName]
  return [
    { key: `setup:${o.apiName}`, label: t('destinations.fields', { label: o.label }), to: base, tag: 'Setup', keywords: [...words, t('destinations.object2', { label: o.label }), t('destinations.setup2', { labelPlural: o.labelPlural })] },
    { key: `setup-layout:${o.apiName}`, label: t('common.pageLayout', { label: o.label }), to: `${base}/layout`, tag: 'Setup', keywords: [...words, t('destinations.layout', { label: o.label })] },
    { key: `setup-rules:${o.apiName}`, label: t('destinations.validationRules', { label: o.label }), to: `${base}#validation-rules`, tag: 'Setup', keywords: [...words, t('destinations.rules', { label: o.label })] },
    { key: `setup-new-field:${o.apiName}`, label: t('destinations.addFieldTo', { labelPlural: o.labelPlural }), to: `${base}?new=field`, tag: 'Setup', action: true, keywords: [t('destinations.newField', { label: o.label }), t('destinations.createField', { label: o.label })] },
  ]
}

/** Actions for the page the person is on, shown first when the box is
 *  empty and ranked higher when they match. */
export function contextActions(inputs: Inputs): Destination[] {
  const here = inputs.here
  if (!here) return []
  const object = inputs.objects.find((o) => o.apiName === here.params.object)
  const out: Destination[] = []
  const act = (key: string, label: string, to: string, keywords: string[] = []) =>
    out.push({ key: `here:${key}`, label, to, tag: 'Action', action: true, keywords })
  const setup = (o: ObjectInfo) => {
    if (!inputs.adminTypes.includes('data')) return
    act('object-manager', t('destinations.openInObjectManager', { labelPlural: o.labelPlural }), `/admin/objects/${o.apiName}`, ['setup', 'fields', t('destinations.objectManager2')])
    act('layout', t('destinations.editPageLayout', { label: o.label }), `/admin/objects/${o.apiName}/layout`, ['layout', 'setup'])
  }
  const id = here.params.id

  switch (here.name) {
    case 'record-detail':
      if (!object) break
      if (inputs.isAdmin || object.permission.edit) act('edit', t('destinations.editThisRecord'), `/o/${object.apiName}/${id}/edit`, ['change', 'update'])
      act('history', t('destinations.viewHistory'), `/o/${object.apiName}/${id}#history`, ['changes', 'audit', t('destinations.whoChanged')])
      if (inputs.isAdmin || object.permission.create) act('new', t('common.newOf', { label: object.label }), `/o/${object.apiName}/new`, ['create', 'add'])
      setup(object)
      break
    case 'record-edit':
      if (object) act('back', t('destinations.backToThisRecord'), `/o/${object.apiName}/${id}`, ['cancel', 'view'])
      break
    case 'object-list':
      if (!object) break
      if (inputs.isAdmin || object.permission.create) act('new', t('common.newOf', { label: object.label }), `/o/${object.apiName}/new`, ['create', 'add'])
      setup(object)
      break
    case 'admin-object':
      if (!object) break
      act('add-field', t('destinations.addFieldTo', { labelPlural: object.labelPlural }), `/admin/objects/${object.apiName}?new=field`, [t('destinations.newField2'), t('destinations.createField2')])
      act('rules', t('destinations.goToValidationRules'), `/admin/objects/${object.apiName}#validation-rules`, ['rules'])
      act('layout', t('destinations.editPageLayout', { label: object.label }), `/admin/objects/${object.apiName}/layout`, ['layout'])
      act('list', t('destinations.goToList', { labelPlural: object.labelPlural }), `/o/${object.apiName}`, ['records', 'list'])
      break
    case 'admin-layout':
      if (object) act('object', t('destinations.backToInObject', { labelPlural: object.labelPlural }), `/admin/objects/${object.apiName}`, ['fields', 'setup'])
      break
    case 'view-run':
      if (inputs.navigation?.views.find((v) => v.id === id)?.canEdit) act('edit', t('destinations.editThisView'), `/views/${id}/edit`, ['change', 'columns', 'filters'])
      break
    case 'dashboard':
      if (inputs.navigation?.dashboards.find((d) => d.id === id)?.canEdit) act('edit', t('destinations.editThisDashboard'), `/dashboards/${id}/edit`, ['change', 'tiles'])
      break
    case 'admin-form':
      if (!inputs.navigation?.forms.find((f) => f.id === id)?.noEntries) act('entries', t('destinations.seeThisFormsEntries'), `/entries/${id}`, ['submissions', 'responses'])
      break
    case 'form-entries':
      if (inputs.navigation?.forms.find((f) => f.id === id)?.canEdit) act('edit', t('destinations.editThisForm'), `/admin/forms/${id}`, ['change', 'questions'])
      break
  }
  return out
}

export interface Ranked { destination: Destination; score: number }

/** The best matches for what was typed, best first. A leading ">" lists
 *  only actions. Actions for the current page get a small lift, as do
 *  things the person opens often. */
export function rank(
  query: string,
  inputs: Inputs,
  boost: (key: string) => number = () => 0,
  limit = 8,
): Ranked[] {
  const actionsOnly = query.trimStart().startsWith('>')
  const typed = actionsOnly ? query.trimStart().slice(1) : query
  const here = contextActions(inputs)
  let all = [...here, ...destinations(inputs)]
  if (actionsOnly) all = all.filter((d) => d.action)
  // A page action and a plain link can lead to the same place ("Go to
  // People list" and People); only the better match of the two is shown.
  const best = new Map<string, Ranked>()
  for (const d of all) {
    // With nothing typed after ">", list the actions in order.
    const s = actionsOnly && !typed.trim() ? 1 : score(typed, d.label, d.keywords, d.detail)
    if (s <= 0) continue
    // Actions for this page get a fixed lift; they change with the page, so
    // they are not remembered. An exact name always comes first.
    const lift = d.key.startsWith('here:') ? 10 : boost(d.key)
    const candidate = { destination: d, score: s + lift + (s >= 100 ? 50 : 0) }
    const held = best.get(d.to)
    if (!held || candidate.score > held.score) best.set(d.to, candidate)
  }
  const ranked = [...best.values()]
  ranked.sort((a, b) => b.score - a.score || a.destination.label.length - b.destination.label.length)
  return ranked.slice(0, actionsOnly ? Math.max(limit, 20) : limit)
}
