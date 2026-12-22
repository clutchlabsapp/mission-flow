<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from './api'
import { checkForUpdate, desktop } from './desktop'
import { moved, navLabel, pinFor, type NavItem, type NavLink } from './nav'
import { t } from './i18n.ts'
import { logout, savePins, session } from './session'
import GlobalSearch from './components/GlobalSearch.vue'
import { branding, logoUrl, preference, setMode } from './theme'

const router = useRouter()
const route = useRoute()

// On a narrow screen the navigation is a drawer. It closes on every move, so
// tapping a link never leaves it covering the page you asked for.
const navOpen = ref(false)
watch(() => route.fullPath, () => (navOpen.value = false))
// In the desktop app, administrators hear about a new version in the menu.
watch(() => desktop.on && session.user?.isAdmin, (admin) => { if (admin) checkForUpdate() }, { immediate: true })

// On a wide screen the navigation can be hidden for more room. The choice is
// this browser's, so it is remembered here rather than on the server.
const hiddenKey = 'mf-sidebar-hidden'
const navHidden = ref(readHidden())
function readHidden() {
  try { return localStorage.getItem(hiddenKey) === '1' } catch { return false }
}
const narrow = () => window.matchMedia('(max-width: 860px)').matches
function toggleNav() {
  if (narrow()) {
    navOpen.value = !navOpen.value
    return
  }
  navHidden.value = !navHidden.value
  try { localStorage.setItem(hiddenKey, navHidden.value ? '1' : '0') } catch { /* not remembered */ }
}

// Pins: the pages this person keeps at the top of the sidebar.
const target = computed(() => pinFor(route))
const samePath = (link: NavLink) => !!link.to && link.to.toLowerCase() === route.path.toLowerCase()
const pinnedAt = computed(() => session.pins.findIndex(samePath))
const pinBusy = ref(false)
const pinError = ref('')
const asItems = (links: NavLink[]): NavItem[] => links.map((l) => ({ type: l.type, ref: l.ref }))

async function togglePin() {
  if (!target.value || pinBusy.value) return
  pinBusy.value = true
  pinError.value = ''
  try {
    const items = asItems(session.pins)
    if (pinnedAt.value >= 0) {
      items.splice(pinnedAt.value, 1)
    } else if (target.value.item) {
      items.push(target.value.item)
    } else if (target.value.helpSlug) {
      const page = await api.get<{ id: string }>(`/help/pages/${target.value.helpSlug}`)
      items.push({ type: 'help', ref: page.id })
    }
    await savePins(items)
  } catch (e) {
    pinError.value = e instanceof Error ? e.message : 'Could not change your pins'
  } finally {
    pinBusy.value = false
  }
}

async function unpin(i: number) {
  const items = asItems(session.pins)
  items.splice(i, 1)
  await savePins(items).catch(() => undefined)
}

// Reordering pins: drag one onto another, or Alt+Up/Down on a focused pin.
const dragFrom = ref<number | null>(null)
async function movePin(from: number, to: number) {
  if (from === to || to < 0 || to >= session.pins.length) return
  const before = session.pins
  session.pins = moved(session.pins, from, to)
  await savePins(asItems(session.pins)).catch(() => (session.pins = before))
}
function dropOn(i: number) {
  if (dragFrom.value !== null) movePin(dragFrom.value, i)
  dragFrom.value = null
}

function toggleTheme() {
  setMode(preference.resolved === 'dark' ? 'light' : 'dark')
}

async function signOut() {
  // Leave the page first: cleared while it is still open, it would load
  // again signed out and fail.
  // A page with unsaved changes may ask to stay; then nobody signs out.
  if (await router.push({ name: 'login' })) return
  await logout()
}
</script>

