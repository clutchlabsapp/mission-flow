import type { RouteLocationNormalizedLoaded } from 'vue-router'
import { words } from './i18n.ts'
import { t } from './i18n.ts'

/** What a sidebar link opens. */
export type NavItemType = 'page' | 'object' | 'view' | 'dashboard' | 'form' | 'screen' | 'help' | 'link' | 'record'

/** A sidebar link as it is saved. */
export interface NavItem {
  type: NavItemType
  ref: string
  title?: string
}

/** A sidebar link as the server resolved it for the person looking: `to` is
 *  a path in the app, `href` an address opened in a new tab. `titleKey` says
 *  the app wrote the title, so it can be read in another language. */
export interface NavLink {
  type: NavItemType
  ref: string
  title: string
  titleKey?: string
  to?: string
  href?: string
}

export interface NavGroup {
  title: string
  items: NavItem[]
}

export interface NavGroupOut {
  title: string
  titleKey?: string
  items: NavLink[]
}

/** The words a link or a heading shows. A key means the app wrote the title,
 *  so it is read in the language the person chose; without one the title is
 *  a name someone gave a thing, and is shown exactly as they typed it. The
 *  server sends the English it wrote beside the key, so a key the catalogs
 *  have not reached yet still shows real words. */
export function navLabel(link: { title: string; titleKey?: string }): string {
  return link.titleKey ? words(link.titleKey) ?? link.title : link.title
}

export const navTypeLabels: Record<NavItemType, string> = {
  get page() { return t('navPage.appPage') },
  get object() { return t('navPage.object') },
  get view() { return t('navPage.view') },
  get dashboard() { return t('navPage.dashboard') },
  get form() { return t('navPage.form') },
  get screen() { return t('navPage.pluginScreen') },
  get help() { return t('navPage.helpPage') },
  get link() { return t('navPage.webLink') },
  get record() { return t('navPage.record') },
}

/** The pin for the page a route shows, or null for a page that can't be
 *  pinned (editors and setup screens). A help page is pinned by its id,
 *  which the route doesn't hold; `helpSlug` says which page to look up. */
export function pinFor(route: RouteLocationNormalizedLoaded): { item?: NavItem; helpSlug?: string } | null {
  const p = route.params as Record<string, string | string[] | undefined>
  const one = (key: string) => (Array.isArray(p[key]) ? (p[key] as string[]).join('/') : (p[key] as string | undefined)) ?? ''
  switch (route.name) {
    case 'home': return { item: { type: 'page', ref: 'home' } }
    case 'views': return { item: { type: 'page', ref: 'views' } }
    case 'dashboards': return { item: { type: 'page', ref: 'dashboards' } }
    case 'entries': return { item: { type: 'page', ref: 'entries' } }
    case 'help': return one('slug') ? { helpSlug: one('slug') } : { item: { type: 'page', ref: 'help' } }
    case 'object-list': return { item: { type: 'object', ref: one('object') } }
    case 'record-detail': return { item: { type: 'record', ref: `${one('object')}/${one('id')}` } }
    case 'view-run': return { item: { type: 'view', ref: one('id') } }
    case 'dashboard': return { item: { type: 'dashboard', ref: one('id') } }
    case 'plugin-screen': return { item: { type: 'screen', ref: `${one('plugin')}/${one('screen')}` } }
    default: return null
  }
}

/** Whether two links name the same thing. Ids are compared without case,
 *  since the server writes them in capitals. */
export function sameItem(a: { type: string; ref: string }, b: { type: string; ref: string }): boolean {
  return a.type === b.type && a.ref.toLowerCase() === b.ref.toLowerCase()
}

/** Moves an entry of a list from one place to another, returning a new list. */
export function moved<T>(list: T[], from: number, to: number): T[] {
  const out = list.slice()
  if (from < 0 || from >= out.length || to < 0 || to >= out.length) return out
  const [item] = out.splice(from, 1)
  out.splice(to, 0, item)
  return out
}

/** A saved sidebar, shared by the profiles it lists. */
export interface SidebarDef {
  id: string
  name: string
  description?: string
  groups: NavGroup[]
  isDefault: boolean
  profiles: string[]
  updatedAt?: string
}

/** Something a sidebar can link to, with the profiles that can open it. */
export interface SidebarOption extends NavLink {
  profiles: string[]
}
