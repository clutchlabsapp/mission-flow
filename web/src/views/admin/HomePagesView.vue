<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { homeLayouts } from '../../home'
import type { HomePageDef } from '../../types'
import { t } from '../../i18n'

const pages = ref<HomePageDef[]>([])
const profiles = ref<{ id: string; name: string }[]>([])

onMounted(async () => {
  ;[pages.value, profiles.value] = await Promise.all([
    api.get<HomePageDef[]>('/admin/home-pages'),
    api.get<{ id: string; name: string }[]>('/admin/profiles'),
  ])
})

const layoutLabel = (id: string) => homeLayouts.find((l) => l.id === id)?.label ?? id
const profileName = (id: string) => profiles.value.find((p) => p.id.toUpperCase() === id.toUpperCase())?.name ?? t('common.unknownProfile')
const hasDefault = computed(() => pages.value.some((p) => p.isDefault))
function audience(p: HomePageDef) {
  const named = p.profiles.map(profileName)
  if (p.isDefault) named.unshift(named.length ? t('common.everyoneElse') : t('common.everyone'))
  return named.join(', ') || t('common.nobodyYet')
}
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('nav.admin.homePages') }}</h1>
      <div class="sub">
        {{ t('homePages.whatPeopleSeeFirst') }}
        <HelpTip
          :text="t('homePages.aHomePageIs')"
          :label="t('homePages.helpForHomePages')"
        />
      </div>
    </div>
    <router-link class="btn btn-primary" to="/admin/home-pages/new">{{ t('common.newHomePage') }}</router-link>
  </div>

  <div v-if="pages.length && !hasDefault" class="alert alert-warning">
    {{ t('homePages.noPageIsThe') }}
  </div>

  <div v-if="pages.length" class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead><tr><th>{{ t('common.name') }}</th><th>{{ t('common.layout') }}</th><th>{{ t('common.whoSeesIt') }}</th><th>{{ t('common.actions') }}</th></tr></thead>
        <tbody>
          <tr v-for="p in pages" :key="p.id">
            <td :data-label="t('common.name')"><router-link :to="`/admin/home-pages/${p.id}`">{{ p.name }}</router-link></td>
            <td :data-label="t('common.layout')">{{ layoutLabel(p.layout) }}</td>
            <td :data-label="t('common.whoSeesIt')">{{ audience(p) }}</td>
            <td class="right"><router-link class="btn btn-sm btn-outline-secondary" :to="`/?page=${p.id}`">{{ t('common.preview') }}</router-link></td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
  <div v-else class="empty">{{ t('homePages.noHomePagesYet') }}</div>
</template>
