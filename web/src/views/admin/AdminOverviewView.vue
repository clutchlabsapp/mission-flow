<script setup lang="ts">
// The Setup landing page: shortcuts to make things, what the system holds,
// and what takes up the database's space.
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { api } from '../../api'
import { auditLabel, auditSubject, type AuditEntry } from '../../audit'
import HelpTip from '../../components/HelpTip.vue'
import { fileSize } from '../../files'
import { can, session } from '../../session'

interface Overview {
  version: string
  engine: string
  counts: {
    users: number; activeUsers: number; admins: number
    records: number; files: number; fileBytes: number
    plugins: number; activePlugins: number
  }
  types: number
  storage: { bytes: number; unused: number; tables: { name: string; bytes: number }[] }
  byType: { object: string; label: string; hidden?: boolean; records: number; dataBytes: number; fileBytes: number }[]
  changes: AuditEntry[]
  rollups: {
    pending: { object: string; field: string; done: number; since: string }[]
    problems: { object: string; field: string; recordId: string; name: string; message: string; at: string }[]
  }
}

const data = ref<Overview | null>(null)
const error = ref('')

onMounted(async () => {
  try {
    data.value = await api.get<Overview>('/admin/overview')
  } catch (e) {
    error.value = (e as Error).message
  }
})

const shown = 7
const number = (n: number) => n.toLocaleString()
const size = (bytes: number) => (bytes ? fileSize(bytes) : '—')
const plural = (n: number, one: string, many: string) => `${number(n)} ${n === 1 ? one : many}`
const engineName = computed(() => (data.value?.engine === 'postgres' ? 'Postgres' : 'SQLite'))

// The biggest tables, then the rest as one row.
const tables = computed(() => {
  const all = data.value?.storage.tables ?? []
  const rows = all.slice(0, shown).map((t) => ({ name: t.name.replace(/_/g, ' '), bytes: t.bytes }))
  const rest = all.slice(shown)
  if (rest.length) rows.push({ name: plural(rest.length, 'other table', 'other tables'), bytes: rest.reduce((n, t) => n + t.bytes, 0) })
  const largest = Math.max(1, ...rows.map((r) => r.bytes))
  return rows.map((r) => ({ ...r, width: `${Math.max(1, Math.round((r.bytes / largest) * 100))}%` }))
})
// How much of the database is uploaded files, from the files' own sizes.
const filesShare = computed(() => {
  const d = data.value
  if (!d?.counts.fileBytes || !d.storage.bytes) return 'No files yet'
  return `${Math.max(1, Math.round((d.counts.fileBytes / d.storage.bytes) * 100))}% is files`
})

