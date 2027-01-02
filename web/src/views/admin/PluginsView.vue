<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import PluginConnections from './PluginConnections.vue'
import FileStoreSettings from '../../components/admin/FileStoreSettings.vue'
import PluginCatalog, { type CatalogEntry } from './PluginCatalog.vue'
import PluginAccess from './PluginAccess.vue'
import PluginEndpoints from './PluginEndpoints.vue'
import PluginPages from './PluginPages.vue'
import PluginPreview from './PluginPreview.vue'
import PluginSignIn from './PluginSignIn.vue'
import PluginProblems from './PluginProblems.vue'
import { moments, type Manifest, type Preview, type Screen, type Update } from './plugins'
import { docs } from '../../help'
import { can, refreshObjects } from '../../session'
import T from '../../components/T.vue'
import { heard, t } from '../../i18n'
import { showMoment } from '../../zone'

interface ScreenAccess extends Screen { profiles: string[] | null }

interface Profile { id: string; name: string }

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
  [plugins.value, updates.value] = await Promise.all([api.get<Installed[]>('/admin/plugins'), api.get<Update[]>('/admin/plugin-updates')])
}

// Newer releases, from the daily check; asking again is a button.
const updates = ref<Update[]>([])
const updateOf = (p: Installed) => updates.value.find((u) => p.isActive && u.pluginId === p.pluginId)
const checkedAt = computed(() => updates.value.map((u) => u.checkedAt).sort()[0])
// Plugins with a new release, said at the top of the list so it isn't missed.
const ready = computed(() => plugins.value.filter((p) => updateOf(p)?.tag))
const installable = (p: Installed) => { const u = updateOf(p); return !!u?.commit && !u.problem && !u.problems.length }

async function checkUpdates() {
  const found = await step(() => api.post<Update[]>('/admin/plugins/check-updates', {}))
  if (!found) return
  updates.value = found
  updating.value = null
  if (!found.some((u) => u.tag || u.problem)) notice.value = t('pluginUpdate.everyPluginIsUp')
}

// The update someone is looking at, read from its repository again.
const updating = ref<Preview | null>(null)
async function openUpdate(u: Update) {
  updating.value = (await step(() =>
    api.post<Preview>('/admin/plugins/preview', { repository: u.repository, tag: u.tag, commit: u.commit }))) ?? null
}

