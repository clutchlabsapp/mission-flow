<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { api, type ApiError } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { docs } from '../../help'

interface AuditEntry {
  id: number
  at: string
  action: string
  actorId: string | null
  actorEmail: string | null
  actorName: string | null
  targetType: string | null
  targetId: string | null
  detail: Record<string, unknown>
  ip: string | null
}

const entries = ref<AuditEntry[]>([])
const actions = ref<string[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 50
const action = ref('')
const search = ref('')
const error = ref('')

const pageCount = computed(() => Math.max(Math.ceil(total.value / pageSize), 1))

/// The families a bare prefix filters, offered above the exact actions.
const families = computed(() => [...new Set(actions.value.map((a) => a.split('.')[0]))].sort())

async function load() {
  error.value = ''
  try {
    const params = new URLSearchParams({ page: String(page.value), pageSize: String(pageSize) })
    if (action.value) params.set('action', action.value)
    if (search.value) params.set('search', search.value)
    const result = await api.get<{ entries: AuditEntry[]; total: number }>(`/admin/audit?${params}`)
    entries.value = result.entries
    total.value = result.total
  } catch (e) {
    error.value = (e as ApiError).message
  }
}

const LABELS: Record<string, string> = {
  'auth.signIn': 'Signed in',
  'auth.signInFailed': 'Sign-in failed',
  'auth.signOut': 'Signed out',
  'object.created': 'Object created',
  'object.updated': 'Object changed',
  'object.deleted': 'Object deleted',
  'layout.saved': 'Layout saved',
  'user.created': 'User created',
  'user.updated': 'User changed',
  'profile.created': 'Profile created',
  'profile.updated': 'Profile changed',
  'profile.deleted': 'Profile deleted',
  'token.created': 'API token issued',
  'token.updated': 'API token changed',
  'token.revoked': 'API token revoked',
  'emailAccount.created': 'Email account added',
  'emailAccount.updated': 'Email account changed',
  'emailAccount.deleted': 'Email account deleted',
  'emailAccount.signedIn': 'Email account signed in',
  'plugin.installed': 'Plugin installed',
  'plugin.removed': 'Plugin removed',
  'plugin.erased': 'Plugin deleted',
  'plugin.screen_access': 'Plugin screen access changed',
  'view.exported': 'Exported CSV',
  'homePage.created': 'Home page created',
  'homePage.updated': 'Home page changed',
  'homePage.deleted': 'Home page deleted',
  'sidebar.created': 'Sidebar created',
  'sidebar.updated': 'Sidebar changed',
  'sidebar.deleted': 'Sidebar deleted',
  'form.created': 'Form created',
  'form.updated': 'Form changed',
  'form.deleted': 'Form deleted',
  'form.entryDeleted': 'Form entry deleted',
  'help.created': 'Help page created',
  'help.updated': 'Help page changed',
  'help.moved': 'Help page moved',
  'help.reset': 'Help page reset',
  'help.deleted': 'Help page deleted',
  'help.imageUploaded': 'Help picture uploaded',
}

function label(entry: AuditEntry) {
  return LABELS[entry.action] ?? entry.action
}

function describe(value: unknown): string {
  if (value === null || value === undefined) return '—'
  if (typeof value === 'boolean') return value ? 'yes' : 'no'
  if (Array.isArray(value)) return value.map(describe).join(', ')
  if (typeof value === 'object') {
    return Object.entries(value as Record<string, unknown>)
      .map(([k, v]) => `${k}: ${describe(v)}`)
      .join('; ')
  }
  return String(value)
}

/// Names first, then alphabetical: JSON object order is arbitrary, and a log
/// whose columns reshuffle between rows is hard to scan.
const DETAIL_ORDER = ['name', 'label', 'email', 'object']

function detailText(entry: AuditEntry) {
  const rank = (key: string) => {
    const index = DETAIL_ORDER.indexOf(key)
    return index === -1 ? DETAIL_ORDER.length : index
  }
  const parts = Object.entries(entry.detail)
    .sort(([a], [b]) => rank(a) - rank(b) || a.localeCompare(b))
    .map(([key, value]) => `${key}: ${describe(value)}`)
  // The id is only worth showing when nothing more readable names the target.
  const named = ['name', 'label', 'email'].some((key) => entry.detail[key])
  if (entry.targetId && !named) {
    parts.unshift(`${entry.targetType ?? 'target'}: ${entry.targetId}`)
  }
  return parts.join(' · ') || '—'
}

function when(value: string) {
  return new Date(value).toLocaleString()
}

watch([action, search], () => { page.value = 1; load() })
watch(page, load)

onMounted(async () => {
  actions.value = await api.get<string[]>('/admin/audit/actions')
  await load()
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Audit Log</h1>
      <div class="sub">Schema changes, permission changes, sign-ins and exports</div>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div class="card"><div class="card-body">
    <div class="grid cols-3">
      <div class="field">
        <label>
          Action
          <HelpTip
            text="A family such as **user** covers everything in it — user.created and user.updated alike. Pick an exact action to narrow further."
            label="Help for Action"
          />
        </label>
        <select class="form-select" v-model="action">
          <option value="">Everything</option>
          <optgroup label="Families">
            <option v-for="family in families" :key="family" :value="family">{{ family }}</option>
          </optgroup>
          <optgroup label="Exact">
            <option v-for="a in actions" :key="a" :value="a">{{ LABELS[a] ?? a }}</option>
          </optgroup>
        </select>
      </div>
      <div class="field">
        <label>
          Who or what
          <HelpTip
            text="Matches the email of the person who acted, or the id of the thing acted on."
            label="Help for Who or what"
          />
        </label>
        <input class="form-control" v-model="search" placeholder="email or id" />
      </div>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div v-if="entries.length" class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th style="width: 170px">When</th>
            <th style="width: 150px">Action</th>
            <th style="width: 190px">Who</th>
            <th>Detail</th>
            <th style="width: 120px">
              From
              <HelpTip
                text="The address the request came from. Behind a reverse proxy this is the forwarded client address, so make sure the proxy sets X-Forwarded-For."
                label="Help for From"
              />
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="entry in entries" :key="entry.id">
            <td data-label="When" class="muted">{{ when(entry.at) }}</td>
            <td data-label="Action">{{ label(entry) }}</td>
            <td data-label="Who">
              {{ entry.actorName ?? entry.actorEmail ?? 'Unknown' }}
              <div v-if="entry.actorName && entry.actorEmail" class="muted" style="font-size: 12px">
                {{ entry.actorEmail }}
              </div>
            </td>
            <td data-label="Detail" class="muted">{{ detailText(entry) }}</td>
            <td data-label="From" class="muted">{{ entry.ip ?? '—' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else class="empty">Nothing recorded yet.</div>

    <div v-if="pageCount > 1" class="btn-row">
      <button class="btn btn-outline-secondary" :disabled="page <= 1" @click="page -= 1">Previous</button>
      <span class="muted">Page {{ page }} of {{ pageCount }} ({{ total }} entries)</span>
      <button class="btn btn-outline-secondary" :disabled="page >= pageCount" @click="page += 1">Next</button>
    </div>
  </div></div>
</template>
