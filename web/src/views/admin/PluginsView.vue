<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import PluginConnections from './PluginConnections.vue'
import PluginCatalog, { type CatalogEntry } from './PluginCatalog.vue'
import PluginEndpoints from './PluginEndpoints.vue'
import { docs } from '../../help'
import { can, refreshObjects } from '../../session'
import T from '../../components/T.vue'
import { t } from '../../i18n'

interface Manifest {
  id: string
  name: string
  version: string
  description?: string
  author?: string
  homepage?: string
  permissions?: string[]
  logic?: Logic
  screens?: Screen[]
  endpoints?: { id: string; title: string; access?: 'token' | 'public'; write?: boolean }[]
  connections?: { id: string; label: string; hosts: string[] }[]
  payments?: { connection: string; currencies: string[] }
}

interface Screen { id: string; title: string; audience?: 'admins' | 'everyone'; fetch?: boolean }

interface ScreenAccess extends Screen { profiles: string[] | null }

interface Profile { id: string; name: string }

interface Logic {
  entry: string
  beforeSave?: string[]
  events?: string[]
  schedules?: { name: string; every: 'hour' | 'day' }[]
}

interface Installed {
  id: string
  pluginId: string
  name: string
  version: string
  repositoryUrl: string
  tag: string
  commit: string
  manifest: Manifest
  objects: string[]
  isActive: boolean
  // Turned on: its hooks, screens and payments run.
  enabled: boolean
  // Comes with MissionFlow: turned off, never removed.
  builtIn: boolean
  updatedAt?: string
}

interface PlannedObject { apiName: string; label: string; fieldCount: number; restored: boolean }

interface Preview {
  repository: string
  tag: string
  commit: string
  manifest: Manifest
  objects: PlannedObject[]
  reinstall: boolean
  sources?: Record<string, string>
  limits: { publicAddressesOnly: boolean; downloadMB: number; webResponseMB: number }
}

interface LogLine { id: number; at: string; hook: string; level: string; message: string }

const plugins = ref<Installed[]>([])
const error = ref('')
const notice = ref('')
const busy = ref(false)

// Installing goes in three steps: a repository, one of its releases, and
// approving what that release adds.
const repository = ref('')
const token = ref('')
const releases = ref<string[]>([])
const tag = ref('')
const preview = ref<Preview | null>(null)

async function load() {
  plugins.value = await api.get<Installed[]>('/admin/plugins')
}

