<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { docs } from '../../help'
import { refreshObjects } from '../../session'

interface Manifest {
  id: string
  name: string
  version: string
  description?: string
  author?: string
  homepage?: string
  permissions?: string[]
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
}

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

async function check() {
  preview.value = (await step(() =>
    api.post<Preview>('/admin/plugins/preview', { repository: repository.value, tag: tag.value, token: token.value }))) ?? null
}

async function install() {
  const p = preview.value
  if (!p) return
  const installed = await step(() =>
    api.post<Installed>('/admin/plugins/install', { repository: p.repository, tag: p.tag, commit: p.commit, token: token.value }))
  if (!installed) return
  reset()
  notice.value = `Installed ${installed.name} ${installed.version}. Its objects are in the Object Manager and the navigation.`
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
    ? `Deleted ${p.name}, its objects and ${result.records} ${result.records === 1 ? 'record' : 'records'}.`
    : `Removed ${p.name}. Its objects are hidden and their records kept.`
  await Promise.all([load(), refreshObjects()])
}

function installAgain(p: Installed) {
  reset()
  repository.value = p.repositoryUrl
  findReleases()
}

const short = (commit: string) => commit.slice(0, 7)
const label = (url: string) => url.replace(/^https:\/\//, '')

onMounted(load)
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Plugins</h1>
      <div class="sub">Objects other people have published in git repositories, installed by their address</div>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="notice" class="alert alert-success">{{ notice }}</div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      Install a plugin
      <HelpTip :text="`A plugin is a git repository with a mission-flow-plugin.json file. [How plugins work](${docs.plugins})`" label="Help for plugins" />
    </div>
    <div class="grid cols-3">
      <div class="field span-2">
        <label>Repository address <span class="req">*</span></label>
        <input class="form-control" v-model="repository" placeholder="github.com/owner/repository" @keydown.enter="findReleases" />
      </div>
      <div class="field">
        <label>
          Access token
          <HelpTip text="Only for a private repository: a token that can read it. It is used for this install and not saved." label="Help for Access token" />
        </label>
        <input class="form-control" v-model="token" type="password" autocomplete="off" placeholder="Public repositories need none" />
      </div>
    </div>
    <div class="btn-row">
      <button class="btn btn-primary" :disabled="!repository || busy" @click="findReleases">Find releases</button>
      <template v-if="releases.length">
        <select class="form-select release-select" v-model="tag" aria-label="Release" @change="preview = null">
          <option v-for="r in releases" :key="r" :value="r">{{ r }}</option>
        </select>
        <button class="btn btn-outline-secondary" :disabled="busy" @click="check">Check what it adds</button>
      </template>
    </div>

    <div v-if="preview" class="preview">
      <h2 class="h5">{{ preview.manifest.name }} <span class="muted">{{ preview.manifest.version }}</span></h2>
      <p v-if="preview.manifest.description">{{ preview.manifest.description }}</p>
      <div class="muted small">
        <span v-if="preview.manifest.author">By {{ preview.manifest.author }} · </span>
        <a v-if="preview.manifest.homepage" :href="preview.manifest.homepage" target="_blank" rel="noopener">Homepage</a>
        <span v-if="preview.manifest.homepage"> · </span>
        {{ label(preview.repository) }} at {{ preview.tag }}, commit <code>{{ short(preview.commit) }}</code>
      </div>

      <div class="alert alert-warning small">
        Install plugins only from people you trust. Mission Flow pins this exact commit, so later changes to the
        repository reach you only when you install again.
      </div>

      <div class="section-title">It adds {{ preview.objects.length }} {{ preview.objects.length === 1 ? 'object' : 'objects' }}</div>
      <table class="table align-middle">
        <thead><tr><th>Object</th><th>API name</th><th>Fields</th><th></th></tr></thead>
        <tbody>
          <tr v-for="o in preview.objects" :key="o.apiName">
            <td>{{ o.label }}</td>
            <td><code>{{ o.apiName }}</code></td>
            <td>{{ o.fieldCount }}</td>
            <td class="muted small">{{ o.restored ? 'Comes back with its records' : 'New' }}</td>
          </tr>
        </tbody>
      </table>
      <div v-if="preview.manifest.permissions?.length" class="small">
        It asks for: <code v-for="p in preview.manifest.permissions" :key="p" class="permission">{{ p }}</code>
      </div>
      <div class="btn-row">
        <button class="btn btn-primary" :disabled="busy" @click="install">
          {{ preview.reinstall ? 'Install again' : 'Install' }}
        </button>
        <button class="btn btn-outline-secondary" @click="reset">Cancel</button>
      </div>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">Installed</div>
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead>
          <tr><th>Plugin</th><th>Release</th><th>Repository</th><th>Objects</th><th>Status</th><th></th></tr>
        </thead>
        <tbody>
          <template v-for="p in plugins" :key="p.id">
          <tr>
            <td>
              {{ p.name }}
              <div v-if="p.manifest.description" class="muted small">{{ p.manifest.description }}</div>
            </td>
            <td>{{ p.tag }} <div class="muted small"><code>{{ short(p.commit) }}</code></div></td>
            <td><a :href="p.repositoryUrl" target="_blank" rel="noopener">{{ label(p.repositoryUrl) }}</a></td>
            <td>
              <template v-for="(name, n) in p.objects" :key="name">
                <router-link v-if="p.isActive" :to="`/admin/objects/${name}`">{{ name }}</router-link>
                <span v-else class="muted">{{ name }}</span><span v-if="n < p.objects.length - 1">, </span>
              </template>
            </td>
            <td>
              <span v-if="p.isActive" class="badge rounded-pill bg-success-subtle text-success-emphasis">Installed</span>
              <span v-else class="badge rounded-pill bg-body-secondary text-body-secondary">Removed</span>
            </td>
            <td class="right">
              <div class="btn-row end">
                <button v-if="p.isActive" class="btn btn-outline-secondary" :disabled="busy" @click="startRemove(p, 'hide')">Remove</button>
                <template v-else>
                  <button class="btn btn-outline-secondary" :disabled="busy" @click="installAgain(p)">Install again</button>
                  <button class="btn btn-outline-danger" :disabled="busy" @click="startRemove(p, 'delete')">Delete</button>
                </template>
              </div>
            </td>
          </tr>
          <tr v-if="removing?.id === p.id">
            <td colspan="6">
              <div class="remove-panel">
                <div class="section-title">Remove {{ p.name }}</div>
                <label v-if="p.isActive" class="form-check">
                  <input class="form-check-input" type="radio" value="hide" v-model="removeHow" />
                  <strong>Hide it.</strong> Its objects are hidden and their records kept. Installing it again brings them back.
                </label>
                <label class="form-check">
                  <input class="form-check-input" type="radio" value="delete" v-model="removeHow" />
                  <strong>Delete it.</strong> Its {{ p.objects.length }} {{ p.objects.length === 1 ? 'object' : 'objects' }}
                  and every record in them are deleted for good, with their files, comments and history. This cannot be undone.
                </label>
                <div v-if="removeHow === 'delete'" class="field confirm-field">
                  <label>Type <code>{{ p.pluginId }}</code> to confirm</label>
                  <input class="form-control" v-model="confirmText" autocomplete="off" />
                </div>
                <div class="btn-row">
                  <button
                    v-if="removeHow === 'delete'"
                    class="btn btn-danger"
                    :disabled="busy || confirmText !== p.pluginId"
                    @click="remove"
                  >Delete for good</button>
                  <button v-else class="btn btn-primary" :disabled="busy" @click="remove">Hide it</button>
                  <button class="btn btn-outline-secondary" @click="removing = null">Cancel</button>
                </div>
              </div>
            </td>
          </tr>
          </template>
          <tr v-if="!plugins.length">
            <td colspan="6" class="muted">No plugins yet.</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
</template>

<style scoped>
.release-select { width: auto; }
.preview { margin-top: 20px; padding-top: 16px; border-top: 1px solid var(--bs-border-color); }
.permission { margin-right: 6px; }
.remove-panel { padding: 8px 4px; display: grid; gap: 10px; }
.confirm-field { max-width: 320px; }
.btn-row.end { justify-content: flex-end; }
.preview .table { margin-bottom: 16px; }
.span-2 { grid-column: span 2; }
@media (max-width: 820px) { .span-2 { grid-column: auto; } }
</style>
