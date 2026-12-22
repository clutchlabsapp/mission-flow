<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, type ApiError } from '../../api'
import HelpTip from '../../components/HelpTip.vue'

interface ObjectRow { apiName: string; label: string; labelPlural: string }
interface FieldRow { apiName: string; label: string; type: string; required?: boolean; encrypted?: boolean }
interface Preview {
  columns: string[]
  sample: string[][]
  totalRows: number
  suggested: Record<string, string>
}
interface RowProblem { line: number; outcome: string; message: string | null }
interface Result {
  dryRun: boolean
  created: number
  updated: number
  failed: number
  skipped: number
  problems: RowProblem[]
}

const objects = ref<ObjectRow[]>([])
const object = ref('')
const fields = ref<FieldRow[]>([])
const file = ref<File | null>(null)
const hasHeader = ref(true)
const preview = ref<Preview | null>(null)
const mapping = ref<Record<number, string>>({})
const matchField = ref('')
const result = ref<Result | null>(null)
const error = ref('')
const busy = ref('')

/// Only fields a person can write: a formula computes itself and an
/// auto-number is issued by the app.
const writable = computed(() =>
  fields.value.filter((f) => f.type !== 'formula' && f.type !== 'autoNumber' && f.type !== 'rollup'),
)

/// A match field has to be mapped, or there is nothing to match on. Encrypted
/// fields cannot be compared in the database, so they cannot be matched on.
const mappedFields = computed(() =>
  writable.value.filter((f) => !f.encrypted && Object.values(mapping.value).includes(f.apiName)),
)

const mappedCount = computed(() => Object.values(mapping.value).filter(Boolean).length)

async function chooseObject() {
  preview.value = null
  result.value = null
  mapping.value = {}
  matchField.value = ''
  if (!object.value) return
  const schema = await api.get<{ fields: FieldRow[] }>(`/admin/objects/${object.value}`)
  fields.value = schema.fields
  if (file.value) await read()
}

function chooseFile(event: Event) {
  file.value = (event.target as HTMLInputElement).files?.[0] ?? null
  result.value = null
  read()
}

/// The file is read for its columns first, so the mapping is built against
/// what is actually in it rather than what someone remembers putting there.
async function read() {
  if (!file.value || !object.value) return
  error.value = ''
  busy.value = 'reading'
  try {
    const body = new FormData()
    body.append('file', file.value)
    body.append('hasHeader', String(hasHeader.value))
    const res = await fetch(`/api/admin/import/${object.value}/preview`, {
      method: 'POST', credentials: 'include', body,
    })
    if (!res.ok) throw new Error((await res.json().catch(() => null))?.reason ?? res.statusText)
    preview.value = await res.json()
    mapping.value = {}
    for (const [index, apiName] of Object.entries(preview.value?.suggested ?? {})) {
      mapping.value[Number(index)] = apiName
    }
  } catch (e) {
    error.value = (e as Error).message
    preview.value = null
  } finally {
    busy.value = ''
  }
}

async function run(dryRun: boolean) {
  if (!file.value || !object.value) return
  error.value = ''
  result.value = null
  busy.value = dryRun ? 'checking' : 'importing'
  try {
    const columns: Record<string, string> = {}
    for (const [index, apiName] of Object.entries(mapping.value)) {
      if (apiName) columns[index] = apiName
    }
    const body = new FormData()
    body.append('file', file.value)
    body.append('dryRun', String(dryRun))
    body.append('mapping', JSON.stringify({
      columns,
      hasHeader: hasHeader.value,
      matchField: matchField.value || null,
    }))
    const res = await fetch(`/api/admin/import/${object.value}/run`, {
      method: 'POST', credentials: 'include', body,
    })
    if (!res.ok) throw new Error((await res.json().catch(() => null))?.reason ?? res.statusText)
    result.value = await res.json()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = ''
  }
}

const summary = computed(() => {
  const r = result.value
  if (!r) return ''
  const parts = []
  if (r.created) parts.push(`${r.created} created`)
  if (r.updated) parts.push(`${r.updated} updated`)
  if (r.failed) parts.push(`${r.failed} failed`)
  if (r.skipped) parts.push(`${r.skipped} blank ${r.skipped === 1 ? 'line' : 'lines'} skipped`)
  const what = parts.join(', ') || 'nothing to do'
  return r.dryRun ? `Check only — nothing was saved: ${what}.` : `Imported: ${what}.`
})

