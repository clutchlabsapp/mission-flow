<script setup lang="ts">
// Where records' files are kept: the database, or a store a plugin
// reaches. Only the database is offered until a storage plugin is
// installed.
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import { t } from '../../i18n'
import { can } from '../../session'
import { showMoment } from '../../zone'

interface Option { id: string; name: string; ready: boolean }
interface FileStore {
  store: string
  encrypt: boolean
  options: Option[]
  canEncrypt: boolean
  outage: { store: string; since: string; problem: string } | null
  waiting: Record<string, number>
}

// Choosing the store hands every file to a plugin, so it takes the Plugins
// and payments type. Others who run the server only see it.
const editable = computed(() => can('plugins'))
const data = ref<FileStore | null>(null)
const chosen = ref('')
const encrypt = ref(false)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

function show(value: FileStore) {
  data.value = value
  chosen.value = value.store
  encrypt.value = value.encrypt
}

onMounted(async () => {
  try {
    show(await api.get<FileStore>('/admin/file-store'))
  } catch (e) {
    error.value = (e as Error).message
  }
})

const name = (id: string) => data.value?.options.find((o) => o.id === id)?.name ?? id
const changed = computed(() => !!data.value && (chosen.value !== data.value.store || (chosen.value !== '' && encrypt.value !== data.value.encrypt)))
const waiting = computed(() => Object.values(data.value?.waiting ?? {}).reduce((n, count) => n + count, 0))

async function save() {
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    show(await api.put<FileStore>('/admin/file-store', { store: chosen.value, encrypt: chosen.value !== '' && encrypt.value }))
    saved.value = true
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div v-if="data" class="file-store mt-3">
    <div v-if="data.outage" class="alert alert-danger" role="alert">
      {{ t('fileStore.outage', { store: name(data.outage.store), since: showMoment(data.outage.since) }) }}
      <div class="small mt-1">{{ data.outage.problem }}</div>
    </div>
    <p v-if="data.options.length === 1" class="muted mb-0">{{ t('fileStore.databaseOnly') }}</p>
    <form v-else @submit.prevent="save">
      <div class="field">
        <label for="file-store">{{ t('fileStore.where') }}</label>
        <select id="file-store" v-model="chosen" class="form-select" :disabled="!editable" @change="saved = false">
          <option v-for="o in data.options" :key="o.id" :value="o.id" :disabled="!o.ready && o.id !== data.store">
            {{ o.id === '' ? t('fileStore.database') : o.ready ? o.name : t('fileStore.notReady', { name: o.name }) }}
          </option>
        </select>
      </div>
      <div v-if="chosen !== '' && data.canEncrypt" class="form-check mt-2">
        <input id="file-store-encrypt" v-model="encrypt" class="form-check-input" type="checkbox" :disabled="!editable" @change="saved = false" />
        <label class="form-check-label" for="file-store-encrypt">{{ t('fileStore.encrypt') }}</label>
      </div>
      <p v-if="chosen !== '' && data.canEncrypt" class="muted small mb-0">{{ t('fileStore.encryptWhy') }}</p>
      <p v-if="!editable" class="muted small mt-2 mb-0">{{ t('fileStore.onlyPlugins') }}</p>
      <div v-else class="mt-2 d-flex align-items-center gap-2">
        <button class="btn btn-outline-secondary" :disabled="!changed || saving">{{ t('common.save') }}</button>
        <span v-if="saved" class="muted" role="status">{{ t('common.saved') }}</span>
      </div>
      <p class="muted small mt-2 mb-0">
        {{ waiting ? t('fileStore.moving', { count: waiting }) : t('fileStore.allMoved') }}
      </p>
    </form>
    <div v-if="error" class="error" role="alert">{{ error }}</div>
  </div>
  <div v-else-if="error" class="error mt-3" role="alert">{{ error }}</div>
</template>

<style scoped>
.file-store .field { max-width: 360px; }
</style>