async function step<T>(work: () => Promise<T>): Promise<T | undefined> {
  error.value = ''
  notice.value = ''
  busy.value = true
  try {
    return await work()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

async function findReleases() {
  preview.value = null
  releases.value = []
  const found = await step(() =>
    api.post<{ repository: string; releases: string[] }>('/admin/plugins/releases', { repository: repository.value, token: token.value }))
  if (!found) return
  repository.value = found.repository
  releases.value = found.releases
  tag.value = found.releases[0]
}

async function check(commit = '') {
  preview.value = (await step(() =>
    api.post<Preview>('/admin/plugins/preview', { repository: repository.value, tag: tag.value, token: token.value, commit }))) ?? null
}

// A plugin picked from the catalog goes straight to the same check, and is
// refused if its release is no longer the commit the catalog lists.
const installCard = ref<HTMLElement | null>(null)
async function pick(entry: CatalogEntry) {
  reset()
  repository.value = entry.repo
  releases.value = [entry.version]
  tag.value = entry.version
  installCard.value?.scrollIntoView({ block: 'start', behavior: 'smooth' })
  await check(entry.commit)
}

async function install() {
  const p = preview.value
  if (!p) return
  const installed = await step(() =>
    api.post<Installed>('/admin/plugins/install', { repository: p.repository, tag: p.tag, commit: p.commit, token: token.value }))
  if (!installed) return
  reset()
  notice.value = t('plugins.installedItsObjectsAre', { name: installed.name, version: installed.version })
  await Promise.all([load(), refreshObjects()])
}

function reset() {
  repository.value = ''
  token.value = ''
  releases.value = []
  tag.value = ''
  preview.value = null
}

// Removing asks how: hide the plugin's objects and keep their records, or
// delete them for good, which needs the plugin's id typed to confirm.
const removing = ref<Installed | null>(null)
const removeHow = ref<'hide' | 'delete'>('hide')
const confirmText = ref('')

function startRemove(p: Installed, how: 'hide' | 'delete') {
  removing.value = p
  removeHow.value = how
  confirmText.value = ''
}

async function remove() {
  const p = removing.value
  if (!p) return
  const erase = removeHow.value === 'delete'
  const result = await step(() =>
    api.del<{ records: number }>(`/admin/plugins/${p.pluginId}${erase ? '?erase=true' : ''}`))
  if (!result) return
  removing.value = null
  notice.value = erase
    ? t('plugins.deletedItsObjectsAnd', { count: result.records, name: p.name })
    : t('plugins.removedItsObjectsAre', { name: p.name })
  await Promise.all([load(), refreshObjects()])
}

// Turning a plugin on or off keeps its records and saved keys.
async function setEnabled(p: Installed, on: boolean) {
  const result = await step(() => api.put<Installed>(`/admin/plugins/${p.pluginId}/enabled`, { enabled: on }))
  if (!result) return
  const needsKeys = on && p.manifest.connections?.length
  notice.value = on
    ? t('plugins.turnedOn', { name: p.name, Connections: needsKeys ? ' If you haven\'t yet, save its keys under Connections.' : '' })
    : t('plugins.turnedOffItsRecords', { name: p.name })
  await load()
}

function installAgain(p: Installed) {
  reset()
  repository.value = p.repositoryUrl
  findReleases()
}

/// What a permission lets the plugin do, in words, with the limits it
/// runs under.
function describe(permission: string, limits?: Preview['limits']): string {
  const [action, target] = permission.split(':')
  switch (action) {
    case 'records.read': return t('plugins.readRecords', { target })
    case 'records.write': return t('plugins.readCreateAndChange', { target })
    case 'email.send': return t('plugins.sendEmailFromYour')
    case 'http':
      return limits
        ? t('plugins.reachOnTheWeb', { target, webResponseMB: limits.webResponseMB })
        : t('plugins.reachOnTheWeb2', { target })
  }
  return permission
}

/// When the plugin's code runs, in words.
function moments(m: Manifest): string[] {
  const logic = m.logic
  if (!logic) return []
  return [
    ...(logic.beforeSave ?? []).map((o) => t('plugins.checksRecordsBeforeEach', { o })),
    ...(logic.events ?? []).map((o) => t('plugins.isToldWhenRecords', { o })),
    ...(logic.schedules ?? []).map((s) => t('plugins.runsEvery', { name: s.name, every: s.every })),
    ...(m.screens ?? []).map((s) => s.fetch ? t('plugins.addsScreenThatFetches', { title: s.title, audience: audience(s) }) : t('plugins.addsScreen', { title: s.title, audience: audience(s) })),
    ...(m.endpoints ?? []).map((e) => t('plugins.canAnswerCallsFrom', { title: e.title, e: callers(e) })),
    ...(m.connections ?? []).map((c) => t('plugins.connectsToAtWith', { label: c.label, hosts: c.hosts.join(', ') })),
    ...(m.payments ? [t('plugins.takesPaymentsOnForms', { currencies: m.payments.currencies.join(', ') })] : []),
  ]
}

const callers = (e: { access?: string; write?: boolean }) =>
  e.access === 'public' ? t('plugins.anyoneWithoutAToken')
    : e.write ? t('plugins.withTokenChange') : t('plugins.withTokenRead')

const audience = (s: Screen) => (s.audience === 'everyone' ? t('plugins.everyoneSignedIn') : t('plugins.administratorsOnly'))

// An installed plugin's code, log, screens, endpoints or connections, opened below its row.
type Panel = 'code' | 'log' | 'screens' | 'endpoints' | 'connections'
const opened = ref<{ id: string; kind: Panel } | null>(null)
const openedSources = ref<Record<string, string>>({})
const openedLogs = ref<LogLine[]>([])
const openedScreens = ref<ScreenAccess[]>([])
const profiles = ref<Profile[]>([])

async function open(p: Installed, kind: Panel) {
  if (opened.value?.id === p.id && opened.value.kind === kind) {
    opened.value = null
    return
  }
  if (kind === 'connections' || kind === 'endpoints') {
    opened.value = { id: p.id, kind }
    return
  }
  const loaded = await step(async () => {
    if (kind === 'code') openedSources.value = await api.get<Record<string, string>>(`/admin/plugins/${p.pluginId}/sources`)
    else if (kind === 'log') openedLogs.value = await api.get<LogLine[]>(`/admin/plugins/${p.pluginId}/logs`)
    else {
      const [screens, all] = await Promise.all([
        api.get<ScreenAccess[]>(`/admin/plugins/${p.pluginId}/screens`),
        api.get<Profile[]>('/admin/profiles'),
      ])
      openedScreens.value = screens.map((s) => ({ ...s, profiles: s.profiles ?? [] }))
      profiles.value = all
    }
    return true
  })
  if (loaded) opened.value = { id: p.id, kind }
}

// A screen for everyone can be narrowed to chosen profiles; none chosen
// means everyone signed in.
async function saveScreen(p: Installed, s: ScreenAccess) {
  const saved = await step(() => api.put(`/admin/plugins/${p.pluginId}/screens/${s.id}`, { profiles: s.profiles }))
  if (saved) notice.value = t('plugins.savedWhoCanOpen', { title: s.title })
}

const when = (at: string) => new Date(at).toLocaleString()

const short = (commit: string) => commit.slice(0, 7)
const label = (url: string) => url.replace(/^https:\/\//, '')

onMounted(load)
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('plugins.plugins') }}</h1>
      <div class="sub">{{ t('plugins.objectsAndCodeOther') }}</div>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="notice" class="alert alert-success">{{ notice }}</div>

  <PluginCatalog v-if="can('plugins')" :busy="busy" :installed="plugins" @pick="pick" />

  <div v-if="can('plugins')" ref="installCard" class="card"><div class="card-body">
    <div class="section-title">
      {{ t('plugins.installAPluginFrom') }}
      <HelpTip :text="t('plugins.aPluginIsA', { plugins: docs.plugins })" :label="t('plugins.helpForPlugins')" />
    </div>
    <div class="grid cols-3">
      <div class="field span-2">
        <label for="plugin-repository-address">{{ t('plugins.repositoryAddress') }} <span class="req">*</span></label>
        <input id="plugin-repository-address" class="form-control" v-model="repository" placeholder="github.com/owner/repository" @keydown.enter="findReleases" />
      </div>
      <div class="field">
        <label for="plugin-access-token">
          {{ t('plugins.accessToken') }}
          <HelpTip :text="t('plugins.onlyForAPrivate')" :label="t('plugins.helpForAccessToken')" />
        </label>
        <input id="plugin-access-token" class="form-control" v-model="token" type="password" autocomplete="off" :placeholder="t('plugins.publicRepositoriesNeedNone')" />
      </div>
    </div>
    <div class="btn-row">
      <button class="btn btn-primary" :disabled="!repository || busy" @click="findReleases">{{ t('plugins.findReleases') }}</button>
      <template v-if="releases.length">
        <select class="form-select release-select" v-model="tag" :aria-label="t('plugins.release')" @change="preview = null">
          <option v-for="r in releases" :key="r" :value="r">{{ r }}</option>
        </select>
        <button class="btn btn-outline-secondary" :disabled="busy" @click="check()">{{ t('plugins.checkWhatItAdds') }}</button>
      </template>
    </div>

    <div v-if="preview" class="preview">
      <h2 class="h5">{{ preview.manifest.name }} <span class="muted">{{ preview.manifest.version }}</span></h2>
      <p v-if="preview.manifest.description">{{ preview.manifest.description }}</p>
      <div class="muted small">
        <span v-if="preview.manifest.author">{{ t('plugins.by', { author: preview.manifest.author }) }} </span>
        <a v-if="preview.manifest.homepage" :href="preview.manifest.homepage" target="_blank" rel="noopener">{{ t('plugins.homepage') }}</a>
        <span v-if="preview.manifest.homepage"> · </span>
        <T k="plugins.atCommit" :args="{ repository: label(preview.repository), tag: preview.tag }"><template #code><code>{{ short(preview.commit) }}</code></template></T>
      </div>

      <div class="alert alert-warning small">
        {{ t('plugins.installPluginsOnlyFrom', { downloadMB: preview.limits.downloadMB }) }}
      </div>

      <template v-if="preview.objects.length">
      <div class="section-title">{{ t('plugins.itAddsObjects', { count: preview.objects.length }) }}</div>
      <table class="table align-middle">
        <thead><tr><th>{{ t('plugins.object') }}</th><th>{{ t('plugins.apiName') }}</th><th>{{ t('plugins.fields') }}</th><th>{{ t('plugins.actions') }}</th></tr></thead>
        <tbody>
          <tr v-for="o in preview.objects" :key="o.apiName">
            <td>{{ o.label }}</td>
            <td><code>{{ o.apiName }}</code></td>
            <td>{{ o.fieldCount }}</td>
            <td class="muted small">{{ o.restored ? t('plugins.comesBackWithIts') : t('plugins.new') }}</td>
          </tr>
        </tbody>
      </table>
      </template>
      <template v-if="preview.manifest.logic">
        <div class="section-title">{{ t('plugins.itRunsCode') }}</div>
        <ul class="plain-list">
          <li v-for="m in moments(preview.manifest)" :key="m">{{ m }}</li>
        </ul>
        <p class="muted small">
          {{ t('plugins.theCodeRunsIn') }}
        </p>
      </template>
      <div v-if="preview.manifest.permissions?.length">
        <div class="section-title">{{ t('plugins.itAsksTo') }}</div>
        <ul class="plain-list">
          <li v-for="p in preview.manifest.permissions" :key="p">{{ describe(p, preview.limits) }} <code class="muted small">{{ p }}</code></li>
        </ul>
      </div>
      <details v-if="preview.sources && Object.keys(preview.sources).length" class="sources">
        <summary>{{ t('plugins.readItsCodeFiles', { count: Object.keys(preview.sources).length }) }}</summary>
        <div v-for="(text, name) in preview.sources" :key="name">
          <div class="file-name"><code>{{ name }}</code></div>
          <pre class="code">{{ text }}</pre>
        </div>
      </details>
      <div class="btn-row">
        <button class="btn btn-primary" :disabled="busy" @click="install">
          {{ preview.reinstall ? t('plugins.installAgain') : t('plugins.install') }}
        </button>
        <button class="btn btn-outline-secondary" @click="reset">{{ t('plugins.cancel') }}</button>
      </div>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">{{ t('plugins.installed') }}</div>
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead>
          <tr><th>{{ t('plugins.plugin') }}</th><th>{{ t('plugins.release') }}</th><th>{{ t('plugins.repository') }}</th><th>{{ t('plugins.objects') }}</th><th>{{ t('plugins.status') }}</th><th>{{ t('plugins.actions') }}</th></tr>
        </thead>
        <tbody>
          <template v-for="p in plugins" :key="p.id">
          <tr>
            <td>
              {{ p.name }}
              <div v-if="p.manifest.description" class="muted small">{{ p.manifest.description }}</div>
            </td>
            <td>{{ p.tag }} <div class="muted small"><code>{{ short(p.commit) }}</code></div></td>
            <td>
              <span v-if="p.builtIn" class="muted">{{ t('plugins.comesWithMissionflow') }}</span>
              <a v-else :href="p.repositoryUrl" target="_blank" rel="noopener">{{ label(p.repositoryUrl) }}</a>
            </td>
            <td>
              <template v-for="(name, n) in p.objects" :key="name">
                <router-link v-if="p.isActive && can('data')" :to="`/admin/objects/${name}`">{{ name }}</router-link>
                <span v-else class="muted">{{ name }}</span><span v-if="n < p.objects.length - 1">, </span>
              </template>
            </td>
            <td>
              <span v-if="!p.isActive" class="badge rounded-pill bg-body-secondary text-body-secondary">{{ t('plugins.removed') }}</span>
              <span v-else-if="p.enabled" class="badge rounded-pill bg-success-subtle text-success-emphasis">{{ t('plugins.on') }}</span>
              <span v-else class="badge rounded-pill bg-warning-subtle text-warning-emphasis">{{ t('plugins.off') }}</span>
            </td>
            <td class="right">
              <div class="btn-row end">
                <template v-if="p.manifest.logic">
                  <button class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'code')">{{ t('plugins.code') }}</button>
                  <button class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'log')">{{ t('plugins.log') }}</button>
                  <button v-if="p.isActive && p.manifest.screens?.length" class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'screens')">{{ t('plugins.screens') }}</button>
                  <button v-if="p.isActive && p.manifest.endpoints?.length" class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'endpoints')">{{ t('plugins.endpoints') }}</button>
                  <button v-if="p.isActive && p.manifest.connections?.length" class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'connections')">{{ t('plugins.connections') }}</button>
                </template>
                <template v-if="!can('plugins')" />
                <template v-else-if="p.isActive">
                  <button v-if="p.enabled" class="btn btn-outline-secondary" :disabled="busy" @click="setEnabled(p, false)">{{ t('plugins.turnOff') }}</button>
                  <button v-else class="btn btn-primary" :disabled="busy" @click="setEnabled(p, true)">{{ t('plugins.turnOn') }}</button>
                  <button v-if="!p.builtIn" class="btn btn-outline-secondary" :disabled="busy" @click="startRemove(p, 'hide')">{{ t('plugins.remove') }}</button>
                </template>
                <template v-else>
                  <button class="btn btn-outline-secondary" :disabled="busy" @click="installAgain(p)">{{ t('plugins.installAgain') }}</button>
                  <button class="btn btn-outline-danger" :disabled="busy" @click="startRemove(p, 'delete')">{{ t('plugins.delete') }}</button>
                </template>
              </div>
            </td>
          </tr>
          <tr v-if="opened?.id === p.id">
            <td colspan="6">
              <div v-if="opened.kind === 'code'" class="opened">
                <div v-for="m in moments(p.manifest)" :key="m" class="small">{{ m }}</div>
                <div v-for="(text, name) in openedSources" :key="name">
                  <div class="file-name"><code>{{ name }}</code></div>
                  <pre class="code">{{ text }}</pre>
                </div>
              </div>
              <div v-else-if="opened.kind === 'connections'" class="opened">
                <PluginConnections :plugin-id="p.pluginId" />
              </div>
              <div v-else-if="opened.kind === 'endpoints'" class="opened">
                <PluginEndpoints :plugin-id="p.pluginId" />
              </div>
              <div v-else-if="opened.kind === 'screens'" class="opened screens">
                <div v-for="s in openedScreens" :key="s.id">
                  <div class="section-title">{{ s.title }}</div>
                  <p v-if="s.audience !== 'everyone'" class="muted small">
                    {{ t('plugins.administratorsOnlyThePlugin') }}
                  </p>
                  <template v-else>
                    <p class="muted small">
                      {{ t('plugins.whoElseCanOpen') }}
                    </p>
                    <label v-for="pr in profiles" :key="pr.id" class="form-check">
                      <input class="form-check-input" type="checkbox" :value="pr.id" v-model="s.profiles" :disabled="!can('plugins')" />
                      {{ pr.name }}
                    </label>
                    <div v-if="can('plugins')" class="btn-row">
                      <button class="btn btn-primary" :disabled="busy" @click="saveScreen(p, s)">{{ t('plugins.save') }}</button>
                    </div>
                  </template>
                </div>
              </div>
              <div v-else class="opened">
                <div v-if="!openedLogs.length" class="muted">{{ t('plugins.nothingLoggedYetLines') }}</div>
                <table v-else class="table table-sm log">
                  <tbody>
                    <tr v-for="line in openedLogs" :key="line.id" :class="{ 'text-danger': line.level === 'error', 'text-warning-emphasis': line.level === 'warn' }">
                      <td class="nowrap muted small">{{ when(line.at) }}</td>
                      <td class="nowrap small"><code>{{ line.hook }}</code></td>
                      <td class="small">{{ line.message }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </td>
          </tr>
          <tr v-if="removing?.id === p.id">
            <td colspan="6">
              <div class="remove-panel">
                <div class="section-title">{{ t('plugins.remove2', { name: p.name }) }}</div>
                <label v-if="p.isActive" class="form-check">
                  <input class="form-check-input" type="radio" value="hide" v-model="removeHow" />
                  <T k="plugins.itsObjectsAreHidden"><template #bold><strong>{{ t('plugins.hideIt') }}</strong></template></T>
                </label>
                <label class="form-check">
                  <input class="form-check-input" type="radio" value="delete" v-model="removeHow" />
                  <T k="plugins.itsObjectsAndEvery" :args="{ count: p.objects.length }"><template #bold><strong>{{ t('plugins.deleteIt') }}</strong></template></T>
                </label>
                <div v-if="removeHow === 'delete'" class="field confirm-field">
                  <label for="plugin-type-to-confirm"><T k="plugins.typeToConfirm"><template #code><code>{{ p.pluginId }}</code></template></T></label>
                  <input id="plugin-type-to-confirm" class="form-control" v-model="confirmText" autocomplete="off" />
                </div>
                <div class="btn-row">
                  <button
                    v-if="removeHow === 'delete'"
                    class="btn btn-danger"
                    :disabled="busy || confirmText !== p.pluginId"
                    @click="remove"
                  >{{ t('plugins.deleteForGood') }}</button>
                  <button v-else class="btn btn-primary" :disabled="busy" @click="remove">{{ t('plugins.hideIt2') }}</button>
                  <button class="btn btn-outline-secondary" @click="removing = null">{{ t('plugins.cancel') }}</button>
                </div>
              </div>
            </td>
          </tr>
          </template>
          <tr v-if="!plugins.length">
            <td colspan="6" class="muted">{{ t('plugins.noPluginsYet') }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
</template>

<style scoped>
.release-select { width: auto; }
.preview { margin-top: 20px; padding-top: 16px; border-top: 1px solid var(--bs-border-color); }
.remove-panel { padding: 8px 4px; display: grid; gap: 10px; }
.plain-list { margin: 0 0 12px; padding-left: 20px; }
.sources { margin: 12px 0; }
.sources summary { cursor: pointer; font-weight: 600; }
.file-name { margin-top: 10px; }
pre.code { max-height: 320px; overflow: auto; background: var(--bs-tertiary-bg); border: 1px solid var(--bs-border-color);
  border-radius: 6px; padding: 10px; font-size: 12.5px; white-space: pre; margin: 4px 0 0; }
.opened { padding: 8px 4px; }
.log td { border: 0; padding: 2px 8px; }
.nowrap { white-space: nowrap; width: 1%; }
.confirm-field { max-width: 320px; }
.btn-row.end { justify-content: flex-end; }
.preview .table { margin-bottom: 16px; }
.span-2 { grid-column: span 2; }
@media (max-width: 820px) { .span-2 { grid-column: auto; } }
</style>