onMounted(async () => {
  objects.value = await api.get<ObjectRow[]>('/admin/objects')
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Import</h1>
      <div class="sub">Load a CSV into one object, a column at a time</div>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div class="card"><div class="card-body">
    <div class="grid cols-3">
      <div class="field">
        <label for="import-object">Object</label>
        <select id="import-object" class="form-select" v-model="object" @change="chooseObject">
          <option value="">Choose…</option>
          <option v-for="row in objects" :key="row.apiName" :value="row.apiName">{{ row.labelPlural }}</option>
        </select>
      </div>
      <div class="field">
        <label for="import-file">File</label>
        <input id="import-file" class="form-control" type="file" accept=".csv,text/csv,text/plain" :disabled="!object" @change="chooseFile" />
      </div>
      <div class="field">
        <label for="import-first-row-is-a-header">
          First row is a header
          <HelpTip
            text="Tick this when row one holds column headings rather than a record. Headings are matched to fields by name, so most of the mapping fills itself in."
            label="Help for the header row"
          />
        </label>
        <input id="import-first-row-is-a-header" class="form-check-input" v-model="hasHeader" type="checkbox" @change="read" />
      </div>
    </div>
  </div></div>

  <div v-if="preview" class="card"><div class="card-body">
    <div class="section-title">
      Columns
      <HelpTip
        text="Each column in the file goes to one field, or nowhere. Anything left as **Ignore** is not imported."
        label="Help for column mapping"
      />
    </div>
    <div class="muted" style="margin-bottom: 10px">
      {{ preview.totalRows }} row{{ preview.totalRows === 1 ? '' : 's' }} to import ·
      {{ mappedCount }} of {{ preview.columns.length }} columns mapped
    </div>

    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th style="width: 22%">Column</th>
            <th style="width: 34%">First values</th>
            <th>Field</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(column, index) in preview.columns" :key="index">
            <td data-label="Column"><strong>{{ column }}</strong></td>
            <td data-label="First values" class="muted">
              {{ preview.sample.map((row) => row[index]).filter(Boolean).slice(0, 3).join(' · ') || '—' }}
            </td>
            <td data-label="Field">
              <select class="form-select" v-model="mapping[index]" :aria-label="`Field for the column ${column}`">
                <option value="">Ignore this column</option>
                <option v-for="field in writable" :key="field.apiName" :value="field.apiName">
                  {{ field.label }}{{ field.required ? ' *' : '' }}
                </option>
              </select>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="grid cols-2" style="margin-top: 14px">
      <div class="field">
        <label for="import-update-existing-records">
          Update existing records
          <HelpTip
            text="Choose a field that identifies a record — an email address, a code — and a row whose value already exists updates that record instead of adding another. A value matching two records is reported rather than guessed at. Leave it as **Always create** and every row becomes a new record."
            label="Help for matching"
          />
        </label>
        <select id="import-update-existing-records" class="form-select" v-model="matchField">
          <option value="">Always create new records</option>
          <option v-for="field in mappedFields" :key="field.apiName" :value="field.apiName">
            Match on {{ field.label }}
          </option>
        </select>
      </div>
    </div>

    <div class="btn-row" style="margin-top: 12px">
      <button class="btn btn-outline-secondary" :disabled="!mappedCount || !!busy" @click="run(true)">
        {{ busy === 'checking' ? 'Checking…' : 'Check' }}
      </button>
      <button class="btn btn-primary" :disabled="!mappedCount || !!busy" @click="run(false)">
        {{ busy === 'importing' ? 'Importing…' : 'Import' }}
      </button>
      <span class="muted">A check reports what would happen without saving anything.</span>
    </div>
  </div></div>

  <div v-if="result" class="card"><div class="card-body">
    <div class="section-title">Result</div>
    <div class="alert" :class="result.failed > 0 ? 'alert-danger' : 'alert-primary'">{{ summary }}</div>

    <div v-if="result.problems.length" class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th style="width: 90px">Line</th>
            <th>What stopped it</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="problem in result.problems" :key="problem.line">
            <td data-label="Line">{{ problem.line }}</td>
            <td data-label="What stopped it">{{ problem.message }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
</template>