function ago(at: string): string {
  const seconds = (Date.now() - new Date(at).getTime()) / 1000
  const say = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' })
  if (seconds < 3600) return say.format(-Math.max(1, Math.round(seconds / 60)), 'minute')
  if (seconds < 86400) return say.format(-Math.round(seconds / 3600), 'hour')
  if (seconds < 86400 * 7) return say.format(-Math.round(seconds / 86400), 'day')
  return new Date(at).toLocaleDateString()
}
const who = (e: AuditEntry) => e.actorName ?? e.actorEmail ?? 'The system'
const objectLabel = (apiName: string) => session.objects.find((o) => o.apiName === apiName)?.labelPlural ?? apiName
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Setup</h1>
      <div v-if="data" class="sub">Version {{ data.version }} · {{ engineName }} database</div>
    </div>
    <div class="btn-row">
      <router-link v-if="can('data')" class="btn btn-primary" to="/admin/objects?new=1">New object</router-link>
      <router-link v-if="can('users')" class="btn btn-outline-secondary" to="/admin/users?new=1">New user</router-link>
      <router-link v-if="can('look')" class="btn btn-outline-secondary" to="/admin/home-pages/new">New home page</router-link>
      <router-link v-if="can('look')" class="btn btn-outline-secondary" to="/admin/sidebars/new">New sidebar</router-link>
      <router-link v-if="can('forms')" class="btn btn-outline-secondary" to="/admin/forms/new">New form</router-link>
    </div>
  </div>
  <div v-if="session.mfa && !session.mfa.available" class="alert alert-warning">
    Two-step sign-in is off for everyone, administrators included, because the server's encryption key
    (ENCRYPTION_KEY) isn't set.
    <template v-if="session.mfa.required">Your profile requires it, so you'll set it up at your next sign-in once the key is set.</template>
  </div>
  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <div v-else-if="!data" class="muted">Loading…</div>

  <template v-if="data">
    <div class="overview-tiles">
      <component :is="can('users', 'profiles') ? RouterLink : 'div'" class="card overview-tile" :to="can('users', 'profiles') ? '/admin/users' : undefined">
        <span class="overview-tile-label">Users</span>
        <strong>{{ number(data.counts.users) }}</strong>
        <span class="muted">{{ number(data.counts.activeUsers) }} active · {{ plural(data.counts.admins, 'admin', 'admins') }}</span>
      </component>
      <component :is="can('data') ? RouterLink : 'div'" class="card overview-tile" :to="can('data') ? '/admin/objects' : undefined">
        <span class="overview-tile-label">Records</span>
        <strong>{{ number(data.counts.records) }}</strong>
        <span class="muted">in {{ plural(data.types, 'record type', 'record types') }}</span>
      </component>
      <div class="card overview-tile">
        <span class="overview-tile-label">Files</span>
        <strong>{{ number(data.counts.files) }}</strong>
        <span class="muted">{{ fileSize(data.counts.fileBytes) }}</span>
      </div>
      <div class="card overview-tile">
        <span class="overview-tile-label">Database size</span>
        <strong>{{ fileSize(data.storage.bytes) }}</strong>
        <span class="muted">{{ filesShare }}</span>
      </div>
      <component :is="can('plugins', 'oversight') ? RouterLink : 'div'" class="card overview-tile" :to="can('plugins', 'oversight') ? '/admin/plugins' : undefined">
        <span class="overview-tile-label">Plugins</span>
        <strong>{{ number(data.counts.plugins) }}</strong>
        <span class="muted">{{ data.counts.plugins ? `${number(data.counts.activePlugins)} running` : 'none installed' }}</span>
      </component>
    </div>

    <section v-if="data.rollups.pending.length || data.rollups.problems.length" class="card"><div class="card-body">
      <h2 class="overview-heading">
        Roll-ups
        <HelpTip
          text="A new or changed roll-up is worked out for every record in the background. A record whose validation rules refuse its new total keeps the old one and is listed here: fix the record or the rule, then use Recalculate on the field. [Roll-ups](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/fields.md#roll-ups)"
          label="Help for roll-ups"
        />
      </h2>
      <ul class="overview-changes">
        <li v-for="p in data.rollups.pending" :key="`${p.object}.${p.field}`">
          <span>Working out <strong>{{ p.field }}</strong> on {{ objectLabel(p.object) }}</span>
          <span class="muted">{{ plural(p.done, 'record', 'records') }} done</span>
        </li>
        <li v-for="p in data.rollups.problems" :key="`${p.object}.${p.field}.${p.recordId}`">
          <span>
            <router-link :to="`/o/${p.object}/${p.recordId}`">{{ p.name || p.recordId }}</router-link>
            kept its old <strong>{{ p.field }}</strong>: {{ p.message }}
          </span>
          <time class="muted" :datetime="p.at" :title="new Date(p.at).toLocaleString()">{{ ago(p.at) }}</time>
        </li>
      </ul>
    </div></section>

    <div class="overview-columns">
      <section class="card"><div class="card-body">
        <h2 class="overview-heading">
          Space by table
          <HelpTip
            text="How much of the database each table takes, its indexes included. Files are stored inside the database, in the files table."
            label="Help for space by table"
          />
        </h2>
        <div class="overview-bars">
          <div v-for="t in tables" :key="t.name" class="overview-bar">
            <span>{{ t.name }}</span>
            <span class="overview-track"><span :style="{ width: t.width }" /></span>
            <span class="right">{{ fileSize(t.bytes) }}</span>
          </div>
        </div>
        <p v-if="data.storage.unused" class="muted overview-note">
          The size includes {{ fileSize(data.storage.unused) }} that SQLite keeps free after deletes, for new data to reuse.
        </p>
      </div></section>

      <section class="card"><div class="card-body">
        <h2 class="overview-heading">Space by record type</h2>
        <div class="table-wrap">
          <table class="table align-middle overview-types">
            <thead><tr><th>Type</th><th class="right">Records</th><th class="right">Data</th><th class="right">Files</th><th class="right">Total</th></tr></thead>
            <tbody>
              <tr v-for="t in data.byType" :key="t.object">
                <td>{{ t.label }} <span v-if="t.hidden" class="muted">(hidden)</span></td>
                <td class="right">{{ number(t.records) }}</td>
                <td class="right">{{ size(t.dataBytes) }}</td>
                <td class="right">{{ size(t.fileBytes) }}</td>
                <td class="right"><strong>{{ size(t.dataBytes + t.fileBytes) }}</strong></td>
              </tr>
            </tbody>
          </table>
        </div>
        <p class="muted overview-note">Records in the recycle bin aren't counted. A file on several records counts once, against the first.</p>
      </div></section>
    </div>

    <section class="card"><div class="card-body">
      <div class="overview-heading-row">
        <h2 class="overview-heading">Recent setup changes</h2>
        <router-link v-if="can('oversight')" to="/admin/audit">Audit log</router-link>
      </div>
      <p v-if="!data.changes.length" class="muted overview-note">Nothing has been changed yet.</p>
      <ul class="overview-changes">
        <li v-for="c in data.changes" :key="c.id">
          <span>{{ who(c) }}: {{ auditLabel(c) }}<template v-if="auditSubject(c)">, {{ auditSubject(c) }}</template></span>
          <time class="muted" :datetime="c.at" :title="new Date(c.at).toLocaleString()">{{ ago(c.at) }}</time>
        </li>
      </ul>
    </div></section>
  </template>
