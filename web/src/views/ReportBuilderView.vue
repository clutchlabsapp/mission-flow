<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { session } from '../session'
import FieldValue from '../components/FieldValue.vue'
import HelpTip from '../components/HelpTip.vue'
import type { FieldDef, FilterOperator, ObjectDetail, RecordPage, ReportDef, ReportSummary } from '../types'

const route = useRoute()
const router = useRouter()

const name = ref('')
const description = ref('')
const definition = ref<ReportDef>({
  objectApiName: '',
  columns: [],
  filters: [],
  filterLogic: null,
  sorts: [],
  rowLimit: 500,
})
const schema = ref<ObjectDetail | null>(null)
const preview = ref<{ columns: FieldDef[]; page: RecordPage } | null>(null)
const error = ref('')

const operators: { value: FilterOperator; label: string }[] = [
  { value: 'eq', label: 'equals' },
  { value: 'ne', label: 'not equal to' },
  { value: 'lt', label: 'less than' },
  { value: 'lte', label: 'at most' },
  { value: 'gt', label: 'greater than' },
  { value: 'gte', label: 'at least' },
  { value: 'contains', label: 'contains' },
  { value: 'startsWith', label: 'starts with' },
  { value: 'includes', label: 'includes' },
  { value: 'isNull', label: 'is blank' },
  { value: 'notNull', label: 'is not blank' },
]

const availableFields = computed(() => schema.value?.schema.fields ?? [])
const isNew = computed(() => !route.params.id)

async function loadObject(apiName: string) {
  if (!apiName) return
  schema.value = await api.get<ObjectDetail>(`/metadata/objects/${apiName}`)
}

async function load() {
  if (isNew.value) {
    definition.value.objectApiName = session.objects[0]?.apiName ?? ''
    await loadObject(definition.value.objectApiName)
    definition.value.columns = availableFields.value.slice(0, 4).map((f) => f.apiName)
    return
  }
  const report = await api.get<ReportSummary>(`/reports/${route.params.id}`)
  name.value = report.name
  description.value = report.description ?? ''
  definition.value = report.definition
  await loadObject(report.definition.objectApiName)
}

async function changeObject(apiName: string) {
  definition.value.objectApiName = apiName
  await loadObject(apiName)
  definition.value.columns = availableFields.value.slice(0, 4).map((f) => f.apiName)
  definition.value.filters = []
  definition.value.sorts = []
}

function toggleColumn(apiName: string, checked: boolean) {
  const columns = new Set(definition.value.columns)
  checked ? columns.add(apiName) : columns.delete(apiName)
  definition.value.columns = availableFields.value.map((f) => f.apiName).filter((f) => columns.has(f))
}

function addFilter() {
  definition.value.filters.push({ field: availableFields.value[0]?.apiName ?? '', op: 'eq', value: '' })
}

function addSort() {
  definition.value.sorts.push({ field: availableFields.value[0]?.apiName ?? '', direction: 'asc' })
}

