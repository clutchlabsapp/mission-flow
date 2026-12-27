<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import ViewBody from '../components/ViewBody.vue'
import { addSortParams, nextSort } from '../columnSort'
import { forSpreadsheet, saveText, toCsv } from '../csv'
import { formDetail, valueType, type ColumnSort, type ObjectDetail, type SavedView, type ViewResult } from '../types'
import { t } from '../i18n'
import { slowness } from '../slow'
import { momentCell } from '../zone'

const route = useRoute()
const view = ref<SavedView | null>(null)
const result = ref<ViewResult | null>(null)
const schema = ref<ObjectDetail | null>(null)
const page = ref(1)
/// A column header clicked: reorders the rows without changing the view.
const sort = ref<ColumnSort | null>(null)
const error = ref('')
/** "Loading…" once a load takes longer than a moment. */
const loading = ref(false)
const track = slowness((on) => (loading.value = on))

function load() {
  return track(loadNow)
}

async function loadNow() {
  error.value = ''
  try {
    view.value = await api.get<SavedView>(`/views/${route.params.id}`)
    if (!view.value.definition.form) schema.value = await api.get<ObjectDetail>(`/metadata/objects/${view.value.objectApiName}`)
    await run()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function run() {
  const params = new URLSearchParams({ page: String(page.value) })
  addSortParams(params, sort.value)
  result.value = await track(api.get<ViewResult>(`/views/${route.params.id}/run?${params}`))
  if (result.value.fields) schema.value = formDetail(result.value.fields, t('common.entries'))
}

/** The view run with more of the query, such as a calendar's days. */
const runWith = (extra: URLSearchParams) => api.get<ViewResult>(`/views/${route.params.id}/run?${extra}`)

/** Pages of a table or grid. A board or a calendar shows its records whole. */
const paged = computed(() => ['table', 'grid', undefined].includes(result.value?.definition.layout))

function sortBy(field: string) {
  sort.value = nextSort(field, sort.value ?? result.value?.definition.sorts[0])
  page.value = 1
  run()
}

function turnPage(delta: number) {
  page.value += delta
  run()
}

/** The export is the rows as shown, so it follows the view's own columns. */
function downloadCsv() {
  if (!result.value) return
  const columns = result.value.columns
  const rows = result.value.summary && !result.value.definition.showRows
    ? []
    : (result.value.summary?.groups.flatMap((g) => g.records) ?? result.value.page.records)
  // A view of records leads with each one's ID, so the file can be changed in
  // a spreadsheet and imported back onto the same records. Form entries are
  // not records, and can't be imported back.
  const ids = !result.value.definition.form
  saveText(`${view.value?.name ?? 'view'}.csv`, toCsv([
    [...(ids ? [t('common.recordId')] : []), ...columns.map((c) => forSpreadsheet(c.label))],
    ...rows.map((record) => [
      ...(ids ? [record.id] : []),
      ...columns.map((c) => forSpreadsheet(valueType(c) === 'datetime' ? momentCell(record.data[c.apiName]) : record.data[c.apiName])),
    ]),
  ]))
  // Tell the server the rows left as a file. The audit log records exports
  // rather than runs, because a view backs every list screen and runs fire on
  // ordinary browsing. A failure here must not lose the user their download.
  api.post(`/views/${route.params.id}/exported`, { rows: rows.length }).catch(() => {})
}

watch(() => route.params.id, () => { page.value = 1; sort.value = null; load() }, { immediate: true })
</script>

<template>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <p v-if="loading" class="loading-note" role="status">{{ t('common.loading') }}</p>
  <template v-if="view && result">
    <div class="page-header">
      <div>
        <h1>{{ view.name }}</h1>
        <div class="sub">
          {{ t('common.recordCount', { count: result.page.total }) }}
          <span v-if="view.description"> · {{ view.description }}</span>
        </div>
      </div>
      <div class="btn-row">
        <router-link v-if="view.definition.form" class="btn btn-outline-secondary" :to="`/entries/${view.definition.form.id}`">
          {{ t('viewRun.openEntries') }}
        </router-link>
        <router-link v-else class="btn btn-outline-secondary" :to="`/o/${view.objectApiName}?view=${view.id}`">
          {{ t('viewRun.openIn', { labelPlural: schema?.schema.labelPlural ?? 'list' }) }}
        </router-link>
        <button class="btn btn-outline-secondary" @click="downloadCsv">{{ t('viewRun.exportCsv') }}</button>
        <router-link v-if="view.canEdit" class="btn btn-outline-secondary" :to="`/views/${view.id}/edit`">{{ t('common.edit') }}</router-link>
      </div>
    </div>

    <div class="card"><div class="card-body">
      <ViewBody :result="result" :schema="schema" sortable :sort="sort" :fetch="runWith" @sort="sortBy" />
      <div v-if="paged && result.page.total > result.definition.rowLimit && result.definition.showRows" class="btn-row" style="margin-top: 14px">
        <button class="btn btn-outline-secondary" :disabled="page === 1" @click="turnPage(-1)">{{ t('common.previous') }}</button>
        <span class="muted">{{ t('common.pageOf', { page, pages: Math.ceil(result.page.total / result.definition.rowLimit) }) }}</span>
        <button class="btn btn-outline-secondary" :disabled="page * result.definition.rowLimit >= result.page.total" @click="turnPage(1)">{{ t('common.next') }}</button>
      </div>
    </div></div>
  </template>
</template>