</template>

<style scoped>
.overview-tiles { display: grid; grid-template-columns: repeat(auto-fit, minmax(170px, 1fr)); gap: 12px; margin-bottom: 16px; }
.overview-tile { display: flex; flex-direction: column; gap: 2px; padding: 16px; margin: 0; color: inherit; }
a.overview-tile:hover { text-decoration: none; border-color: var(--brand); }
.overview-tile strong { font-size: 28px; font-weight: 600; line-height: 1.2; }
.overview-tile .muted, .overview-tile-label { font-size: 13px; }
.overview-tile-label { color: var(--muted); }
.overview-columns { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(380px, 100%), 1fr)); gap: 16px; align-items: start; }
.overview-columns .card { margin-bottom: 16px; }
.overview-heading { font-size: 16px; font-weight: 600; margin: 0 0 14px; display: flex; align-items: center; gap: 6px; }
.overview-heading-row { display: flex; justify-content: space-between; align-items: baseline; gap: 12px; }
.overview-bars { display: flex; flex-direction: column; gap: 10px; font-size: 14px; }
.overview-bar { display: grid; grid-template-columns: minmax(0, 150px) minmax(0, 1fr) 72px; gap: 10px; align-items: center; }
.overview-bar > span:first-child { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.overview-track { height: 10px; background: var(--surface-2); border-radius: 5px; overflow: hidden; }
.overview-track span { display: block; height: 100%; background: var(--brand); }
.overview-types { font-size: 14px; margin: 0; }
.overview-note { font-size: 13px; margin: 12px 0 0; }
.overview-changes { list-style: none; padding: 0; margin: 0; font-size: 14px; }
.overview-changes li { display: flex; justify-content: space-between; gap: 12px; padding: 8px 0; border-top: 1px solid var(--border); }
.overview-changes time { white-space: nowrap; }
</style>
