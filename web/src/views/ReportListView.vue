<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'
import type { ReportSummary } from '../types'

const reports = ref<ReportSummary[]>([])
const error = ref('')

async function load() {
  try {
    reports.value = await api.get<ReportSummary[]>('/reports')
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function remove(id: string) {
  if (!confirm('Delete this report?')) return
  await api.del(`/reports/${id}`)
  load()
}

onMounted(load)
</script>

<template>
  <div class="page-header">
    <h1>Reports</h1>
    <router-link class="btn primary" to="/reports/new">New Report</router-link>
  </div>
  <div v-if="error" class="banner error">{{ error }}</div>
  <div class="card">
    <table v-if="reports.length" class="stack">
      <thead>
        <tr><th>Name</th><th>Object</th><th>Columns</th><th></th></tr>
      </thead>
      <tbody>
        <tr v-for="report in reports" :key="report.id">
          <td>
            <router-link :to="`/reports/${report.id}`">{{ report.name }}</router-link>
            <div class="muted">{{ report.description }}</div>
          </td>
          <td data-label="Object">{{ report.definition.objectApiName }}</td>
          <td data-label="Columns">{{ report.definition.columns.length }}</td>
          <td class="right">
            <div class="btn-row" style="justify-content: flex-end">
              <router-link class="btn" :to="`/reports/${report.id}/edit`">Edit</router-link>
              <button class="danger" @click="remove(report.id)">Delete</button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
    <div v-else class="empty">No reports yet.</div>
  </div>
</template>
