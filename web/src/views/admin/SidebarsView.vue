<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import type { SidebarDef } from '../../nav'

const sidebars = ref<SidebarDef[]>([])
const profiles = ref<{ id: string; name: string }[]>([])

onMounted(async () => {
  ;[sidebars.value, profiles.value] = await Promise.all([
    api.get<SidebarDef[]>('/admin/sidebars'),
    api.get<{ id: string; name: string }[]>('/admin/profiles'),
  ])
})

const profileName = (id: string) => profiles.value.find((p) => p.id.toUpperCase() === id.toUpperCase())?.name ?? 'Unknown profile'
const hasDefault = computed(() => sidebars.value.some((s) => s.isDefault))
function audience(s: SidebarDef) {
  const named = s.profiles.map(profileName)
  if (s.isDefault) named.unshift(named.length ? 'Everyone else' : 'Everyone')
  return named.join(', ') || 'Nobody yet'
}
const links = (s: SidebarDef) => s.groups.reduce((n, g) => n + g.items.length, 0)
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Sidebars</h1>
      <div class="sub">
        The links down the left of the app
        <HelpTip
          text="A sidebar is a set of named groups of links. Several profiles can share one, and one can be the default for everyone else. People only see the links they can open."
          label="Help for sidebars"
        />
      </div>
    </div>
    <router-link class="btn btn-primary" to="/admin/sidebars/new">New sidebar</router-link>
  </div>

  <div v-if="sidebars.length && !hasDefault" class="alert alert-warning">
    No sidebar is the default, so people whose profile has none see the standard sidebar.
  </div>

  <div v-if="sidebars.length" class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead><tr><th>Name</th><th>Links</th><th>Who sees it</th></tr></thead>
        <tbody>
          <tr v-for="s in sidebars" :key="s.id">
            <td data-l="Name"><router-link :to="`/admin/sidebars/${s.id}`">{{ s.name }}</router-link></td>
            <td data-l="Links">{{ links(s) }} in {{ s.groups.length }} {{ s.groups.length === 1 ? 'group' : 'groups' }}</td>
            <td data-l="Who sees it">{{ audience(s) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
  <div v-else class="empty">No sidebars yet. Everyone sees the standard sidebar.</div>
</template>
