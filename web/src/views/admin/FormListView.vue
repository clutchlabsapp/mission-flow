<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import type { FormSummary } from '../../types'

const forms = ref<FormSummary[]>([])
const error = ref('')
const copied = ref('')

const link = (form: FormSummary) => `${window.location.origin}/f/${form.slug}`

async function load() {
  forms.value = await api.get<FormSummary[]>('/admin/forms')
}

async function copy(form: FormSummary) {
  try {
    await navigator.clipboard.writeText(link(form))
    copied.value = form.id
  } catch {
    window.prompt('Copy the link', link(form))
  }
}

async function remove(form: FormSummary) {
  const lost = form.entries ? ` Its ${form.entries} ${form.entries === 1 ? 'entry goes' : 'entries go'} with it, for good.` : ''
  if (!confirm(`Delete the form "${form.name}"?${lost}`)) return
  error.value = ''
  try {
    await api.del(`/admin/forms/${form.id}`)
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(load)
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Forms</h1>
      <div class="sub">
        Pages anyone with the link can fill in
        <HelpTip
          text="Nobody needs to sign in to fill a form in. Each entry is kept with its form and moves through the form's own statuses, such as New, In review and Done. Administrators see entries, and so do the profiles each form names."
          label="Help for forms"
        />
      </div>
    </div>
    <router-link class="btn btn-primary" to="/admin/forms/new">New Form</router-link>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-if="forms.length" class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr><th>Name</th><th>Entries</th><th>Link</th><th>Status</th><th>Actions</th></tr>
        </thead>
        <tbody>
          <tr v-for="form in forms" :key="form.id">
            <td><router-link :to="`/admin/forms/${form.id}`">{{ form.name }}</router-link></td>
            <td data-label="Entries"><router-link :to="`/entries/${form.id}`">{{ form.entries }}</router-link></td>
            <td data-label="Link"><a :href="`/f/${form.slug}`" target="_blank" rel="noopener">/f/{{ form.slug }}</a></td>
            <td data-label="Status">
              <span class="badge rounded-pill" :class="form.isActive ? 'text-bg-success' : 'bg-body-secondary text-body-secondary'">
                {{ form.isActive ? 'Open' : 'Closed' }}
              </span>
            </td>
            <td class="right">
              <div class="btn-row" style="justify-content: flex-end">
                <button class="btn btn-outline-secondary" @click="copy(form)">{{ copied === form.id ? 'Copied' : 'Copy link' }}</button>
                <router-link class="btn btn-outline-secondary" :to="`/admin/forms/${form.id}`">Edit</router-link>
                <button class="btn btn-outline-danger" @click="remove(form)">Delete</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
  <div v-else class="empty">No forms yet.</div>
</template>