// A conflict dealt with: what is left is worked out again.
async function solved(said: string) {
  await step(load)
  if (preview.value) await check(preview.value.commit)
  notice.value = said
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

async function install(p: Preview, deleteIn: string[]) {
  const installed = await step(() =>
    api.post<Installed>('/admin/plugins/install', { repository: p.repository, tag: p.tag, commit: p.commit, token: token.value, deleteIn }))
  if (!installed) return
  reset()
  updating.value = null
  notice.value = p.update
    ? t('pluginUpdate.updatedTo', { name: installed.name, tag: installed.tag })
    : t('plugins.installedItsObjectsAre', { name: installed.name, version: installed.version })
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
    ? t('plugins.turnedOn', { name: p.name, Connections: needsKeys ? t('plugins.saveItsKeysUnder') : '' })
    : t('plugins.turnedOffItsRecords', { name: p.name })
  await load()
}

function installAgain(p: Installed) {
  reset()
  repository.value = p.repositoryUrl
  findReleases()
}

// An installed plugin's code, log, screens, endpoints, pages, connections or
// deleting, opened below its row.
type Panel = 'code' | 'log' | 'screens' | 'endpoints' | 'pages' | 'connections' | 'access'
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
  if (kind === 'connections' || kind === 'endpoints' || kind === 'pages' || kind === 'access') {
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

const when = showMoment

const short = (commit: string) => commit.slice(0, 7)
const label = (url: string) => url.replace(/^https:\/\//, '')

onMounted(load)
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('nav.group.plugins') }}</h1>
      <div class="sub">{{ t('plugins.objectsAndCodeOther') }}</div>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="notice" class="alert alert-success">{{ notice }}</div>

  <div class="card"><div class="card-body">
    <div class="section-title">{{ t('fileStore.heading') }}</div>
    <FileStoreSettings />
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">{{ t('plugins.installed') }}</div>
    <div v-if="can('plugins') && plugins.some((p) => p.isActive && !p.builtIn)" class="btn-row updates">
      <button class="btn btn-outline-secondary" :disabled="busy" @click="checkUpdates">{{ t('pluginUpdate.checkForUpdates') }}</button>
      <span v-if="checkedAt" class="muted small">{{ t('pluginUpdate.lastChecked', { when: when(checkedAt) }) }}</span>
    </div>
    <div v-if="ready.length" class="alert alert-info updates-ready" role="status">
      <strong>{{ t('pluginUpdate.updatesReady', { count: ready.length }) }}</strong>
      <ul>
        <li v-for="p in ready" :key="p.id">
          {{ t('pluginUpdate.fromTo', { name: p.name, from: p.tag, to: updateOf(p)!.tag! }) }}
          <button v-if="can('plugins') && installable(p)" class="btn btn-primary btn-sm" :disabled="busy" @click="openUpdate(updateOf(p)!)">{{ t('pluginUpdate.update') }}</button>
          <span v-else-if="can('plugins')" class="muted small">{{ t('pluginUpdate.seeBelow') }}</span>
        </li>
      </ul>
    </div>
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead>
          <tr><th>{{ t('common.plugin') }}</th><th>{{ t('plugins.release') }}</th><th>{{ t('plugins.repository') }}</th><th>{{ t('nav.group.objects') }}</th><th>{{ t('common.status') }}</th><th>{{ t('common.actions') }}</th></tr>
        </thead>
        <tbody>
          <template v-for="p in plugins" :key="p.id">
          <tr>
            <td>
              {{ p.name }}
              <div v-if="p.manifest.description" class="muted small">{{ p.manifest.description }}</div>
            </td>
            <td>
              {{ p.tag }} <div class="muted small"><code>{{ short(p.commit) }}</code></div>
              <span v-if="updateOf(p)?.tag" class="badge rounded-pill bg-info-subtle text-info-emphasis">{{ t('pluginUpdate.isAvailable', { tag: updateOf(p)!.tag! }) }}</span>
            </td>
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
              <span v-else-if="p.enabled" class="badge rounded-pill bg-success-subtle text-success-emphasis">{{ t('common.on') }}</span>
              <span v-else class="badge rounded-pill bg-warning-subtle text-warning-emphasis">{{ t('common.off') }}</span>
            </td>
            <td class="right">
              <div class="btn-row end">
                <template v-if="p.manifest.logic">
                  <button class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'code')">{{ t('plugins.code') }}</button>
                  <button class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'log')">{{ t('plugins.log') }}</button>
                  <button v-if="p.isActive && p.manifest.screens?.length" class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'screens')">{{ t('plugins.screens') }}</button>
                  <button v-if="p.isActive && p.manifest.endpoints?.length" class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'endpoints')">{{ t('plugins.endpoints') }}</button>
                  <button v-if="p.isActive && p.manifest.pages?.length" class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'pages')">{{ t('plugins.pages') }}</button>
                  <button v-if="p.isActive" class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'access')">{{ t('common.access') }}</button>
                </template>
                <button v-if="p.isActive && p.manifest.connections?.length" class="btn btn-outline-secondary" :disabled="busy" @click="open(p, 'connections')">{{ t('plugins.connections') }}</button>
                <template v-if="!can('plugins')" />
                <template v-else-if="p.isActive">
                  <button v-if="installable(p)" class="btn btn-primary" :disabled="busy" @click="openUpdate(updateOf(p)!)">{{ t('pluginUpdate.update') }}</button>
                  <button v-if="p.enabled" class="btn btn-outline-secondary" :disabled="busy" @click="setEnabled(p, false)">{{ t('common.turnOff') }}</button>
                  <button v-else class="btn btn-primary" :disabled="busy" @click="setEnabled(p, true)">{{ t('common.turnOn') }}</button>
                  <button v-if="!p.builtIn" class="btn btn-outline-secondary" :disabled="busy" @click="startRemove(p, 'hide')">{{ t('common.remove') }}</button>
                </template>
                <template v-else>
                  <button class="btn btn-outline-secondary" :disabled="busy" @click="installAgain(p)">{{ t('plugins.installAgain') }}</button>
                  <button class="btn btn-outline-danger" :disabled="busy" @click="startRemove(p, 'delete')">{{ t('common.delete') }}</button>
                </template>
              </div>
            </td>
          </tr>
          <tr v-if="updateOf(p)?.problem || updateOf(p)?.problems.length">
            <td colspan="6">
              <div class="alert alert-warning update-problem">
                <template v-if="updateOf(p)!.problem">
                  {{ updateOf(p)!.tag ? t('pluginUpdate.isOutBut', { tag: updateOf(p)!.tag!, problem: heard(updateOf(p)!.problem!) }) : t('pluginUpdate.couldntCheck', { problem: heard(updateOf(p)!.problem!) }) }}
                </template>
                <template v-else>
                  <p>{{ t('pluginUpdate.cantBeInstalledUntil', { tag: updateOf(p)!.tag! }) }}</p>
                  <PluginProblems :problems="updateOf(p)!.problems" @solved="solved" />
                </template>
              </div>
            </td>
          </tr>
          <tr v-if="updating && updating.manifest.id === p.pluginId">
            <td colspan="6"><PluginPreview class="opened" :preview="updating" :busy="busy" @install="(deleteIn) => install(updating!, deleteIn)" @cancel="updating = null" @solved="solved" /></td>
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
                <PluginSignIn v-if="p.manifest.signIn" class="mt-3" :plugin-id="p.pluginId" />
              </div>
              <div v-else-if="opened.kind === 'endpoints'" class="opened">
                <PluginEndpoints :plugin-id="p.pluginId" />
              </div>
              <div v-else-if="opened.kind === 'pages'" class="opened">
                <PluginPages :plugin-id="p.pluginId" />
              </div>
              <div v-else-if="opened.kind === 'access'" class="opened">
                <PluginAccess :plugin-id="p.pluginId" :name="p.name" :manifest="p.manifest" />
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
                      <button class="btn btn-primary" :disabled="busy" @click="saveScreen(p, s)">{{ t('common.save') }}</button>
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
                <div class="section-title">{{ t('common.removeOf', { name: p.name }) }}</div>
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
                  >{{ t('common.deleteForGood') }}</button>
                  <button v-else class="btn btn-primary" :disabled="busy" @click="remove">{{ t('common.hideIt') }}</button>
                  <button class="btn btn-outline-secondary" @click="removing = null">{{ t('common.cancel') }}</button>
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
        <button class="btn btn-outline-secondary" :disabled="busy" @click="check()">{{ t('common.checkWhatItAdds') }}</button>
      </template>
    </div>

    <PluginPreview v-if="preview" class="preview" :preview="preview" :busy="busy" @install="(deleteIn) => install(preview!, deleteIn)" @cancel="reset" @solved="solved" />
  </div></div>
