<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import { can } from '../../session'
import { docs } from '../../help'
import { desktop } from '../../desktop'
import T from '../../components/T.vue'
import { t } from '../../i18n'
import { showMoment } from '../../zone'

// A plugin's endpoints: web addresses other systems call. Each starts off,
// and an administrator turns on the ones they want.
interface Endpoint {
  id: string
  title: string
  access?: 'token' | 'public'
  methods?: string[]
  write?: boolean
  on: boolean
  url: string
}

interface Call { id: number; at: string; hook: string; level: string; message: string }

const props = defineProps<{ pluginId: string }>()

const endpoints = ref<Endpoint[]>([])
const calls = ref<Call[]>([])
const error = ref('')
const busy = ref(false)

const isPublic = (e: Endpoint) => e.access === 'public'

async function load() {
  const list = await api.get<{ endpoints: Endpoint[]; calls: Call[] }>(`/admin/plugins/${props.pluginId}/endpoints`)
  endpoints.value = list.endpoints
  calls.value = list.calls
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

const set = (e: Endpoint, on: boolean) => attempt(async () => {
  await api.put(`/admin/plugins/${props.pluginId}/endpoints/${e.id}`, { on, access: e.access ?? '', write: e.write ?? false })
  await load()
})

const when = showMoment
const titleOf = (id: string) => endpoints.value.find((e) => e.id === id)?.title ?? id

onMounted(() => attempt(load))
</script>

<template>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <p class="muted small">
    <T k="pluginEndpoints.webAddressesOtherSystems"><template #link><a :href="docs.plugins + '#turning-on-a-plugins-endpoints'">{{ t('pluginEndpoints.howEndpointsWork') }}</a></template></T>
  </p>
  <p v-if="desktop.on" class="alert alert-secondary small">{{ t('pluginDesktop.endpoints') }}</p>
  <div v-for="e in endpoints" :key="e.id" class="endpoint">
    <div>
      <strong>{{ e.title }}</strong>
      <span v-if="e.on" class="badge rounded-pill bg-success-subtle text-success-emphasis">{{ t('common.on') }}</span>
      <span v-else class="badge rounded-pill bg-warning-subtle text-warning-emphasis">{{ t('common.off') }}</span>
      <div class="small"><code>{{ (e.methods ?? ['GET']).join(', ') }} {{ e.url }}</code></div>
      <div v-if="isPublic(e)" class="small text-danger">
        {{ t('pluginEndpoints.anyoneOnTheInternet') }}
      </div>
      <div v-else class="muted small">
        {{ e.write ? t('pluginEndpoints.tokenChanges') : t('pluginEndpoints.tokenReads') }}
      </div>
    </div>
    <template v-if="can('plugins')">
    <button v-if="e.on" class="btn btn-outline-secondary" :disabled="busy" :aria-label="t('pluginEndpoints.turnOff', { title: e.title })" @click="set(e, false)">{{ t('common.turnOff') }}</button>
    <button v-else class="btn btn-primary" :disabled="busy" :aria-label="t('pluginEndpoints.turnOn', { title: e.title })" @click="set(e, true)">{{ t('common.turnOn') }}</button>
    </template>
  </div>

  <div class="section-title">{{ t('pluginEndpoints.recentCalls') }}</div>
  <div v-if="!calls.length" class="muted small">{{ t('pluginEndpoints.noCallsYet') }}</div>
  <table v-else class="table table-sm calls">
    <tbody>
      <tr v-for="c in calls" :key="c.id" :class="{ 'text-danger': c.level === 'error' }">
        <td class="nowrap muted small">{{ when(c.at) }}</td>
        <td class="small">{{ titleOf(c.hook) }}</td>
        <td class="small">{{ c.message }}</td>
      </tr>
    </tbody>
  </table>
</template>

<style scoped>
.endpoint { display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; margin-bottom: 14px; }
.endpoint code { overflow-wrap: anywhere; }
.endpoint .badge { margin-left: 6px; }
.endpoint .btn { flex-shrink: 0; }
.calls td { border: 0; padding: 2px 8px; }
.nowrap { white-space: nowrap; width: 1%; }
</style>
