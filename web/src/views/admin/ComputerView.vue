<script setup lang="ts">
/**
 * Setup › This computer, in the desktop app: daily backups and restoring
 * one, a copy of the encryption key, and new versions.
 */
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import { checkForUpdate, desktop } from '../../desktop'
import { session } from '../../session'
import HelpTip from '../../components/HelpTip.vue'

interface Backup { name: string; path: string; size: number; taken: string }
interface Backups {
  folder: string
  lastBackup: string | null
  lastBackupError?: string
  backups: Backup[]
  keep: number
  dataFolder: string
  keyFile: string
}
interface Release { version: string; page: string; published: string }
interface Update { current: string; latest: Release | null; available: boolean; lastCheck: string | null }

const backups = ref<Backups | null>(null)
const update = ref<Update | null>(null)
const error = ref('')
const notice = ref('')
const busy = ref('')

async function load() {
  try {
    ;[backups.value, update.value] = await Promise.all([
      api.get<Backups>('/desktop/backups'),
      api.get<Update>('/desktop/update'),
    ])
  } catch (e) {
    error.value = (e as Error).message
  }
}
onMounted(load)

/** Runs one action at a time, showing what it's doing and any failure. */
async function run(label: string, action: () => Promise<void>) {
  error.value = ''
  notice.value = ''
  busy.value = label
  try {
    await action()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = ''
  }
}

const chooseFolder = () => run('folder', async () => {
  backups.value = await api.post<Backups>('/desktop/backups/folder')
})
const backUpNow = () => run('backup', async () => {
  backups.value = await api.post<Backups>('/desktop/backups')
  notice.value = 'Backed up.'
})
const restore = () => run('restore', async () => {
  if (!window.confirm('Restoring replaces everything in MissionFlow with what was in the backup you choose. '
    + 'Anything added since that backup is lost. MissionFlow restarts to do it. Continue?')) return
  const { restarting } = await api.post<{ restarting: boolean }>('/desktop/restore')
  if (restarting) notice.value = 'MissionFlow is restarting with the backup…'
})
const saveKey = () => run('key', async () => {
  const { saved } = await api.post<{ saved: string }>('/desktop/key')
  if (saved) notice.value = `Key saved to ${saved}.`
})
const checkNow = () => run('check', async () => {
  update.value = await api.post<Update>('/desktop/update/check')
  checkForUpdate()
  if (!update.value.available) notice.value = `${update.value.current} is the newest version.`
})
const install = () => run('update', async () => {
  if (!window.confirm(`Install MissionFlow ${update.value?.latest?.version}? MissionFlow backs up first, `
    + 'then closes and opens again on the new version.')) return
  await api.post('/desktop/update')
  notice.value = 'Installing the new version. MissionFlow will close and open again…'
})

function when(value: string | null) {
  return value ? new Date(value).toLocaleString() : 'never'
}
function size(bytes: number) {
  return bytes < 1 << 20 ? `${Math.max(1, Math.round(bytes / 1024))} KB` : `${(bytes / (1 << 20)).toFixed(1)} MB`
}
</script>

<template>
  <div class="page-header"><h1>This computer</h1></div>
  <div v-if="desktop.restoreError" class="alert alert-warning" role="alert">{{ desktop.restoreError }}</div>
  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <div v-if="notice" class="alert alert-success" role="status">{{ notice }}</div>
  <div v-if="!backups || !update" class="muted">Loading…</div>

  <template v-else>
    <section class="card mb-3"><div class="card-body">
      <h2 class="h5">Backups</h2>
      <p v-if="!backups.folder" class="muted">
        No backup folder yet. Choose one, such as a USB drive or a OneDrive or Dropbox folder, and MissionFlow
        saves a backup there every day while it's open, keeping the last {{ backups.keep }}.
      </p>
      <template v-else>
        <p>
          Backing up every day to <code>{{ backups.folder }}</code>, keeping the last {{ backups.keep }}.
          Last backup: {{ when(backups.lastBackup) }}.
        </p>
        <div v-if="backups.lastBackupError" class="alert alert-warning">The last backup failed: {{ backups.lastBackupError }}</div>
      </template>
      <div class="d-flex flex-wrap gap-2 mb-3">
        <button type="button" class="btn btn-outline-secondary" :disabled="!!busy" @click="chooseFolder">
          {{ backups.folder ? 'Change folder…' : 'Choose a folder…' }}
        </button>
        <button v-if="backups.folder" type="button" class="btn btn-outline-secondary" :disabled="!!busy" @click="backUpNow">
          {{ busy === 'backup' ? 'Backing up…' : 'Back up now' }}
        </button>
        <button type="button" class="btn btn-outline-danger" :disabled="!!busy" @click="restore">Restore a backup…</button>
      </div>
      <div v-if="backups.backups.length" class="table-wrap">
        <table class="table table-sm stack">
          <thead><tr><th>Backup</th><th>Taken</th><th>Size</th></tr></thead>
          <tbody>
            <tr v-for="b in backups.backups.slice(0, 10)" :key="b.name">
              <td data-label="Backup">{{ b.name }}</td>
              <td data-label="Taken">{{ when(b.taken) }}</td>
              <td data-label="Size">{{ size(b.size) }}</td>
            </tr>
          </tbody>
        </table>
        <p v-if="backups.backups.length > 10" class="muted">And {{ backups.backups.length - 10 }} older.</p>
      </div>
    </div></section>

    <!-- The key opens every encrypted field in a backup. -->
    <section v-if="session.user?.isAdmin" class="card mb-3"><div class="card-body">
      <h2 class="h5">
        Encryption key
        <HelpTip text="Encrypted fields, saved email passwords and two-step sign-in are locked with this key. Backups don't include it, so a stolen backup can't reveal them." />
      </h2>
      <p>
        The key is kept in <code>{{ backups.keyFile }}</code>. Without it, a backup can't be fully read, so keep
        a copy somewhere other than your backups, such as a password manager.
      </p>
      <button type="button" class="btn btn-outline-secondary" :disabled="!!busy" @click="saveKey">Save a copy of the key…</button>
    </div></section>

    <section class="card mb-3"><div class="card-body">
      <h2 class="h5">Updates</h2>
      <p>
        This is version {{ update.current }}.
        <template v-if="update.available && update.latest">
          Version <strong>{{ update.latest.version }}</strong> is available.
          <a :href="update.latest.page" target="_blank" rel="noopener">What's new</a>
        </template>
        <template v-else>MissionFlow checks for new versions once a day. Last checked: {{ when(update.lastCheck) }}.</template>
      </p>
      <div class="d-flex flex-wrap gap-2">
        <button v-if="update.available" type="button" class="btn btn-primary" :disabled="!!busy" @click="install">
          {{ busy === 'update' ? 'Downloading…' : `Update to ${update.latest?.version}` }}
        </button>
        <button type="button" class="btn btn-outline-secondary" :disabled="!!busy" @click="checkNow">
          {{ busy === 'check' ? 'Checking…' : 'Check now' }}
        </button>
      </div>
    </div></section>

    <p class="muted">MissionFlow's data is in <code>{{ backups.dataFolder }}</code>.</p>
  </template>
</template>