<template>
  <main v-if="!session.user || route.meta.bare || route.name === 'login'" class="main">
    <router-view />
  </main>
  <div v-else class="layout" :class="{ 'nav-open': navOpen, 'nav-hidden': navHidden }">
    <div v-if="navOpen" class="nav-backdrop" @click="navOpen = false"></div>
    <nav class="sidebar" @keydown.esc="navOpen = false">
      <router-link to="/" class="brand">
        <img v-if="logoUrl()" :src="logoUrl()!" :alt="branding.appName" class="brand-logo" />
        <span v-else>{{ branding.appName }}</span>
      </router-link>
      <template v-if="session.pins.length">
        <div class="section">{{ t('nav.pinned') }}</div>
        <div
          v-for="(pin, i) in session.pins" :key="`${pin.type}:${pin.ref}`"
          class="pin" :class="{ dragging: dragFrom === i }" draggable="true"
          @dragstart="dragFrom = i" @dragend="dragFrom = null" @dragover.prevent @drop.prevent="dropOn(i)"
        >
          <router-link
            v-if="pin.to" :to="pin.to" :title="t('nav.dragHint')"
            @keydown.alt.up.prevent="movePin(i, i - 1)" @keydown.alt.down.prevent="movePin(i, i + 1)"
          >{{ navLabel(pin) }}</router-link>
          <a v-else :href="pin.href" target="_blank" rel="noopener">{{ navLabel(pin) }}</a>
          <button type="button" class="unpin" :aria-label="t('nav.unpin', { title: navLabel(pin) })" :title="t('shell.pin.unpin')" @click="unpin(i)">✕</button>
        </div>
      </template>
      <template v-for="(group, g) in session.nav" :key="g">
        <div v-if="group.title" class="section">{{ navLabel(group) }}</div>
        <template v-for="link in group.items" :key="`${link.type}:${link.ref}`">
          <router-link v-if="link.to" :to="link.to">{{ navLabel(link) }}</router-link>
          <a v-else :href="link.href" target="_blank" rel="noopener">{{ navLabel(link) }} <span aria-hidden="true">↗</span></a>
        </template>
      </template>
      <template v-if="session.user.isAdmin">
        <div class="section">{{ t('nav.section.setup') }}</div>
        <router-link to="/admin">{{ t('nav.admin.overview') }}</router-link>
        <router-link to="/admin/objects">{{ t('nav.admin.objects') }}</router-link>
        <router-link to="/admin/users">{{ t('nav.admin.users') }}</router-link>
        <router-link to="/admin/profiles">{{ t('nav.admin.profiles') }}</router-link>
        <router-link to="/admin/groups">{{ t('nav.admin.groups') }}</router-link>
        <router-link to="/admin/home-pages">{{ t('nav.admin.homePages') }}</router-link>
        <router-link to="/admin/sidebars">{{ t('nav.admin.sidebars') }}</router-link>
        <router-link to="/admin/branding">{{ t('nav.admin.branding') }}</router-link>
        <router-link to="/admin/languages">{{ t('nav.admin.languages') }}</router-link>
        <router-link to="/admin/translations">{{ t('nav.admin.translations') }}</router-link>
        <router-link to="/admin/email">{{ t('nav.admin.email') }}</router-link>
        <router-link to="/admin/tokens">{{ t('nav.admin.tokens') }}</router-link>
        <router-link to="/admin/forms">{{ t('nav.admin.forms') }}</router-link>
        <router-link to="/admin/import">{{ t('nav.admin.import') }}</router-link>
        <router-link to="/admin/plugins">{{ t('nav.admin.plugins') }}</router-link>
        <router-link to="/admin/jobs">{{ t('nav.admin.jobs') }}</router-link>
        <router-link to="/admin/recycle-bin">{{ t('nav.admin.recycleBin') }}</router-link>
        <router-link to="/admin/audit">{{ t('nav.admin.audit') }}</router-link>
        <router-link v-if="desktop.on" to="/admin/computer">
          {{ t('nav.admin.computer') }}<span v-if="desktop.update" class="badge text-bg-primary ms-1">{{ t('nav.admin.update') }}</span>
        </router-link>
      </template>
      <div v-if="session.version" class="version">{{ t('shell.version') }} {{ session.version }}</div>
    </nav>
    <div class="main">
      <header class="topbar">
        <button
          class="btn btn-outline-secondary icon-button nav-toggle"
          :aria-label="navHidden ? t('shell.menu.show') : t('shell.menu.label')" :title="navHidden ? t('shell.menu.show') : t('shell.menu.hide')"
          :aria-expanded="!navHidden" @click="toggleNav"
        >☰</button>
        <router-link to="/" class="topbar-brand">
          <img v-if="logoUrl()" :src="logoUrl()!" :alt="branding.appName" />
          <span v-else>{{ branding.appName }}</span>
        </router-link>
        <button
          v-if="target" class="btn btn-outline-secondary icon-button pin-toggle" :class="{ on: pinnedAt >= 0 }"
          :disabled="pinBusy" :aria-pressed="pinnedAt >= 0"
          :title="pinError || (pinnedAt >= 0 ? t('shell.pin.unpin') : t('shell.pin.pin'))"
          :aria-label="pinnedAt >= 0 ? t('shell.pin.unpin') : t('shell.pin.pin')" @click="togglePin"
        >{{ pinnedAt >= 0 ? '★' : '☆' }}</button>
        <GlobalSearch />
        <router-link to="/account" class="hide-narrow account-link" :title="t('shell.account')"><strong>{{ session.user.name }}</strong></router-link>
        <div class="btn-row">
          <span class="badge rounded-pill bg-body-secondary text-body-secondary">{{ session.user.isAdmin ? t('shell.role.admin') : session.user.profileName ?? t('shell.role.user') }}</span>
          <button
            class="btn btn-outline-secondary icon-button"
            :title="preference.resolved === 'dark' ? t('shell.theme.light') : t('shell.theme.dark')"
            :aria-label="preference.resolved === 'dark' ? t('shell.theme.light') : t('shell.theme.dark')"
            @click="toggleTheme"
          >
            {{ preference.resolved === 'dark' ? '☀' : '☾' }}
          </button>
          <button class="btn btn-outline-secondary" @click="signOut">{{ t('shell.signOut') }}</button>
        </div>
      </header>
      <main class="content">
        <router-view />
      </main>
    </div>
  </div>
</template>
