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

async function remove(p: Installed) {
  if (!confirm(`Remove ${p.name}? Its ${p.objects.length} objects are hidden, and their records kept. Installing it again brings them back.`)) return
  await step(() => api.del(`/admin/plugins/${p.pluginId}`))
  if (error.value) return
  notice.value = `Removed ${p.name}.`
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
          <tr v-for="p in plugins" :key="p.id">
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
              <button v-if="p.isActive" class="btn btn-outline-secondary" :disabled="busy" @click="remove(p)">Remove</button>
              <button v-else class="btn btn-outline-secondary" :disabled="busy" @click="installAgain(p)">Install again</button>
            </td>
          </tr>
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
.preview .table { margin-bottom: 16px; }
.span-2 { grid-column: span 2; }
@media (max-width: 820px) { .span-2 { grid-column: auto; } }
</style>