</template>

<style scoped>
/* What opens under a row keeps to the width of the screen, while the table
   itself scrolls sideways on a phone. */
.table-wrap { container-type: inline-size; }
td[colspan] > * { position: sticky; left: 10px; max-width: calc(100cqw - 20px); }
.release-select { width: auto; }
.preview { margin-top: 20px; padding-top: 16px; border-top: 1px solid var(--bs-border-color); }
.remove-panel { padding: 8px 4px; display: grid; gap: 10px; }
.file-name { margin-top: 10px; }
pre.code { max-height: 320px; overflow: auto; background: var(--bs-tertiary-bg); border: 1px solid var(--bs-border-color);
  border-radius: 6px; padding: 10px; font-size: 12.5px; white-space: pre; margin: 4px 0 0; }
.opened { padding: 8px 4px; }
.updates { align-items: center; margin-bottom: 12px; }
.update-problem { margin: 0; }
.updates-ready ul { margin: 6px 0 0; padding-left: 18px; }
.updates-ready li { display: flex; gap: 8px; align-items: center; margin-top: 4px; }
.log td { border: 0; padding: 2px 8px; }
.nowrap { white-space: nowrap; width: 1%; }
.confirm-field { max-width: 320px; }
.btn-row.end { justify-content: flex-end; }
.span-2 { grid-column: span 2; }
@media (max-width: 820px) { .span-2 { grid-column: auto; } }
</style>
