import { createRouter, createWebHistory } from 'vue-router'
import { loadSession, session } from './session'

const routes = [
  { path: '/login', name: 'login', component: () => import('./views/LoginView.vue'), meta: { public: true } },
  { path: '/', name: 'home', component: () => import('./views/HomeView.vue') },
  { path: '/o/:object', name: 'object-list', component: () => import('./views/RecordListView.vue') },
  { path: '/o/:object/new', name: 'record-new', component: () => import('./views/RecordEditView.vue') },
  { path: '/o/:object/:id', name: 'record-detail', component: () => import('./views/RecordDetailView.vue') },
  { path: '/o/:object/:id/edit', name: 'record-edit', component: () => import('./views/RecordEditView.vue') },
  { path: '/reports', name: 'reports', component: () => import('./views/ReportListView.vue') },
  { path: '/reports/new', name: 'report-new', component: () => import('./views/ReportBuilderView.vue') },
  { path: '/reports/:id', name: 'report-run', component: () => import('./views/ReportRunView.vue') },
  { path: '/reports/:id/edit', name: 'report-edit', component: () => import('./views/ReportBuilderView.vue') },
  { path: '/admin', name: 'admin', component: () => import('./views/admin/AdminHomeView.vue'), meta: { admin: true } },
  { path: '/admin/objects/:object', name: 'admin-object', component: () => import('./views/admin/ObjectBuilderView.vue'), meta: { admin: true } },
  { path: '/admin/objects/:object/layout', name: 'admin-layout', component: () => import('./views/admin/LayoutBuilderView.vue'), meta: { admin: true } },
  { path: '/admin/users', name: 'admin-users', component: () => import('./views/admin/UsersView.vue'), meta: { admin: true } },
  { path: '/admin/profiles', name: 'admin-profiles', component: () => import('./views/admin/ProfilesView.vue'), meta: { admin: true } },
  { path: '/admin/tokens', name: 'admin-tokens', component: () => import('./views/admin/ApiTokensView.vue'), meta: { admin: true } },
  { path: '/admin/audit', name: 'admin-audit', component: () => import('./views/admin/AuditLogView.vue'), meta: { admin: true } },
]

export const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  if (!session.loaded) await loadSession()
  if (to.meta.public) return true
  if (!session.user) return { name: 'login', query: { redirect: to.fullPath } }
  if (to.meta.admin && !session.user.isAdmin) return { name: 'home' }
  return true
})
