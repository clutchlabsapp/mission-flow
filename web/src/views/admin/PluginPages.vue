<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import { can } from '../../session'
import { docs } from '../../help'
import T from '../../components/T.vue'
import { t } from '../../i18n'

// A plugin's public pages. Each starts off; an administrator turns on the
// ones they want, at an address they choose, and can make one the front
// page that visitors who aren't signed in see.
interface Page {
  id: string
  title: string
  on: boolean
  at: string
  front: boolean
  url: string
  taken: boolean
}

const props = defineProps<{ pluginId: string }>()

const pages = ref<Page[]>([])
const addresses = ref<Record<string, string>>({})
const error = ref('')
const busy = ref(false)

async function load() {
  pages.value = await api.get<Page[]>(`/admin/plugins/${props.pluginId}/pages`)
  addresses.value = Object.fromEntries(pages.value.map((p) => [p.id, p.at]))
}

async function attempt(work: () => Promise<unknown>) {
  error.value = ''
  busy.value = true
  try {
    await work()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

const set = (p: Page, change: { on: boolean; front?: boolean }) => attempt(async () => {
  const front = change.front ?? p.front
  await api.put(`/admin/plugins/${props.pluginId}/pages/${p.id}`, { on: change.on, address: addresses.value[p.id], front: change.on && front })
  await load()
})

const moved = (p: Page) => p.on && addresses.value[p.id] !== p.at

onMounted(() => attempt(load))
</script>

<template>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <p class="muted small">
    <T k="pluginPages.publicPagesAnyoneCan"><template #link><a :href="docs.plugins + '#turning-on-a-plugins-pages'">{{ t('pluginPages.howPagesWork') }}</a></template></T>
  </p>
  <div v-for="p in pages" :key="p.id" class="site-page">
    <div class="site-page-head">
      <strong>{{ p.title }}</strong>
      <span v-if="p.on" class="badge rounded-pill bg-success-subtle text-success-emphasis">{{ t('common.on') }}</span>
      <span v-else class="badge rounded-pill bg-warning-subtle text-warning-emphasis">{{ t('common.off') }}</span>
      <span v-if="p.front" class="badge rounded-pill bg-info-subtle text-info-emphasis">{{ t('pluginPages.frontPage') }}</span>
    </div>
    <div v-if="p.on" class="small"><a :href="p.url" target="_blank" rel="noopener">{{ p.url }}</a></div>
    <div v-if="p.taken" class="small text-danger">{{ t('pluginPages.addressTaken') }}</div>
    <div class="small text-danger">{{ t('pluginPages.anyoneCanOpen') }}</div>
    <div v-if="can('plugins')" class="site-page-controls">
      <label class="site-page-address">
        <span class="form-label small">{{ t('helpEditor.address') }}</span>
        <input v-model.trim="addresses[p.id]" class="form-control" :disabled="busy" :aria-label="t('pluginPages.addressOf', { title: p.title })" />
      </label>
      <label v-if="p.on" class="form-check">
        <input type="checkbox" class="form-check-input" :checked="p.front" :disabled="busy" @change="set(p, { on: true, front: ($event.target as HTMLInputElement).checked })" />
        <span class="form-check-label">{{ t('pluginPages.makeFrontPage') }}</span>
      </label>
      <div class="btn-row">
        <button v-if="moved(p)" class="btn btn-primary" :disabled="busy" @click="set(p, { on: true })">{{ t('pluginPages.move') }}</button>
        <button v-if="p.on" class="btn btn-outline-secondary" :disabled="busy" :aria-label="t('pluginEndpoints.turnOff', { title: p.title })" @click="set(p, { on: false })">{{ t('common.turnOff') }}</button>
        <button v-else class="btn btn-primary" :disabled="busy" :aria-label="t('pluginEndpoints.turnOn', { title: p.title })" @click="set(p, { on: true })">{{ t('common.turnOn') }}</button>
      </div>
    </div>
    <div v-else class="small"><code>{{ p.at }}</code></div>
  </div>
</template>

<style scoped>
.site-page { margin-bottom: 18px; }
.site-page-head .badge { margin-left: 6px; }
.site-page a { overflow-wrap: anywhere; }
.site-page-controls { display: flex; flex-wrap: wrap; gap: 8px 16px; align-items: flex-end; margin-top: 8px; }
.site-page-address { flex: 1 1 220px; max-width: 360px; margin: 0; }
.site-page-controls .form-check { margin-bottom: 8px; }
</style>
