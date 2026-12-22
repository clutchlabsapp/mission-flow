<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { api, type ApiError } from '../../api'
import HelpTip from '../../components/HelpTip.vue'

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
    : `"${entry.name}" and ${entry.alsoDeleted} related record${entry.alsoDeleted === 1 ? '' : 's'}`
}

async function restore(entry: BinEntry) {
  if (!confirm(`Restore ${scope(entry)}?`)) return
  await act(entry, () => api.post<{ records: number }>(`/admin/recycle-bin/${entry.id}/restore`, {}), 'restored')
}

async function purge(entry: BinEntry) {
  if (!confirm(`Delete ${scope(entry)} for good?\n\nThis cannot be undone, and takes any attached files with it.`)) return
  await act(entry, () => api.del<{ records: number }>(`/admin/recycle-bin/${entry.id}`), 'deleted for good')
}

async function act(entry: BinEntry, call: () => Promise<{ records: number }>, verb: string) {
  error.value = ''
  notice.value = ''
  busy.value = entry.id
  try {
    const result = await call()
    notice.value = `${result.records} record${result.records === 1 ? '' : 's'} ${verb}.`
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
      <h1>Recycle Bin</h1>
      <div class="sub">Records people have deleted, and what to do about them</div>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="notice" class="alert alert-primary">{{ notice }}</div>

  <div class="card"><div class="card-body">
    <div class="toolbar">
      <label class="field">
        Object
        <select class="form-select" v-model="object">
          <option value="">Everything</option>
          <option v-for="row in objects" :key="row.apiName" :value="row.apiName">{{ row.labelPlural }}</option>
        </select>
      </label>
      <div class="spacer"></div>
      <HelpTip
        text="Deleting a record hides it rather than erasing it, so it can be put back. Restoring returns the record **and** anything its delete took with it — a group comes back with its memberships. Deleting for good is the only action here that cannot be undone; it also removes files attached to nothing else."
        label="Help for the recycle bin"
      />
    </div>

    <div v-if="entries.length" class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th>Record</th>
            <th style="width: 130px">Object</th>
            <th style="width: 180px">Deleted</th>
            <th style="width: 140px">By</th>
            <th style="width: 250px">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="entry in entries" :key="entry.id">
            <td data-label="Record">
              {{ entry.nameHidden ? '(a record you can’t see)' : entry.name || '(no name)' }}
              <div v-if="entry.alsoDeleted" class="muted shared-note">
                with {{ entry.alsoDeleted }} related record{{ entry.alsoDeleted === 1 ? '' : 's' }}
              </div>
            </td>
            <td data-label="Object" class="muted">{{ entry.objectLabel }}</td>
            <td data-label="Deleted" class="muted">{{ when(entry.deletedAt) }}</td>
            <td data-label="By" class="muted">{{ entry.deletedByName ?? '—' }}</td>
            <td class="right">
              <div class="btn-row" style="justify-content: flex-end">
                <button class="btn btn-outline-secondary" :disabled="busy === entry.id" @click="restore(entry)">Restore</button>
                <button class="btn btn-outline-danger" :disabled="busy === entry.id" @click="purge(entry)">Delete for good</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else-if="loaded" class="empty">Nothing has been deleted.</div>

    <div v-if="pageCount > 1" class="btn-row" style="margin-top: 12px">
      <button class="btn btn-outline-secondary" :disabled="page <= 1" @click="page--">Previous</button>
      <span class="muted">Page {{ page }} of {{ pageCount }}</span>
      <button class="btn btn-outline-secondary" :disabled="page >= pageCount" @click="page++">Next</button>
    </div>
  </div></div>
</template>
