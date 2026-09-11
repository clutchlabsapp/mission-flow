<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { logout, session } from './session'

const router = useRouter()
// Junction objects (Membership, Participation) are reached from related lists.
const objects = computed(() => session.objects.filter((o) => o.showInNavigation))

async function signOut() {
  await logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <div v-if="!session.user" class="main">
    <router-view />
  </div>
  <div v-else class="layout">
    <nav class="sidebar">
      <div class="brand">Mission Flow</div>
      <router-link to="/">Home</router-link>
      <div class="section">Objects</div>
      <router-link v-for="o in objects" :key="o.apiName" :to="`/o/${o.apiName}`">
        {{ o.labelPlural }}
      </router-link>
      <div class="section">Analyze</div>
      <router-link to="/reports">Reports</router-link>
      <template v-if="session.user.isAdmin">
        <div class="section">Setup</div>
        <router-link to="/admin">Object Manager</router-link>
        <router-link to="/admin/users">Users</router-link>
        <router-link to="/admin/profiles">Profiles</router-link>
        <router-link to="/admin/tokens">API Tokens</router-link>
        <router-link to="/admin/audit">Audit Log</router-link>
      </template>
    </nav>
    <div class="main">
      <header class="topbar">
        <strong>{{ session.user.name }}</strong>
        <div class="btn-row">
          <span class="pill">{{ session.user.isAdmin ? 'Administrator' : session.user.profileName ?? 'User' }}</span>
          <button @click="signOut">Sign out</button>
        </div>
      </header>
      <main class="content">
        <router-view />
      </main>
    </div>
  </div>
</template>
