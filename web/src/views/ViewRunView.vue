<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import ViewTable from '../components/ViewTable.vue'
import { addSortParams, nextSort } from '../columnSort'
import { formDetail, type ColumnSort, type ObjectDetail, type SavedView, type ViewResult } from '../types'
import { t } from '../i18n'

const route = useRoute()
const view = ref<SavedView | null>(null)
const result = ref<ViewResult | null>(null)
const schema = ref<ObjectDetail | null>(null)
const page = ref(1)
/// A column header clicked: reorders the rows without changing the view.
const sort = ref<ColumnSort | null>(null)
const error = ref('')

async function load() {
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
  result.value = await api.get<ViewResult>(`/views/${route.params.id}/run?${params}`)
  if (result.value.fields) schema.value = formDetail(result.value.fields, t('viewRun.entries'))
}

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
  const escape = (value: unknown) => `"${String(value ?? '').replace(/"/g, '""')}"`
  const body = [
    columns.map((c) => escape(c.label)).join(','),
    ...rows.map((record) => columns.map((c) => escape(record.data[c.apiName])).join(',')),
  ].join('\n')
  const link = document.createElement('a')
  link.href = URL.createObjectURL(new Blob([body], { type: 'text/csv' }))
  link.download = `${view.value?.name ?? 'view'}.csv`
  link.click()
  URL.revokeObjectURL(link.href)
  // Tell the server the rows left as a file. The audit log records exports
  // rather than runs, because a view backs every list screen and runs fire on
  // ordinary browsing. A failure here must not lose the user their download.
  api.post(`/views/${route.params.id}/exported`, { rows: rows.length }).catch(() => {})
}

watch(() => route.params.id, () => { page.value = 1; sort.value = null; load() }, { immediate: true })
</script>

<template>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <template v-if="view && result">
    <div class="page-header">
      <div>
        <h1>{{ view.name }}</h1>
        <div class="sub">
          {{ t('viewRun.recordS', { count: result.page.total }) }}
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
        <router-link v-if="view.canEdit" class="btn btn-outline-secondary" :to="`/views/${view.id}/edit`">{{ t('viewRun.edit') }}</router-link>
      </div>
    </div>

    <div class="card"><div class="card-body">
      <ViewTable :result="result" :schema="schema" sortable :sort="sort" @sort="sortBy" />
      <div v-if="result.page.total > result.definition.rowLimit && result.definition.showRows" class="btn-row" style="margin-top: 14px">
        <button class="btn btn-outline-secondary" :disabled="page === 1" @click="turnPage(-1)">{{ t('viewRun.previous') }}</button>
        <span class="muted">{{ t('viewRun.pageOf', { page, rowLimit: Math.ceil(result.page.total / result.definition.rowLimit) }) }}</span>
        <button class="btn btn-outline-secondary" :disabled="page * result.definition.rowLimit >= result.page.total" @click="turnPage(1)">{{ t('viewRun.next') }}</button>
      </div>
    </div></div>
  </template>
</template>
