<script setup lang="ts">
// The Setup landing page: shortcuts to make things, what the system holds,
// and what takes up the database's space.
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { api } from '../../api'
import { auditLabel, auditSubject, type AuditEntry } from '../../audit'
import HelpTip from '../../components/HelpTip.vue'
import { fileSize } from '../../files'
import { can, session } from '../../session'
import T from '../../components/T.vue'
import { heard, t } from '../../i18n'
import { showDay, showMoment } from '../../zone'

interface Https {
  /** The domain the server answers HTTPS for by itself; empty when off. */
  domain: string
  state: 'off' | 'getting' | 'ready' | 'failed'
  problem?: string
  expires?: string
}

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
  /** The largest file a record takes. */
  fileLimitMB: number
  rollups: {
    pending: { object: string; field: string; done: number; since: string }[]
    problems: { object: string; field: string; recordId: string; name: string; message: string; at: string }[]
  }
  passwordReset: {
    /** What stops passwords being reset by email; empty when it works. */
    missing: ('key' | 'delivery' | 'account')[]
    desktop: boolean
    /** Where the links in emails go, and where this administrator is now
     *  when that is somewhere else. */
    siteAddress: string
    currentAddress?: string
    adminsNeedMfa: boolean
  }
  /** Only for an administrator, on a server. */
  https?: Https
}

const data = ref<Overview | null>(null)
const error = ref('')

onMounted(async () => {
  try {
    data.value = await api.get<Overview>('/admin/overview')
    fileLimit.value = data.value.fileLimitMB
    if (data.value.https) showHttps(data.value.https)
  } catch (e) {
    error.value = (e as Error).message
  }
})

const resetNeeds = { key: 'adminOverview.resetNeedsKey', delivery: 'adminOverview.resetNeedsDelivery', account: 'adminOverview.resetNeedsAccount' }
const switching = ref(false)
const switchError = ref('')

async function switchAddress() {
  const reset = data.value!.passwordReset
  switching.value = true
  switchError.value = ''
  try {
    reset.siteAddress = (await api.put<{ siteAddress: string }>('/admin/site-address', { address: reset.currentAddress })).siteAddress
    reset.currentAddress = undefined
  } catch (e) {
    switchError.value = (e as Error).message
  } finally {
    switching.value = false
  }
}

const fileLimit = ref(0)
const limitSaved = ref(false)
const limitError = ref('')
async function saveLimit() {
  limitError.value = ''
  try {
    data.value!.fileLimitMB = (await api.put<{ maximumMB: number }>('/admin/file-limit', { maximumMB: fileLimit.value })).maximumMB
    session.fileLimitMB = data.value!.fileLimitMB
    limitSaved.value = true
  } catch (e) {
    limitError.value = (e as Error).message
  }
}

const domain = ref('')
const httpsBusy = ref(false)
const httpsError = ref('')
let nextLook: ReturnType<typeof setTimeout> | undefined
let left = false
onBeforeUnmount(() => { left = true; clearTimeout(nextLook) })

function showHttps(status: Https) {
  data.value!.https = status
  domain.value = status.domain
  lookAgain()
}

/** Asks how it goes while a certificate is on its way. */
function lookAgain() {
  clearTimeout(nextLook)
  if (left || data.value?.https?.state !== 'getting') return
  nextLook = setTimeout(async () => {
    try {
      const status = await api.get<Https>('/admin/https')
      // A save under way answers for itself, and what is typed is kept.
      if (!httpsBusy.value) data.value!.https = status
    } catch { /* Asked again below. */ }
    lookAgain()
  }, 2000)
}

async function saveHttps() {
  const { domain: before, state } = data.value!.https!
  const asked = domain.value.trim()
  if (state === 'ready' && asked !== before && !confirm(t('adminOverview.httpsLeaveConfirm', { address: `https://${before}` }))) return
  httpsBusy.value = true
  httpsError.value = ''
  try {
    showHttps(await api.put<Https>('/admin/https', { domain: asked }))
  } catch (e) {
    httpsError.value = (e as Error).message
  } finally {
    httpsBusy.value = false
  }
}

const shown = 7
const number = (n: number) => n.toLocaleString()
const size = (bytes: number) => (bytes ? fileSize(bytes) : '—')
const engineName = computed(() => (data.value?.engine === 'postgres' ? t('adminOverview.postgres') : 'SQLite'))

