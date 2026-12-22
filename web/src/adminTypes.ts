// Admin permission types: the parts of Setup a profile can open. The server
// decides; this says the same thing to the menu, the search box and the
// pages, so nobody is shown a door that is locked.

export type AdminType =
  | 'profiles' | 'plugins' | 'users' | 'data' | 'email' | 'forms' | 'operations' | 'look' | 'oversight'

export interface AdminTypeInfo {
  id: AdminType
  label: string
  risk: 'Full admin' | 'High' | 'Medium' | 'Low'
  lets: string
}

/** Every type, highest risk first, as the server orders them. */
export const ADMIN_TYPES: AdminTypeInfo[] = [
  { id: 'profiles', label: 'Profiles', risk: 'Full admin', lets: 'Create and edit profiles, these types included, and give people any profile. They can give themselves every other type.' },
  { id: 'plugins', label: 'Plugins and payments', risk: 'Full admin', lets: 'Install plugins, turn them on and off, and save payment and other connection keys.' },
  { id: 'users', label: 'Users and access', risk: 'High', lets: 'Add people, reset passwords and two-step sign-in, and manage user groups and API tokens. Not for anyone who holds an admin permission type.' },
  { id: 'data', label: 'Data model', risk: 'High', lets: 'Change objects, fields, page layouts and access rules, import records, and restore or empty the recycle bin.' },
  { id: 'email', label: 'Email', risk: 'High', lets: 'Set up the accounts email is sent from, and read the send log.' },
  { id: 'forms', label: 'Forms', risk: 'Medium', lets: 'Build forms, their payments and who sees their entries. Seeing entries still takes an access rule.' },
  { id: 'operations', label: 'Operations', risk: 'Medium', lets: 'Look after scheduled jobs, the time zone, backups and the Setup overview.' },
  { id: 'look', label: 'Look and navigation', risk: 'Low', lets: 'Arrange home pages and sidebars, and set the name, colors and logo.' },
  { id: 'oversight', label: 'Oversight', risk: 'Low', lets: 'Read the audit log, the email send log, and plugins’ logs, code and connection status. It changes nothing.' },
]

export interface SetupPage { path: string; label: string; key: string; types: AdminType[]; desktop?: boolean }

/** Setup's pages in menu order, and the types that open each. */
export const SETUP_PAGES: SetupPage[] = [
  { path: '/admin', label: 'Overview', key: 'nav.admin.overview', types: ['operations'] },
  { path: '/admin/objects', label: 'Object Manager', key: 'nav.admin.objects', types: ['data'] },
  { path: '/admin/users', label: 'Users', key: 'nav.admin.users', types: ['users', 'profiles'] },
  { path: '/admin/profiles', label: 'Profiles', key: 'nav.admin.profiles', types: ['profiles'] },
  { path: '/admin/groups', label: 'User groups', key: 'nav.admin.groups', types: ['users'] },
  { path: '/admin/home-pages', label: 'Home pages', key: 'nav.admin.homePages', types: ['look'] },
  { path: '/admin/sidebars', label: 'Sidebars', key: 'nav.admin.sidebars', types: ['look'] },
  { path: '/admin/branding', label: 'Branding', key: 'nav.admin.branding', types: ['look'] },
  { path: '/admin/languages', label: 'Languages', key: 'nav.admin.languages', types: ['look'] },
  { path: '/admin/translations', label: 'Translations', key: 'nav.admin.translations', types: ['look'] },
  { path: '/admin/email', label: 'Email', key: 'nav.admin.email', types: ['email', 'oversight'] },
  { path: '/admin/tokens', label: 'API Tokens', key: 'nav.admin.tokens', types: ['users'] },
  { path: '/admin/forms', label: 'Forms', key: 'nav.admin.forms', types: ['forms'] },
  { path: '/admin/import', label: 'Import', key: 'nav.admin.import', types: ['data'] },
  { path: '/admin/plugins', label: 'Plugins', key: 'nav.admin.plugins', types: ['plugins', 'oversight'] },
  { path: '/admin/jobs', label: 'Scheduled jobs', key: 'nav.admin.jobs', types: ['operations'] },
  { path: '/admin/recycle-bin', label: 'Recycle Bin', key: 'nav.admin.recycleBin', types: ['data'] },
  { path: '/admin/audit', label: 'Audit Log', key: 'nav.admin.audit', types: ['oversight'] },
  { path: '/admin/computer', label: 'This computer', key: 'nav.admin.computer', types: ['operations'], desktop: true },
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
