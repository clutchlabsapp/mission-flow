import { createRouter, createWebHistory } from 'vue-router'
import type { RouteLocationGeneric, RouteRecordRaw } from 'vue-router'
import { base } from './base.ts'
import { opensSetup, setupPagesFor } from './adminTypes'
import { loadSession, session } from './session'
import { desktop } from './desktop'
import { scrollFor, whenReachable } from './scrollTarget'

const routes: RouteRecordRaw[] = [
  { path: '/welcome', name: 'welcome', component: () => import('./views/WelcomeView.vue'), meta: { public: true } },
  { path: '/login', name: 'login', component: () => import('./views/LoginView.vue'), meta: { public: true } },
  // Links in emails open this, with a secret after the #.
  { path: '/reset-password', name: 'reset-password', component: () => import('./views/ResetPasswordView.vue'), meta: { public: true } },
  // A form anyone with the link can fill in, shown without the app around it.
  { path: '/f/:slug', name: 'public-form', component: () => import('./views/PublicFormView.vue'), meta: { public: true, bare: true } },
  { path: '/', name: 'home', component: () => import('./views/HomeView.vue') },
  { path: '/o/:object', name: 'object-list', component: () => import('./views/RecordListView.vue') },
  { path: '/o/:object/new', name: 'record-new', component: () => import('./views/RecordEditView.vue') },
  { path: '/o/:object/:id', name: 'record-detail', component: () => import('./views/RecordDetailView.vue') },
  { path: '/o/:object/:id/edit', name: 'record-edit', component: () => import('./views/RecordEditView.vue') },
  { path: '/entries', name: 'entries', component: () => import('./views/EntryFormsView.vue') },
  { path: '/entries/:id', name: 'form-entries', component: () => import('./views/FormEntriesView.vue') },
  { path: '/views', name: 'views', component: () => import('./views/ViewListView.vue') },
  { path: '/views/new', name: 'view-new', component: () => import('./views/ViewBuilderView.vue') },
  { path: '/views/:id', name: 'view-run', component: () => import('./views/ViewRunView.vue') },
  { path: '/views/:id/edit', name: 'view-edit', component: () => import('./views/ViewBuilderView.vue') },
  { path: '/dashboards', name: 'dashboards', component: () => import('./views/DashboardListView.vue') },
  { path: '/dashboards/new', name: 'dashboard-new', component: () => import('./views/DashboardBuilderView.vue') },
  { path: '/dashboards/:id', name: 'dashboard', component: () => import('./views/DashboardView.vue') },
  { path: '/dashboards/:id/edit', name: 'dashboard-edit', component: () => import('./views/DashboardBuilderView.vue') },
  // Help pages; /help alone is the front page.
  { path: '/p/:plugin/:screen', name: 'plugin-screen', component: () => import('./views/PluginScreenView.vue') },
  { path: '/account', name: 'account', component: () => import('./views/AccountView.vue') },
  { path: '/help/:slug(.*)?', name: 'help', component: () => import('./views/HelpView.vue') },
  // Saved reports were the same thing under another name.
  { path: '/reports', redirect: '/views' },
  { path: '/reports/:id', redirect: (to: RouteLocationGeneric) => `/views/${to.params.id}` },
  { path: '/admin', name: 'admin', component: () => import('./views/admin/AdminOverviewView.vue') },
  { path: '/admin/objects', name: 'admin-objects', component: () => import('./views/admin/AdminHomeView.vue') },
  { path: '/admin/objects/:object', name: 'admin-object', component: () => import('./views/admin/ObjectBuilderView.vue') },
  { path: '/admin/objects/:object/layout', name: 'admin-layout', component: () => import('./views/admin/LayoutBuilderView.vue') },
  { path: '/admin/users', name: 'admin-users', component: () => import('./views/admin/UsersView.vue') },
  { path: '/admin/groups', name: 'admin-groups', component: () => import('./views/admin/GroupsView.vue') },
  { path: '/admin/single-sign-on', name: 'admin-single-sign-on', component: () => import('./views/admin/SingleSignOnView.vue') },
  { path: '/admin/jobs', name: 'admin-jobs', component: () => import('./views/admin/JobsView.vue') },
  { path: '/admin/profiles', name: 'admin-profiles', component: () => import('./views/admin/ProfilesView.vue') },
  { path: '/admin/sidebars', name: 'admin-sidebars', component: () => import('./views/admin/SidebarsView.vue') },
  { path: '/admin/sidebars/new', name: 'admin-sidebar-new', component: () => import('./views/admin/SidebarBuilderView.vue') },
  { path: '/admin/sidebars/:id', name: 'admin-sidebar', component: () => import('./views/admin/SidebarBuilderView.vue') },
  { path: '/admin/home-pages', name: 'admin-home-pages', component: () => import('./views/admin/HomePagesView.vue') },
  { path: '/admin/home-pages/new', name: 'admin-home-page-new', component: () => import('./views/admin/HomePageBuilderView.vue') },
  { path: '/admin/home-pages/:id', name: 'admin-home-page', component: () => import('./views/admin/HomePageBuilderView.vue') },
  { path: '/admin/branding', name: 'admin-branding', component: () => import('./views/admin/BrandingView.vue') },
  { path: '/admin/languages', name: 'admin-languages', component: () => import('./views/admin/LanguagesView.vue') },
  { path: '/admin/translations', name: 'admin-translations', component: () => import('./views/admin/TranslationsView.vue') },
  { path: '/admin/translations/:code', name: 'admin-translations-language', component: () => import('./views/admin/TranslationsView.vue') },
  { path: '/admin/plugins', name: 'admin-plugins', component: () => import('./views/admin/PluginsView.vue') },
  { path: '/admin/email', name: 'admin-email', component: () => import('./views/admin/EmailView.vue') },
  { path: '/admin/tokens', name: 'admin-tokens', component: () => import('./views/admin/ApiTokensView.vue') },
  { path: '/admin/forms', name: 'admin-forms', component: () => import('./views/admin/FormListView.vue') },
  { path: '/admin/forms/new', name: 'admin-form-new', component: () => import('./views/admin/FormBuilderView.vue') },
  { path: '/admin/forms/:id/entries', redirect: (to: RouteLocationGeneric) => `/entries/${to.params.id}` },
  { path: '/admin/forms/:id', name: 'admin-form', component: () => import('./views/admin/FormBuilderView.vue') },
  { path: '/admin/import', name: 'admin-import', component: () => import('./views/admin/ImportView.vue') },
  { path: '/admin/recycle-bin', name: 'admin-recycle-bin', component: () => import('./views/admin/RecycleBinView.vue') },
  { path: '/admin/support', name: 'admin-support', component: () => import('./views/admin/SupportView.vue') },
  { path: '/admin/computer', name: 'admin-computer', component: () => import('./views/admin/ComputerView.vue') },
  { path: '/admin/audit', name: 'admin-audit', component: () => import('./views/admin/AuditLogView.vue') },
]