// The biggest tables, then the rest as one row.
const tables = computed(() => {
  const all = data.value?.storage.tables ?? []
  const rows = all.slice(0, shown).map((one) => ({ name: one.name.replace(/_/g, ' '), bytes: one.bytes }))
  const rest = all.slice(shown)
  if (rest.length) rows.push({ name: t('adminOverview.otherTables', { count: rest.length }), bytes: rest.reduce((n, one) => n + one.bytes, 0) })
  const largest = Math.max(1, ...rows.map((r) => r.bytes))
  return rows.map((r) => ({ ...r, width: `${Math.max(1, Math.round((r.bytes / largest) * 100))}%` }))
})
// How much of the database is uploaded files, from the files' own sizes.
const filesShare = computed(() => {
  const d = data.value
  if (!d?.counts.fileBytes || !d.storage.bytes) return t('adminOverview.noFilesYet')
  return t('adminOverview.isFiles', { bytes: Math.max(1, Math.round((d.counts.fileBytes / d.storage.bytes) * 100)) })
})

function ago(at: string): string {
  const seconds = (Date.now() - new Date(at).getTime()) / 1000
  const say = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' })
  if (seconds < 3600) return say.format(-Math.max(1, Math.round(seconds / 60)), 'minute')
  if (seconds < 86400) return say.format(-Math.round(seconds / 3600), 'hour')
  if (seconds < 86400 * 7) return say.format(-Math.round(seconds / 86400), 'day')
  return showDay(at)
}
const who = (e: AuditEntry) => e.actorName ?? e.actorEmail ?? t('adminOverview.theSystem')
const objectLabel = (apiName: string) => session.objects.find((o) => o.apiName === apiName)?.labelPlural ?? apiName
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('nav.section.setup') }}</h1>
      <div v-if="data" class="sub">{{ t('adminOverview.versionDatabase', { version: data.version, engineName }) }}</div>
    </div>
    <div class="btn-row">
      <router-link v-if="can('data')" class="btn btn-primary" to="/admin/objects?new=1">{{ t('common.newObject') }}</router-link>
      <router-link v-if="can('users')" class="btn btn-outline-secondary" to="/admin/users?new=1">{{ t('adminOverview.newUser') }}</router-link>
      <router-link v-if="can('look')" class="btn btn-outline-secondary" to="/admin/home-pages/new">{{ t('common.newHomePage') }}</router-link>
      <router-link v-if="can('look')" class="btn btn-outline-secondary" to="/admin/sidebars/new">{{ t('common.newSidebar') }}</router-link>
      <router-link v-if="can('forms')" class="btn btn-outline-secondary" to="/admin/forms/new">{{ t('common.newForm') }}</router-link>
    </div>
  </div>
  <div v-if="session.mfa && !session.mfa.available" class="alert alert-warning">
    {{ t('adminOverview.twoStepSignIn') }}
    <template v-if="session.mfa.required">{{ t('adminOverview.yourProfileRequiresIt') }}</template>
  </div>
  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <div v-else-if="!data" class="muted">{{ t('common.loading') }}</div>

  <template v-if="data">
    <div class="overview-tiles">
      <component :is="can('users', 'profiles') ? RouterLink : 'div'" class="card overview-tile" :to="can('users', 'profiles') ? '/admin/users' : undefined">
        <span class="overview-tile-label">{{ t('nav.admin.users') }}</span>
        <strong>{{ number(data.counts.users) }}</strong>
        <span class="muted">{{ t('adminOverview.active', { activeUsers: number(data.counts.activeUsers), admins: t('adminOverview.admins', { count: data.counts.admins }) }) }}</span>
      </component>
      <component :is="can('data') ? RouterLink : 'div'" class="card overview-tile" :to="can('data') ? '/admin/objects' : undefined">
        <span class="overview-tile-label">{{ t('common.records') }}</span>
        <strong>{{ number(data.counts.records) }}</strong>
        <span class="muted">{{ t('adminOverview.inRecordTypes', { count: data.types }) }}</span>
      </component>
      <div class="card overview-tile">
        <span class="overview-tile-label">{{ t('common.files') }}</span>
        <strong>{{ number(data.counts.files) }}</strong>
        <span class="muted">{{ fileSize(data.counts.fileBytes) }}</span>
      </div>
      <div class="card overview-tile">
        <span class="overview-tile-label">{{ t('adminOverview.databaseSize') }}</span>
        <strong>{{ fileSize(data.storage.bytes) }}</strong>
        <span class="muted">{{ filesShare }}</span>
      </div>
      <component :is="can('plugins', 'oversight') ? RouterLink : 'div'" class="card overview-tile" :to="can('plugins', 'oversight') ? '/admin/plugins' : undefined">
        <span class="overview-tile-label">{{ t('nav.group.plugins') }}</span>
        <strong>{{ number(data.counts.plugins) }}</strong>
        <span class="muted">{{ data.counts.plugins ? t('adminOverview.running', { activePlugins: number(data.counts.activePlugins) }) : t('adminOverview.noneInstalled') }}</span>
      </component>
    </div>

    <section class="card"><div class="card-body">
      <h2 class="overview-heading">{{ t('adminOverview.forgottenPasswords') }}</h2>
      <template v-if="data.passwordReset.missing.length">
        <p>{{ t('adminOverview.resetOff') }}</p>
        <ul class="mb-0">
          <li v-for="one in data.passwordReset.missing" :key="one">{{ t(resetNeeds[one]) }}</li>
        </ul>
      </template>
      <p v-else class="mb-0">{{ t('adminOverview.resetOn') }}</p>
      <p v-if="data.passwordReset.adminsNeedMfa" class="muted mt-2 mb-0">{{ t('adminOverview.resetAdminsNeedMfa') }}</p>
      <template v-if="!data.passwordReset.desktop">
        <p class="muted mt-2 mb-0">
          <T v-if="data.passwordReset.siteAddress" k="adminOverview.linksOpen"><template #address><strong>{{ data.passwordReset.siteAddress }}</strong></template></T>
          <template v-else>{{ t('adminOverview.noSiteAddress') }}</template>
        </p>
        <div v-if="data.passwordReset.currentAddress" class="alert alert-warning mt-2 mb-0">
          <p><T k="adminOverview.addressDiffers"><template #address><strong>{{ data.passwordReset.currentAddress }}</strong></template></T></p>
          <div v-if="switchError" class="error" role="alert">{{ switchError }}</div>
          <button class="btn btn-sm btn-outline-secondary" :disabled="switching" @click="switchAddress">{{ t('adminOverview.useThisAddress') }}</button>
        </div>
      </template>
    </div></section>

    <section v-if="data.https" class="card"><div class="card-body">
      <h2 class="overview-heading">{{ t('adminOverview.https') }}</h2>
      <form class="https-domain" @submit.prevent="saveHttps">
        <div class="field">
          <label for="https-domain">{{ t('adminOverview.httpsDomain') }}</label>
          <input id="https-domain" v-model="domain" class="form-control" autocomplete="off" autocapitalize="off" spellcheck="false" />
        </div>
        <button class="btn btn-outline-secondary" :disabled="httpsBusy || (domain.trim() === data.https.domain && data.https.state !== 'failed')">{{
          data.https.state === 'failed' && domain.trim() === data.https.domain ? t('adminOverview.httpsTryAgain') : t('common.save')
        }}</button>
      </form>
      <div v-if="httpsError" class="error" role="alert">{{ httpsError }}</div>
      <div role="status">
        <p v-if="data.https.state === 'getting'" class="mt-2 mb-0">{{ t('adminOverview.httpsGetting', { domain: data.https.domain }) }}</p>
        <p v-else-if="data.https.state === 'ready'" class="mt-2 mb-0">
          <T k="adminOverview.httpsReady" :args="{ day: showDay(data.https.expires!) }"><template #address><a :href="`https://${data.https.domain}`">https://{{ data.https.domain }}</a></template></T>
        </p>
        <div v-else-if="data.https.state === 'failed'" class="alert alert-warning mt-2 mb-0">
          <p>{{ t('adminOverview.httpsFailed', { domain: data.https.domain }) }}</p>
          <p class="mb-0 https-problem">{{ heard(data.https.problem ?? '') }}</p>
        </div>
      </div>
      <p class="muted mt-2 mb-0">{{ t('adminOverview.httpsExplained') }}</p>
    </div></section>

    <section class="card"><div class="card-body">
      <h2 class="overview-heading">{{ t('common.files') }}</h2>
      <form class="file-limit" @submit.prevent="saveLimit">
        <div class="field">
          <label for="file-limit">{{ t('adminOverview.fileLimit') }}</label>
          <input id="file-limit" v-model.number="fileLimit" class="form-control" type="number" min="1" max="25" step="1" required @input="limitSaved = false" />
        </div>
        <button class="btn btn-outline-secondary" :disabled="fileLimit === data.fileLimitMB">{{ t('common.save') }}</button>
        <span v-if="limitSaved" class="muted" role="status">{{ t('common.saved') }}</span>
      </form>
      <div v-if="limitError" class="error" role="alert">{{ limitError }}</div>
      <p class="muted mt-2 mb-0">{{ t('adminOverview.fileLimitWhy') }}</p>
    </div></section>

    <section v-if="data.rollups.pending.length || data.rollups.problems.length" class="card"><div class="card-body">
      <h2 class="overview-heading">
        {{ t('adminOverview.rollUps') }}
        <HelpTip
          :text="t('adminOverview.aNewOrChanged')"
          :label="t('adminOverview.helpForRollUps')"
        />
      </h2>
      <ul class="overview-changes">
        <li v-for="p in data.rollups.pending" :key="`${p.object}.${p.field}`">
          <span><T k="adminOverview.workingOutOn" :args="{ object: objectLabel(p.object) }"><template #bold><strong>{{ p.field }}</strong></template></T></span>
          <span class="muted">{{ t('adminOverview.recordsDone', { count: p.done }) }}</span>
        </li>
        <li v-for="p in data.rollups.problems" :key="`${p.object}.${p.field}.${p.recordId}`">
          <span>
            <T k="adminOverview.keptItsOld" :args="{ message: heard(p.message) }"><template #link><router-link :to="`/o/${p.object}/${p.recordId}`">{{ p.name || p.recordId }}</router-link></template><template #bold><strong>{{ p.field }}</strong></template></T>
          </span>
          <time class="muted" :datetime="p.at" :title="showMoment(p.at)">{{ ago(p.at) }}</time>
        </li>
      </ul>
    </div></section>

    <div class="overview-columns">
      <section class="card"><div class="card-body">
        <h2 class="overview-heading">
          {{ t('adminOverview.spaceByTable') }}
          <HelpTip
            :text="t('adminOverview.howMuchOfThe')"
            :label="t('adminOverview.helpForSpaceBy')"
          />
        </h2>
        <div class="overview-bars">
          <div v-for="one in tables" :key="one.name" class="overview-bar">
            <span>{{ one.name }}</span>
            <span class="overview-track"><span :style="{ width: one.width }" /></span>
            <span class="right">{{ fileSize(one.bytes) }}</span>
          </div>
        </div>
        <p v-if="data.storage.unused" class="muted overview-note">
          {{ t('adminOverview.theSizeIncludesThat', { unused: fileSize(data.storage.unused) }) }}
        </p>
      </div></section>

      <section class="card"><div class="card-body">
        <h2 class="overview-heading">{{ t('adminOverview.spaceByRecordType') }}</h2>
        <div class="table-wrap">
          <table class="table align-middle overview-types">
            <thead><tr><th>{{ t('common.type') }}</th><th class="right">{{ t('common.records') }}</th><th class="right">{{ t('adminOverview.data') }}</th><th class="right">{{ t('common.files') }}</th><th class="right">{{ t('common.total') }}</th></tr></thead>
            <tbody>
              <tr v-for="one in data.byType" :key="one.object">
                <td>{{ one.label }} <span v-if="one.hidden" class="muted">{{ t('adminOverview.hidden') }}</span></td>
                <td class="right">{{ number(one.records) }}</td>
                <td class="right">{{ size(one.dataBytes) }}</td>
                <td class="right">{{ size(one.fileBytes) }}</td>
                <td class="right"><strong>{{ size(one.dataBytes + one.fileBytes) }}</strong></td>
              </tr>
            </tbody>
          </table>
        </div>
        <p class="muted overview-note">{{ t('adminOverview.recordsInTheRecycle') }}</p>
      </div></section>
    </div>

    <section class="card"><div class="card-body">
      <div class="overview-heading-row">
        <h2 class="overview-heading">{{ t('adminOverview.recentSetupChanges') }}</h2>
        <router-link v-if="can('oversight')" to="/admin/audit">{{ t('adminOverview.auditLog') }}</router-link>
      </div>
      <p v-if="!data.changes.length" class="muted overview-note">{{ t('adminOverview.nothingHasBeenChanged') }}</p>
      <ul class="overview-changes">
        <li v-for="c in data.changes" :key="c.id">
          <span>{{ who(c) }}: {{ auditLabel(c) }}<template v-if="auditSubject(c)">, {{ auditSubject(c) }}</template></span>
          <time class="muted" :datetime="c.at" :title="showMoment(c.at)">{{ ago(c.at) }}</time>
        </li>
      </ul>
    </div></section>
  </template>
</template>

<style scoped>
.file-limit { display: flex; align-items: flex-end; gap: 10px; }
.file-limit .field { margin: 0; width: 180px; }
.https-domain { display: flex; align-items: flex-end; gap: 10px; flex-wrap: wrap; }
.https-domain .field { margin: 0; flex: 0 1 320px; }
.https-problem { overflow-wrap: anywhere; }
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
