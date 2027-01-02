import { t } from './i18n.ts'
// Admin permission types: the parts of Setup a profile can open. The server
// decides; this says the same thing to the menu, the search box and the
// pages, so nobody is shown a door that is locked.

export type AdminType =
  | 'profiles' | 'plugins' | 'users' | 'data' | 'email' | 'forms' | 'operations' | 'look' | 'oversight'

const RISKS = { 'Full admin': 'adminTypes.riskFull', High: 'adminTypes.riskHigh', Medium: 'adminTypes.riskMedium', Low: 'adminTypes.riskLow' }
export const riskLabel = (risk: keyof typeof RISKS) => t(RISKS[risk])

export interface AdminTypeInfo {
  id: AdminType
  label: string
  risk: 'Full admin' | 'High' | 'Medium' | 'Low'
  lets: string
}

/** Every type, highest risk first, as the server orders them. */
export const ADMIN_TYPES: AdminTypeInfo[] = [
  { id: 'profiles', get label() { return t('nav.admin.profiles') }, risk: 'Full admin', get lets() { return t('adminTypes.createAndEditProfiles') } },
  { id: 'plugins', get label() { return t('adminTypes.pluginsAndPayments') }, risk: 'Full admin', get lets() { return t('adminTypes.installPluginsTurnThem') } },
  { id: 'users', get label() { return t('adminTypes.usersAndAccess') }, risk: 'High', get lets() { return t('adminTypes.addPeopleResetPasswords') } },
  { id: 'data', get label() { return t('adminTypes.dataModel') }, risk: 'High', get lets() { return t('adminTypes.changeObjectsFieldsPage') } },
  { id: 'email', get label() { return t('nav.admin.email') }, risk: 'High', get lets() { return t('adminTypes.setUpTheAccounts') } },
  { id: 'forms', get label() { return t('nav.admin.forms') }, risk: 'Medium', get lets() { return t('adminTypes.buildFormsTheirPayments') } },
  { id: 'operations', get label() { return t('adminTypes.operations') }, risk: 'Medium', get lets() { return t('adminTypes.lookAfterScheduledJobs') } },
  { id: 'look', get label() { return t('adminTypes.lookAndNavigation') }, risk: 'Low', get lets() { return t('adminTypes.arrangeHomePagesAnd') } },
  { id: 'oversight', get label() { return t('adminTypes.oversight') }, risk: 'Low', get lets() { return t('adminTypes.readTheAuditLog') } },
]

export interface SetupPage { path: string; label: string; key: string; types: AdminType[]; desktop?: boolean }

/** Setup's pages in menu order, and the types that open each. */
export const SETUP_PAGES: SetupPage[] = [
  // Where Setup starts, so every type opens it.
  { path: '/admin', get label() { return t('nav.admin.overview') }, key: 'nav.admin.overview', get types() { return ADMIN_TYPES.map((a) => a.id) } },
  { path: '/admin/objects', get label() { return t('nav.admin.objects') }, key: 'nav.admin.objects', types: ['data'] },
  { path: '/admin/users', get label() { return t('nav.admin.users') }, key: 'nav.admin.users', types: ['users', 'profiles'] },
  { path: '/admin/profiles', get label() { return t('nav.admin.profiles') }, key: 'nav.admin.profiles', types: ['profiles'] },
  { path: '/admin/groups', get label() { return t('nav.admin.groups') }, key: 'nav.admin.groups', types: ['users'] },
  { path: '/admin/single-sign-on', get label() { return t('nav.admin.singleSignOn') }, key: 'nav.admin.singleSignOn', types: ['users', 'oversight'] },
  { path: '/admin/home-pages', get label() { return t('nav.admin.homePages') }, key: 'nav.admin.homePages', types: ['look'] },
  { path: '/admin/sidebars', get label() { return t('nav.admin.sidebars') }, key: 'nav.admin.sidebars', types: ['look'] },
  { path: '/admin/branding', get label() { return t('nav.admin.branding') }, key: 'nav.admin.branding', types: ['look'] },
  { path: '/admin/languages', get label() { return t('nav.admin.languages') }, key: 'nav.admin.languages', types: ['look'] },
  { path: '/admin/translations', get label() { return t('nav.admin.translations') }, key: 'nav.admin.translations', types: ['look'] },
  { path: '/admin/email', get label() { return t('nav.admin.email') }, key: 'nav.admin.email', types: ['email', 'oversight'] },
  { path: '/admin/tokens', get label() { return t('nav.admin.tokens') }, key: 'nav.admin.tokens', types: ['users'] },
  { path: '/admin/forms', get label() { return t('nav.admin.forms') }, key: 'nav.admin.forms', types: ['forms'] },
  { path: '/admin/import', get label() { return t('nav.admin.import') }, key: 'nav.admin.import', types: ['data'] },
  { path: '/admin/plugins', get label() { return t('nav.group.plugins') }, key: 'nav.group.plugins', types: ['plugins', 'oversight'] },
  { path: '/admin/jobs', get label() { return t('nav.admin.jobs') }, key: 'nav.admin.jobs', types: ['operations'] },
  { path: '/admin/recycle-bin', get label() { return t('nav.admin.recycleBin') }, key: 'nav.admin.recycleBin', types: ['data'] },
  { path: '/admin/audit', get label() { return t('nav.admin.audit') }, key: 'nav.admin.audit', types: ['oversight'] },
  { path: '/admin/computer', get label() { return t('nav.admin.computer') }, key: 'nav.admin.computer', types: ['operations'], desktop: true },
  { path: '/admin/support', get label() { return t('nav.admin.support') }, key: 'nav.admin.support', types: ['operations'] },
]

/** The Setup page an address belongs to: /admin/forms/new is Forms'. */
export function setupPage(path: string): SetupPage | undefined {
  const clean = path.split(/[?#]/)[0].replace(/\/+$/, '').toLowerCase()
  return SETUP_PAGES.find((p) => clean === p.path || (p.path !== '/admin' && clean.startsWith(`${p.path}/`)))
}

export const holdsAny = (held: AdminType[], types: AdminType[]) => types.some((t) => held.includes(t))

/** Whether someone holding these types may open a Setup address. One that
 *  belongs to no page is refused. */
export function opensSetup(held: AdminType[], path: string): boolean {
  const page = setupPage(path)
  return !!page && holdsAny(held, page.types)
}

/** The Setup pages someone holding these types sees in the menu. */
export const setupPagesFor = (held: AdminType[], desktop = false) =>
  SETUP_PAGES.filter((p) => (!p.desktop || desktop) && holdsAny(held, p.types))
