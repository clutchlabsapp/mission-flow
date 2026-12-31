<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import type { SidebarDef } from '../../nav'
import { t } from '../../i18n'

const sidebars = ref<SidebarDef[]>([])
const profiles = ref<{ id: string; name: string }[]>([])

onMounted(async () => {
  ;[sidebars.value, profiles.value] = await Promise.all([
    api.get<SidebarDef[]>('/admin/sidebars'),
    api.get<{ id: string; name: string }[]>('/admin/profiles'),
  ])
})

const profileName = (id: string) => profiles.value.find((p) => p.id.toUpperCase() === id.toUpperCase())?.name ?? t('common.unknownProfile')
const hasDefault = computed(() => sidebars.value.some((s) => s.isDefault))
function audience(s: SidebarDef) {
  const named = s.profiles.map(profileName)
  if (s.isDefault) named.unshift(named.length ? t('common.everyoneElse') : t('common.everyone'))
  return named.join(', ') || t('common.nobodyYet')
}
const links = (s: SidebarDef) => s.groups.reduce((n, g) => n + g.items.length, 0)
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('nav.admin.sidebars') }}</h1>
      <div class="sub">
        {{ t('sidebars.theLinksDownThe') }}
        <HelpTip
          :text="t('sidebars.aSidebarIsA')"
          :label="t('sidebars.helpForSidebars')"
        />
      </div>
    </div>
    <router-link class="btn btn-primary" to="/admin/sidebars/new">{{ t('common.newSidebar') }}</router-link>
  </div>

  <div v-if="sidebars.length && !hasDefault" class="alert alert-warning">
    {{ t('sidebars.noSidebarIsThe') }}
  </div>

  <div v-if="sidebars.length" class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead><tr><th>{{ t('common.name') }}</th><th>{{ t('sidebars.links') }}</th><th>{{ t('common.whoSeesIt') }}</th></tr></thead>
        <tbody>
          <tr v-for="s in sidebars" :key="s.id">
            <td :data-label="t('common.name')"><router-link :to="`/admin/sidebars/${s.id}`">{{ s.name }}</router-link></td>
            <td :data-label="t('sidebars.links')">{{ t('sidebars.inGroups', { count: s.groups.length, links: links(s) }) }}</td>
            <td :data-label="t('common.whoSeesIt')">{{ audience(s) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
  <div v-else class="empty">{{ t('sidebars.noSidebarsYetEveryone') }}</div>
</template>
