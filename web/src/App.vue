<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import GlobalSearch from './components/GlobalSearch.vue'
import { logout, session } from './session'
import { branding, logoUrl, preference, setMode } from './theme'

const router = useRouter()
const route = useRoute()

// On a narrow screen the navigation is a drawer. It closes on every move, so
// tapping a link never leaves it covering the page you asked for.
const navOpen = ref(false)
watch(() => route.fullPath, () => (navOpen.value = false))
// Junction objects (Membership, Participation) are reached from related lists.
const objects = computed(() => session.objects.filter((o) => o.showInNavigation))

function toggleTheme() {
  setMode(preference.resolved === 'dark' ? 'light' : 'dark')
}

async function signOut() {
  await logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <div v-if="!session.user || route.meta.bare" class="main">
    <router-view />
  </div>
  <div v-else class="layout" :class="{ 'nav-open': navOpen }">
    <div v-if="navOpen" class="nav-backdrop" @click="navOpen = false"></div>
    <nav class="sidebar" @keydown.esc="navOpen = false">
      <router-link to="/" class="brand">
        <img v-if="logoUrl()" :src="logoUrl()!" :alt="branding.appName" class="brand-logo" />
        <span v-else>{{ branding.appName }}</span>
      </router-link>
      <router-link to="/">Home</router-link>
      <div class="section">Objects</div>
      <router-link v-for="o in objects" :key="o.apiName" :to="`/o/${o.apiName}`">
        {{ o.labelPlural }}
      </router-link>
      <template v-if="session.screens.length">
        <div class="section">Plugins</div>
        <router-link
          v-for="s in session.screens" :key="`${s.plugin}/${s.screen}`"
          :to="`/p/${s.plugin}/${s.screen}`" :title="s.pluginName"
        >{{ s.title }}</router-link>
      </template>
      <div class="section">Analyze</div>
      <router-link to="/views">Views</router-link>
      <router-link to="/dashboards">Dashboards</router-link>
      <router-link to="/help">Help</router-link>
      <template v-if="session.user.isAdmin">
        <div class="section">Setup</div>
        <router-link to="/admin">Object Manager</router-link>
        <router-link to="/admin/users">Users</router-link>
        <router-link to="/admin/profiles">Profiles</router-link>
        <router-link to="/admin/branding">Branding</router-link>
        <router-link to="/admin/email">Email</router-link>
        <router-link to="/admin/tokens">API Tokens</router-link>
        <router-link to="/admin/forms">Forms</router-link>
        <router-link to="/admin/import">Import</router-link>
        <router-link to="/admin/plugins">Plugins</router-link>
        <router-link to="/admin/recycle-bin">Recycle Bin</router-link>
        <router-link to="/admin/audit">Audit Log</router-link>
      </template>
      <div v-if="session.version" class="version">Version {{ session.version }}</div>
    </nav>
    <div class="main">
      <header class="topbar">
        <button class="btn btn-outline-secondary icon-button nav-toggle" aria-label="Menu" @click="navOpen = !navOpen">☰</button>
        <router-link to="/" class="topbar-brand">
          <img v-if="logoUrl()" :src="logoUrl()!" :alt="branding.appName" />
          <span v-else>{{ branding.appName }}</span>
        </router-link>
        <GlobalSearch />
        <strong class="hide-narrow">{{ session.user.name }}</strong>
        <div class="btn-row">
          <span class="badge rounded-pill bg-body-secondary text-body-secondary">{{ session.user.isAdmin ? 'Administrator' : session.user.profileName ?? 'User' }}</span>
          <button
            class="btn btn-outline-secondary icon-button"
            :title="preference.resolved === 'dark' ? 'Switch to the light theme' : 'Switch to the dark theme'"
            :aria-label="preference.resolved === 'dark' ? 'Switch to the light theme' : 'Switch to the dark theme'"
            @click="toggleTheme"
          >
            {{ preference.resolved === 'dark' ? '☀' : '☾' }}
          </button>
          <button class="btn btn-outline-secondary" @click="signOut">Sign out</button>
        </div>
      </header>
      <main class="content">
        <router-view />
      </main>
    </div>
  </div>
</template>
