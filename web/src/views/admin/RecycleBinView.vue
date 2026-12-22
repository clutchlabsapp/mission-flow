<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { api, type ApiError } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { t } from '../../i18n'

interface BinEntry {
  id: string
  objectApiName: string
  objectLabel: string
  name: string
  /** The person's own access would not show them the record's name. */
  nameHidden?: boolean
  deletedAt: string | null
  deletedBy: string | null
  deletedByName: string | null
  alsoDeleted: number
}

interface ObjectRow {
  apiName: string
  label: string
  labelPlural: string
}

const entries = ref<BinEntry[]>([])
const objects = ref<ObjectRow[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 50
const object = ref('')
const error = ref('')
const notice = ref('')
const busy = ref('')
const loaded = ref(false)

const pageCount = computed(() => Math.max(Math.ceil(total.value / pageSize), 1))

async function load() {
  error.value = ''
  try {
    const params = new URLSearchParams({ page: String(page.value), pageSize: String(pageSize) })
    if (object.value) params.set('object', object.value)
    const result = await api.get<{ entries: BinEntry[]; total: number }>(`/admin/recycle-bin?${params}`)
    entries.value = result.entries
    total.value = result.total
  } catch (e) {
    error.value = (e as ApiError).message
  }
  loaded.value = true
}

/// Both actions say what they are about to touch, because both act on the whole
/// delete rather than the one row on screen.
function scope(entry: BinEntry) {
  return entry.alsoDeleted === 0
    ? `"${entry.name}"`
    : t('recycleBin.andRelated', { name: entry.name, count: entry.alsoDeleted })
}

async function restore(entry: BinEntry) {
  if (!confirm(t('recycleBin.restore2', { entry: scope(entry) }))) return
  await act(entry, () => api.post<{ records: number }>(`/admin/recycle-bin/${entry.id}/restore`, {}), t('recycleBin.restored'))
}

async function purge(entry: BinEntry) {
  if (!confirm(t('recycleBin.deleteForGoodThis', { entry: scope(entry) }))) return
  await act(entry, () => api.del<{ records: number }>(`/admin/recycle-bin/${entry.id}`), t('recycleBin.deletedForGood'))
}

async function act(entry: BinEntry, call: () => Promise<{ records: number }>, verb: string) {
  error.value = ''
  notice.value = ''
  busy.value = entry.id
  try {
    const result = await call()
    notice.value = t('recycleBin.records', { count: result.records, verb })
    await load()
  } catch (e) {
    error.value = (e as ApiError).message
  } finally {
    busy.value = ''
  }
}

function when(value: string | null) {
  return value ? new Date(value).toLocaleString() : '—'
}

watch(object, () => { page.value = 1; load() })
watch(page, load)

onMounted(async () => {
  objects.value = await api.get<ObjectRow[]>('/admin/objects')
  await load()
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('recycleBin.recycleBin') }}</h1>
      <div class="sub">{{ t('recycleBin.recordsPeopleHaveDeleted') }}</div>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="notice" class="alert alert-primary">{{ notice }}</div>

  <div class="card"><div class="card-body">
    <div class="toolbar">
      <label class="field">
        {{ t('recycleBin.object') }}
        <select class="form-select" v-model="object">
          <option value="">{{ t('recycleBin.everything') }}</option>
          <option v-for="row in objects" :key="row.apiName" :value="row.apiName">{{ row.labelPlural }}</option>
        </select>
      </label>
      <div class="spacer"></div>
      <HelpTip
        :text="t('recycleBin.deletingARecordHides')"
        :label="t('recycleBin.helpForTheRecycle')"
      />
    </div>

    <div v-if="entries.length" class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th>{{ t('recycleBin.record') }}</th>
            <th style="width: 130px">{{ t('recycleBin.object') }}</th>
            <th style="width: 180px">{{ t('recycleBin.deleted') }}</th>
            <th style="width: 140px">{{ t('recycleBin.by') }}</th>
            <th style="width: 250px">{{ t('recycleBin.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="entry in entries" :key="entry.id">
            <td :data-label="t('recycleBin.record')">
              {{ entry.nameHidden ? t('recycleBin.aRecordYouCant') : entry.name || t('recycleBin.noName') }}
              <div v-if="entry.alsoDeleted" class="muted shared-note">
                {{ t('recycleBin.withRelatedRecords', { count: entry.alsoDeleted }) }}
              </div>
            </td>
            <td :data-label="t('recycleBin.object')" class="muted">{{ entry.objectLabel }}</td>
            <td :data-label="t('recycleBin.deleted')" class="muted">{{ when(entry.deletedAt) }}</td>
            <td :data-label="t('recycleBin.by')" class="muted">{{ entry.deletedByName ?? '—' }}</td>
            <td class="right">
              <div class="btn-row" style="justify-content: flex-end">
                <button class="btn btn-outline-secondary" :disabled="busy === entry.id" @click="restore(entry)">{{ t('recycleBin.restore') }}</button>
                <button class="btn btn-outline-danger" :disabled="busy === entry.id" @click="purge(entry)">{{ t('recycleBin.deleteForGood') }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else-if="loaded" class="empty">{{ t('recycleBin.nothingHasBeenDeleted') }}</div>

    <div v-if="pageCount > 1" class="btn-row" style="margin-top: 12px">
      <button class="btn btn-outline-secondary" :disabled="page <= 1" @click="page--">{{ t('recycleBin.previous') }}</button>
      <span class="muted">{{ t('recycleBin.pageOf', { page, pageCount }) }}</span>
      <button class="btn btn-outline-secondary" :disabled="page >= pageCount" @click="page++">{{ t('recycleBin.next') }}</button>
    </div>
  </div></div>
</template>