export const router = createRouter({
  history: createWebHistory(base),
  routes,
  // A link to a part of a page (#history, #validation-rules) scrolls to it.
  // Pages draw after their data arrives, so wait up to a few seconds for it.
  scrollBehavior(to, from, saved) {
    if (!to.hash || to.name === 'reset-password') {
      const where = scrollFor(to, from, saved)
      if (!where || !where.top) return where
      const room = () => document.documentElement.scrollHeight - window.innerHeight
      return whenReachable(where.top, room).then(() => where)
    }
    return new Promise((resolve) => {
      const started = Date.now()
      // By id rather than as a CSS selector: help headings such as
      // "2-step sign-in" or "Café" make ids a selector cannot name.
      let id = to.hash.slice(1)
      try {
        id = decodeURIComponent(id)
      } catch {
        // A stray % stays as typed.
      }
      const look = () => {
        const el = document.getElementById(id)
        if (el) resolve({ el, behavior: 'smooth', top: 12 })
        else if (Date.now() - started > 3000) resolve(false)
        else window.setTimeout(look, 100)
      }
      look()
    })
  },
})

const setupPath = /^\/admin(\/|$)/i

router.beforeEach(async (to) => {
  // A public form is for strangers: nobody's session is looked up.
  // In the desktop app forms are for people signed in.
  if (to.meta.bare && !desktop.on) return true
  // The desktop app, before anyone has an account: they make the first.
  if (desktop.firstRun) return to.name === 'welcome' ? true : { name: 'welcome' }
  if (!session.loaded) await loadSession()
  if (to.name === 'welcome' && !desktop.on) return { name: 'login' }
  if (to.meta.public && !(desktop.on && to.meta.bare)) return true
  if (!session.user) return { name: 'login', query: { redirect: to.fullPath } }
  if (setupPath.test(to.path)) {
    const held = session.permissions?.adminTypes ?? []
    if (opensSetup(held, to.path)) return true
    // Setup itself opens on the first page the person has.
    const first = to.name === 'admin' ? setupPagesFor(held, desktop.on)[0] : undefined
    return first ? { path: first.path } : { name: 'home' }
  }
  return true
})
