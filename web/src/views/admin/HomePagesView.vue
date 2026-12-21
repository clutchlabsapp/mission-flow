<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { homeLayouts } from '../../home'
import type { HomePageDef } from '../../types'

const pages = ref<HomePageDef[]>([])
const profiles = ref<{ id: string; name: string }[]>([])

onMounted(async () => {
  ;[pages.value, profiles.value] = await Promise.all([
    api.get<HomePageDef[]>('/admin/home-pages'),
    api.get<{ id: string; name: string }[]>('/admin/profiles'),
  ])
})

const layoutLabel = (id: string) => homeLayouts.find((l) => l.id === id)?.label ?? id
const profileName = (id: string) => profiles.value.find((p) => p.id.toUpperCase() === id.toUpperCase())?.name ?? 'Unknown profile'
const hasDefault = computed(() => pages.value.some((p) => p.isDefault))
function audience(p: HomePageDef) {
  const named = p.profiles.map(profileName)
  if (p.isDefault) named.unshift(named.length ? 'Everyone else' : 'Everyone')
  return named.join(', ') || 'Nobody yet'
}
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Home pages</h1>
      <div class="sub">
        What people see first after signing in
        <HelpTip
          text="A home page is a layout of columns holding views, dashboards, forms and new-record forms. Give each profile its own page, and make one the default for everyone else. People only see the parts they have access to."
          label="Help for home pages"
        />
      </div>
    </div>
    <router-link class="btn btn-primary" to="/admin/home-pages/new">New home page</router-link>
  </div>

  <div v-if="pages.length && !hasDefault" class="alert alert-warning">
    No page is the default, so people whose profile has no page see a plain list of objects.
  </div>

  <div v-if="pages.length" class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead><tr><th>Name</th><th>Layout</th><th>Who sees it</th><th>Actions</th></tr></thead>
        <tbody>
          <tr v-for="p in pages" :key="p.id">
            <td data-l="Name"><router-link :to="`/admin/home-pages/${p.id}`">{{ p.name }}</router-link></td>
            <td data-l="Layout">{{ layoutLabel(p.layout) }}</td>
            <td data-l="Who sees it">{{ audience(p) }}</td>
            <td class="right"><router-link class="btn btn-sm btn-outline-secondary" :to="`/?page=${p.id}`">Preview</router-link></td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
  <div v-else class="empty">No home pages yet. Everyone sees a plain list of objects.</div>
</template>
