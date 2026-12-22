<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'
import type { FormSummary } from '../types'
import { t } from '../i18n'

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
      <h1>{{ t('entryForms.formEntries') }}</h1>
      <div class="sub">{{ t('entryForms.whatPeopleSentThrough') }}</div>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-if="forms?.length" class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr><th>{{ t('entryForms.form') }}</th><th>{{ t('entryForms.entries') }}</th><th>{{ t('entryForms.status') }}</th></tr>
        </thead>
        <tbody>
          <tr v-for="form in forms" :key="form.id">
            <td><router-link :to="`/entries/${form.id}`">{{ form.name }}</router-link></td>
            <td :data-label="t('entryForms.entries')">{{ form.entries }}</td>
            <td :data-label="t('entryForms.status')">
              <span class="badge rounded-pill" :class="form.isActive ? 'text-bg-success' : 'bg-body-secondary text-body-secondary'">
                {{ form.isActive ? t('entryForms.open') : t('entryForms.closed') }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
  <div v-else-if="forms" class="empty">{{ t('entryForms.noFormsShareTheir') }}</div>
</template>
