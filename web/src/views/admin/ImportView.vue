<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, type ApiError, refusal, languageHeaders } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { t } from '../../i18n'
import { recordIdColumn } from '../../importColumns'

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

/// A column of IDs, as an export writes it, updates the records it names.
const mapsIds = computed(() => Object.values(mapping.value).includes('id'))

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
      method: 'POST', credentials: 'include', headers: languageHeaders(), body,
    })
    if (!res.ok) throw refusal(await res.json().catch(() => null), res.statusText)
    preview.value = await res.json()
    mapping.value = {}
    for (const [index, apiName] of Object.entries(preview.value?.suggested ?? {})) {
      mapping.value[Number(index)] = apiName
    }
    // The server knows "ID" and "Record ID". An export made in another
    // language heads the column in that language's words, so those count too.
    const index = recordIdColumn(preview.value?.columns ?? [], t('common.recordId'))
    if (index >= 0 && !Object.values(mapping.value).includes('id')) mapping.value[index] = 'id'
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
      method: 'POST', credentials: 'include', headers: languageHeaders(), body,
    })
    if (!res.ok) throw refusal(await res.json().catch(() => null), res.statusText)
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
  if (r.created) parts.push(t('import.created', { created: r.created }))
  if (r.updated) parts.push(t('import.updated', { updated: r.updated }))
  if (r.failed) parts.push(t('import.failed', { failed: r.failed }))
  if (r.skipped) parts.push(t('import.blankLinesSkipped', { count: r.skipped }))
  const what = parts.join(', ') || t('import.nothingToDo')
  return r.dryRun ? t('import.checkOnlyNothingWas', { what }) : t('import.imported', { what })
})

onMounted(async () => {
  objects.value = await api.get<ObjectRow[]>('/admin/objects')
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('import.import') }}</h1>
      <div class="sub">{{ t('import.loadACsvInto') }}</div>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div class="card"><div class="card-body">
    <div class="grid cols-3">
      <div class="field">
        <label for="import-object">{{ t('common.object') }}</label>
        <select id="import-object" class="form-select" v-model="object" @change="chooseObject">
          <option value="">{{ t('common.choose') }}</option>
          <option v-for="row in objects" :key="row.apiName" :value="row.apiName">{{ row.labelPlural }}</option>
        </select>
      </div>
      <div class="field">
        <label for="import-file">{{ t('common.file') }}</label>
        <input id="import-file" class="form-control" type="file" accept=".csv,text/csv,text/plain" :disabled="!object" @change="chooseFile" />
      </div>
      <div class="field">
        <label for="import-first-row-is-a-header">
          {{ t('import.firstRowIsA') }}
          <HelpTip
            :text="t('import.tickThisWhenRow')"
            :label="t('import.helpForTheHeader')"
          />
        </label>
        <input id="import-first-row-is-a-header" class="form-check-input" v-model="hasHeader" type="checkbox" @change="read" />
      </div>
    </div>
  </div></div>

  <div v-if="preview" class="card"><div class="card-body">
    <div class="section-title">
      {{ t('common.columns') }}
      <HelpTip
        :text="t('import.eachColumnInThe')"
        :label="t('import.helpForColumnMapping')"
      />
    </div>
    <div class="muted" style="margin-bottom: 10px">
      {{ t('import.rowsToImportOf', { count: preview.totalRows, mappedCount, columns: preview.columns.length }) }}
    </div>

    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th style="width: 22%">{{ t('import.column') }}</th>
            <th style="width: 34%">{{ t('import.firstValues') }}</th>
            <th>{{ t('common.field') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(column, index) in preview.columns" :key="index">
            <td :data-label="t('import.column')"><strong>{{ column }}</strong></td>
            <td :data-label="t('import.firstValues')" class="muted">
              {{ preview.sample.map((row) => row[index]).filter(Boolean).slice(0, 3).join(' · ') || '—' }}
            </td>
            <td :data-label="t('common.field')">
              <select class="form-select" v-model="mapping[index]" :aria-label="t('import.fieldForTheColumn', { column })">
                <option value="">{{ t('import.ignoreThisColumn') }}</option>
                <option value="id">{{ t('common.recordId') }}</option>
                <option v-for="field in writable" :key="field.apiName" :value="field.apiName">
                  {{ field.label }}{{ field.required ? ' *' : '' }}
                </option>
              </select>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <p v-if="mapsIds" class="alert alert-primary" style="margin: 14px 0 0">{{ t('import.rowsWithAnIdUpdate') }}</p>

    <div class="grid cols-2" style="margin-top: 14px">
      <div class="field">
        <label for="import-update-existing-records">
          {{ t('import.updateExistingRecords') }}
          <HelpTip
            :text="t('import.chooseAFieldThat')"
            :label="t('import.helpForMatching')"
          />
        </label>
        <select id="import-update-existing-records" class="form-select" v-model="matchField">
          <option value="">{{ mapsIds ? t('import.rowsWithoutAnIdAreNew') : t('import.alwaysCreateNewRecords') }}</option>
          <option v-for="field in mappedFields" :key="field.apiName" :value="field.apiName">
            {{ t('import.matchOn', { label: field.label }) }}
          </option>
        </select>
      </div>
    </div>

    <div class="btn-row" style="margin-top: 12px">
      <button class="btn btn-outline-secondary" :disabled="!mappedCount || !!busy" @click="run(true)">
        {{ busy === 'checking' ? t('common.checking') : t('import.check') }}
      </button>
      <button class="btn btn-primary" :disabled="!mappedCount || !!busy" @click="run(false)">
        {{ busy === 'importing' ? t('import.importing') : t('import.import') }}
      </button>
      <span class="muted">{{ t('import.aCheckReportsWhat') }}</span>
    </div>
  </div></div>

  <div v-if="result" class="card"><div class="card-body">
    <div class="section-title">{{ t('import.result') }}</div>
    <div class="alert" :class="result.failed > 0 ? 'alert-danger' : 'alert-primary'">{{ summary }}</div>

    <div v-if="result.problems.length" class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th style="width: 90px">{{ t('import.line') }}</th>
            <th>{{ t('import.whatStoppedIt') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="problem in result.problems" :key="problem.line">
            <td :data-label="t('import.line')">{{ problem.line }}</td>
            <td :data-label="t('import.whatStoppedIt')">{{ problem.message }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
</template>
