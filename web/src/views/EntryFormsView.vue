<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'
import type { FormSummary } from '../types'

/** The forms whose entries this person may see and process. */
const forms = ref<FormSummary[] | null>(null)
const error = ref('')

onMounted(async () => {
  try {
    forms.value = await api.get<FormSummary[]>('/entry-forms')
  } catch (e) {
    error.value = (e as Error).message
  }
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Form entries</h1>
      <div class="sub">What people sent through the forms you look after</div>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-if="forms?.length" class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr><th>Form</th><th>Entries</th><th>Status</th></tr>
        </thead>
        <tbody>
          <tr v-for="form in forms" :key="form.id">
            <td><router-link :to="`/entries/${form.id}`">{{ form.name }}</router-link></td>
            <td data-label="Entries">{{ form.entries }}</td>
            <td data-label="Status">
              <span class="badge rounded-pill" :class="form.isActive ? 'text-bg-success' : 'bg-body-secondary text-body-secondary'">
                {{ form.isActive ? 'Open' : 'Closed' }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
  <div v-else-if="forms" class="empty">No forms share their entries with you.</div>
</template>
