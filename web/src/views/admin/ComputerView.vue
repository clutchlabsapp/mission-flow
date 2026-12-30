<script setup lang="ts">
import { attempt } from '../../attempt'
/**
 * Setup › This computer, in the desktop app: daily backups and restoring
 * one, a copy of the encryption key, and new versions.
 */
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import { checkForUpdate, desktop } from '../../desktop'
import { session } from '../../session'
import HelpTip from '../../components/HelpTip.vue'
import T from '../../components/T.vue'
import { t } from '../../i18n'
import { showMoment } from '../../zone'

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
  await attempt(error, async () => {
    ;[backups.value, update.value] = await Promise.all([
      api.get<Backups>('/desktop/backups'),
      api.get<Update>('/desktop/update'),
    ])
  })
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
  notice.value = t('computer.backedUp')
})
const restore = () => run('restore', async () => {
  if (!window.confirm(t('computer.restoringReplacesEverythingIn'))) return
  const { restarting } = await api.post<{ restarting: boolean }>('/desktop/restore')
  if (restarting) notice.value = t('computer.missionflowIsRestartingWith')
})
const saveKey = () => run('key', async () => {
  const { saved } = await api.post<{ saved: string }>('/desktop/key')
  if (saved) notice.value = t('computer.keySavedTo', { saved })
})
const checkNow = () => run('check', async () => {
  update.value = await api.post<Update>('/desktop/update/check')
  checkForUpdate()
  if (!update.value.available) notice.value = t('computer.isTheNewestVersion', { current: update.value.current })
})
const install = () => run('update', async () => {
  if (!window.confirm(t('computer.installMissionflowMissionflowBacks', { version: update.value?.latest?.version ?? '' }))) return
  await api.post('/desktop/update')
  notice.value = t('computer.installingTheNewVersion')
})

function when(value: string | null) {
  return value ? showMoment(value) : t('computer.never')
}
function size(bytes: number) {
  return bytes < 1 << 20 ? t('common.kilobytes', { bytes: Math.max(1, Math.round(bytes / 1024)) }) : t('common.megabytes', { toFixed: (bytes / (1 << 20)).toFixed(1) })
}
</script>

<template>
  <div class="page-header"><h1>{{ t('nav.admin.computer') }}</h1></div>
  <div v-if="desktop.restoreError" class="alert alert-warning" role="alert">{{ desktop.restoreError }}</div>
  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <div v-if="notice" class="alert alert-success" role="status">{{ notice }}</div>
  <div v-if="!backups || !update" class="muted">{{ t('common.loading') }}</div>

  <template v-else>
    <section class="card mb-3"><div class="card-body">
      <h2 class="h5">{{ t('computer.backups') }}</h2>
      <p v-if="!backups.folder" class="muted">
        {{ t('computer.noBackupFolderYet', { keep: backups.keep }) }}
      </p>
      <template v-else>
        <p>
          <T k="computer.backingUpEveryDay" :args="{ keep: backups.keep, lastBackup: when(backups.lastBackup) }"><template #code><code>{{ backups.folder }}</code></template></T>
        </p>
        <div v-if="backups.lastBackupError" class="alert alert-warning">{{ t('computer.theLastBackupFailed', { lastBackupError: backups.lastBackupError }) }}</div>
      </template>
      <div class="d-flex flex-wrap gap-2 mb-3">
        <button type="button" class="btn btn-outline-secondary" :disabled="!!busy" @click="chooseFolder">
          {{ backups.folder ? t('computer.changeFolder') : t('common.chooseAFolder') }}
        </button>
        <button v-if="backups.folder" type="button" class="btn btn-outline-secondary" :disabled="!!busy" @click="backUpNow">
          {{ busy === 'backup' ? t('computer.backingUp') : t('computer.backUpNow') }}
        </button>
        <button type="button" class="btn btn-outline-danger" :disabled="!!busy" @click="restore">{{ t('computer.restoreABackup') }}</button>
      </div>
      <div v-if="backups.backups.length" class="table-wrap">
        <table class="table table-sm stack">
          <thead><tr><th>{{ t('computer.backup') }}</th><th>{{ t('computer.taken') }}</th><th>{{ t('common.size') }}</th></tr></thead>
          <tbody>
            <tr v-for="b in backups.backups.slice(0, 10)" :key="b.name">
              <td :data-label="t('computer.backup')">{{ b.name }}</td>
              <td :data-label="t('computer.taken')">{{ when(b.taken) }}</td>
              <td :data-label="t('common.size')">{{ size(b.size) }}</td>
            </tr>
          </tbody>
        </table>
        <p v-if="backups.backups.length > 10" class="muted">{{ t('computer.andOlder', { backups: backups.backups.length - 10 }) }}</p>
      </div>
    </div></section>

    <!-- The key opens every encrypted field in a backup. -->
    <section v-if="session.user?.isAdmin" class="card mb-3"><div class="card-body">
      <h2 class="h5">
        {{ t('computer.encryptionKey') }}
        <HelpTip :text="t('computer.encryptedFieldsSavedEmail')" />
      </h2>
      <p>
        <T k="computer.theKeyIsKept"><template #code><code>{{ backups.keyFile }}</code></template></T>
      </p>
      <button type="button" class="btn btn-outline-secondary" :disabled="!!busy" @click="saveKey">{{ t('computer.saveACopyOf') }}</button>
    </div></section>

    <section class="card mb-3"><div class="card-body">
      <h2 class="h5">{{ t('computer.updates') }}</h2>
      <p>
        {{ t('computer.thisIsVersion', { current: update.current }) }}
        <template v-if="update.available && update.latest">
          <T k="computer.versionIsAvailable"><template #bold><strong>{{ update.latest.version }}</strong></template><template #link><a :href="update.latest.page" target="_blank" rel="noopener">{{ t('computer.whatsNew') }}</a></template></T>
        </template>
        <template v-else>{{ t('computer.missionflowChecksForNew', { lastCheck: when(update.lastCheck) }) }}</template>
      </p>
      <div class="d-flex flex-wrap gap-2">
        <button v-if="update.available" type="button" class="btn btn-primary" :disabled="!!busy" @click="install">
          {{ busy === 'update' ? t('computer.downloading') : t('common.updateTo', { version: update.latest?.version ?? '' }) }}
        </button>
        <button type="button" class="btn btn-outline-secondary" :disabled="!!busy" @click="checkNow">
          {{ busy === 'check' ? t('common.checking') : t('computer.checkNow') }}
        </button>
      </div>
    </div></section>

    <p class="muted"><T k="computer.missionflowsDataIsIn"><template #code><code>{{ backups.dataFolder }}</code></template></T></p>
  </template>
</template>
