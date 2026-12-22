<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import { can } from '../../session'
import { docs } from '../../help'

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

const when = (at: string) => new Date(at).toLocaleString()
const titleOf = (id: string) => endpoints.value.find((e) => e.id === id)?.title ?? id

onMounted(() => attempt(load))
</script>

<template>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <p class="muted small">
    Web addresses other systems can call. Each stays off until you turn it on.
    <a :href="docs.plugins + '#turning-on-a-plugins-endpoints'">How endpoints work</a>
  </p>
  <div v-for="e in endpoints" :key="e.id" class="endpoint">
    <div>
      <strong>{{ e.title }}</strong>
      <span v-if="e.on" class="badge rounded-pill bg-success-subtle text-success-emphasis">On</span>
      <span v-else class="badge rounded-pill bg-warning-subtle text-warning-emphasis">Off</span>
      <div class="small"><code>{{ (e.methods ?? ['GET']).join(', ') }} {{ e.url }}</code></div>
      <div v-if="isPublic(e)" class="small text-danger">
        Anyone on the internet can call this, with no token. It can give out anything the plugin can read, but can't change records.
      </div>
      <div v-else class="muted small">
        Needs an API token, and does only what that token's user can.
        {{ e.write ? 'It can also use the plugin\'s permissions to change records and send email.' : 'It only reads.' }}
      </div>
    </div>
    <template v-if="can('plugins')">
    <button v-if="e.on" class="btn btn-outline-secondary" :disabled="busy" :aria-label="`Turn off ${e.title}`" @click="set(e, false)">Turn off</button>
    <button v-else class="btn btn-primary" :disabled="busy" :aria-label="`Turn on ${e.title}`" @click="set(e, true)">Turn on</button>
    </template>
  </div>

  <div class="section-title">Recent calls</div>
  <div v-if="!calls.length" class="muted small">No calls yet.</div>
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