async function runPreview() {
  error.value = ''
  try {
    preview.value = await api.post(`/reports/preview`, definition.value)
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function save() {
  error.value = ''
  try {
    const body = { name: name.value, description: description.value, definition: definition.value }
    const saved = isNew.value
      ? await api.post<ReportSummary>('/reports', body)
      : await api.put<ReportSummary>(`/reports/${route.params.id}`, body)
    router.push(`/reports/${saved.id}`)
  } catch (e) {
    error.value = (e as Error).message
  }
}

watch(() => route.params.id, load, { immediate: true })
</script>

<template>
  <div class="page-header">
    <h1>{{ isNew ? 'New Report' : 'Edit Report' }}</h1>
    <div class="btn-row">
      <button @click="runPreview">Preview</button>
      <button class="primary" :disabled="!name || !definition.columns.length" @click="save">Save</button>
    </div>
  </div>

  <div v-if="error" class="banner error">{{ error }}</div>

  <div class="card">
    <div class="grid cols-2">
      <div class="field">
        <label>Report name <span class="req">*</span></label>
        <input v-model="name" type="text" />
      </div>
      <div class="field">
        <label>Object</label>
        <select :value="definition.objectApiName" @change="changeObject(($event.target as HTMLSelectElement).value)">
          <option v-for="o in session.objects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
        </select>
      </div>
    </div>
    <div class="field">
      <label>Description</label>
      <input v-model="description" type="text" />
    </div>
  </div>

  <div class="card">
    <div class="section-title">Columns</div>
    <div class="grid cols-3">
      <label v-for="field in availableFields" :key="field.apiName" style="display: flex; gap: 6px; color: var(--text)">
        <input
          type="checkbox"
          :checked="definition.columns.includes(field.apiName)"
          @change="toggleColumn(field.apiName, ($event.target as HTMLInputElement).checked)"
        />
        {{ field.label }}
      </label>
    </div>
  </div>

  <div class="card">
    <div class="section-title">
      Filters
      <HelpTip
        text="Filters combine with AND unless you write filter logic below, which refers to each filter by its number: `1 AND (2 OR 3)`. A report only ever shows records the person running it is allowed to see. [Reports](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/reports.md)"
        label="Help for Filters"
      />
    </div>
    <div v-for="(filter, index) in definition.filters" :key="index" class="toolbar">
      <span class="pill">{{ index + 1 }}</span>
      <select v-model="filter.field" style="max-width: 200px">
        <option v-for="field in availableFields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
      </select>
      <select v-model="filter.op" style="max-width: 160px">
        <option v-for="op in operators" :key="op.value" :value="op.value">{{ op.label }}</option>
      </select>
      <input
        v-if="filter.op !== 'isNull' && filter.op !== 'notNull'"
        v-model="filter.value as string"
        type="text"
        style="max-width: 220px"
      />
      <button @click="definition.filters.splice(index, 1)">Remove</button>
    </div>
    <div class="btn-row">
      <button @click="addFilter">Add filter</button>
      <input
        v-model="definition.filterLogic as string"
        type="text"
        placeholder="Filter logic, e.g. 1 AND (2 OR 3)"
        style="max-width: 280px"
      />
    </div>
  </div>

  <div class="card">
    <div class="section-title">
      Sort &amp; limit
      <HelpTip
        text="Row limit caps how many rows the report returns, and Export CSV exports the rows shown — so raise it before exporting everything. Formula fields cannot be sorted, because there is no stored column behind them."
        label="Help for Sort and limit"
      />
    </div>
    <div v-for="(sort, index) in definition.sorts" :key="index" class="toolbar">
      <select v-model="sort.field" style="max-width: 200px">
        <option v-for="field in availableFields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
      </select>
      <select v-model="sort.direction" style="max-width: 140px">
        <option value="asc">Ascending</option>
        <option value="desc">Descending</option>
      </select>
      <button @click="definition.sorts.splice(index, 1)">Remove</button>
    </div>
    <div class="btn-row">
      <button @click="addSort">Add sort</button>
      <label style="margin: 0 0 0 12px">Row limit</label>
      <input v-model.number="definition.rowLimit" type="number" min="1" max="5000" style="max-width: 120px" />
    </div>
  </div>

  <div v-if="preview" class="card">
    <div class="section-title">Preview ({{ preview.page.total }} rows)</div>
    <div class="table-wrap">
      <table v-if="preview.page.records.length">
        <thead>
          <tr><th v-for="column in preview.columns" :key="column.apiName">{{ column.label }}</th></tr>
        </thead>
        <tbody>
          <tr v-for="record in preview.page.records.slice(0, 20)" :key="record.id">
            <td v-for="column in preview.columns" :key="column.apiName">
              <FieldValue
                :field="column"
                :value="record.data[column.apiName]"
                :reference="record.references[column.apiName]"
              />
            </td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty">No rows matched.</div>
    </div>
  </div>
</template>
