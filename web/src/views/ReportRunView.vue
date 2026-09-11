<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import FieldValue from '../components/FieldValue.vue'
import type { FieldDef, RecordPage, ReportDef, ReportSummary } from '../types'

const route = useRoute()
const report = ref<ReportSummary | null>(null)
const columns = ref<FieldDef[]>([])
const page = ref<RecordPage | null>(null)
const definition = ref<ReportDef | null>(null)
const error = ref('')

async function load() {
  error.value = ''
  try {
    report.value = await api.get<ReportSummary>(`/reports/${route.params.id}`)
    const result = await api.get<{ definition: ReportDef; columns: FieldDef[]; page: RecordPage }>(
      `/reports/${route.params.id}/run`,
    )
    definition.value = result.definition
    columns.value = result.columns
    page.value = result.page
  } catch (e) {
    error.value = (e as Error).message
  }
}

function downloadCsv() {
  if (!page.value) return
  const header = columns.value.map((c) => c.label).join(',')
  const rows = page.value.records.map((record) =>
    columns.value
      .map((column) => {
        const value = record.data[column.apiName]
        const text = value === null || value === undefined ? '' : String(value)
        return `"${text.replace(/"/g, '""')}"`
      })
      .join(','),
  )
  const blob = new Blob([[header, ...rows].join('\n')], { type: 'text/csv' })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = `${report.value?.name ?? 'report'}.csv`
  link.click()
  URL.revokeObjectURL(link.href)
}

watch(() => route.params.id, load, { immediate: true })
</script>

<template>
  <div v-if="error" class="banner error">{{ error }}</div>
  <template v-if="report">
    <div class="page-header">
      <div>
        <h1>{{ report.name }}</h1>
        <div class="sub">{{ page?.total ?? 0 }} row(s) · {{ report.definition.objectApiName }}</div>
      </div>
      <div class="btn-row">
        <button @click="downloadCsv">Export CSV</button>
        <router-link class="btn" :to="`/reports/${report.id}/edit`">Edit</router-link>
      </div>
    </div>
    <div class="card">
      <div class="table-wrap">
        <table v-if="page && page.records.length">
          <thead>
            <tr><th v-for="column in columns" :key="column.apiName">{{ column.label }}</th></tr>
          </thead>
          <tbody>
            <tr v-for="record in page.records" :key="record.id">
              <td v-for="(column, index) in columns" :key="column.apiName">
                <router-link v-if="index === 0" :to="`/o/${record.objectApiName}/${record.id}`">
                  <FieldValue :field="column" :value="record.data[column.apiName]" :reference="record.references[column.apiName]" />
                </router-link>
                <FieldValue v-else :field="column" :value="record.data[column.apiName]" :reference="record.references[column.apiName]" />
              </td>
            </tr>
          </tbody>
        </table>
        <div v-else class="empty">No rows matched.</div>
      </div>
    </div>
  </template>
</template>
