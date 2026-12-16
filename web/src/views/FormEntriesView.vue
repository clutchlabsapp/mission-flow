<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import FieldValue from '../components/FieldValue.vue'
import { session } from '../session'
import type { FieldDef, FormEntry, FormSummary } from '../types'

const route = useRoute()
const form = ref<FormSummary | null>(null)
const entries = ref<FormEntry[]>([])
const total = ref(0)
const page = ref(1)
const status = ref('')
const open = ref<FormEntry | null>(null)
const error = ref('')
const pageSize = 50
// The names of the records lookup answers point at, by id.
const labels = ref<Record<string, string>>({})
const refFor = (field: FieldDef, value: unknown) =>
  field.type === 'reference' && typeof value === 'string' ? { id: value, label: labels.value[value] ?? value } : null

const questions = computed<FieldDef[]>(() => form.value?.definition.sections.flatMap((s) => s.fields) ?? [])
/** The table shows the first few short answers; the rest are one click away. */
const columns = computed(() => questions.value.filter((q) => q.type !== 'repeat' && q.type !== 'textarea').slice(0, 3))
const pages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

/** Answers to questions since removed are still shown, as text. */
function answers(entry: FormEntry): { field: FieldDef; value: unknown }[] {
  const known = questions.value.map((field) => ({ field, value: entry.data[field.apiName] }))
  const asked = new Set(questions.value.map((q) => q.apiName))
  const removed = Object.entries(entry.data)
    .filter(([key]) => !asked.has(key))
    .map(([key, value]) => ({
      field: { apiName: key, label: `${key} (removed question)`, type: 'text' } as FieldDef,
      value: typeof value === 'object' ? JSON.stringify(value) : value,
    }))
  return [...known, ...removed]
}

const when = (iso: string) => new Date(iso).toLocaleString()

/// Loading a form or its entries can fail, and signing out ends the page
/// mid-load: the route's id goes as the app moves to the sign-in page.
/// Either way the page says what went wrong rather than leaving it in the
/// browser console.
async function loadForm() {
  const id = route.params.id
  if (!id) return
  error.value = ''
  try {
    form.value = await api.get<FormSummary>(`/entry-forms/${id}`)
  } catch (e) {
    form.value = null
    error.value = (e as Error).message
    return
  }
  page.value = 1
  status.value = ''
  await loadEntries()
}

async function loadEntries() {
  const id = route.params.id
  if (!id) return
  error.value = ''
  const query = new URLSearchParams({ page: String(page.value), pageSize: String(pageSize) })
  if (status.value) query.set('status', status.value)
  try {
    const result = await api.get<{ entries: FormEntry[]; total: number; labels: Record<string, string> }>(`/entry-forms/${id}/entries?${query}`)
    entries.value = result.entries
    labels.value = result.labels ?? {}
    total.value = result.total
    if (open.value) open.value = result.entries.find((e) => e.id === open.value!.id) ?? null
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function move(entry: FormEntry, next: string) {
  error.value = ''
  try {
    const saved = await api.patch<FormEntry>(`/entry-forms/${route.params.id}/entries/${entry.id}`, { status: next })
    Object.assign(entry, saved)
  } catch (e) {
    error.value = (e as Error).message
    await loadEntries()
  }
}

async function remove(entry: FormEntry) {
  if (!confirm('Delete this entry for good? Nothing keeps a copy.')) return
  error.value = ''
  try {
    await api.del(`/entry-forms/${route.params.id}/entries/${entry.id}`)
    open.value = null
    await loadEntries()
  } catch (e) {
    error.value = (e as Error).message
  }
}

function filter(next: string) {
  status.value = next
  page.value = 1
  loadEntries()
}

function turn(delta: number) {
  page.value = Math.min(Math.max(page.value + delta, 1), pages.value)
  loadEntries()
}

watch(() => route.params.id, loadForm, { immediate: true })
</script>

<template>
  <div v-if="!form && error" class="alert alert-danger">{{ error }}</div>
  <template v-if="form">
    <div class="page-header">
      <div>
        <div class="sub"><router-link to="/entries">Form entries</router-link></div>
        <h1>{{ form.name }}</h1>
        <div class="sub">{{ total }} {{ total === 1 ? 'entry' : 'entries' }}{{ status ? ` with status ${status}` : '' }}</div>
      </div>
      <div class="btn-row">
        <a class="btn btn-outline-secondary" :href="`/f/${form.slug}`" target="_blank" rel="noopener">Open the form</a>
        <router-link v-if="session.user?.isAdmin" class="btn btn-outline-secondary" :to="`/admin/forms/${form.id}`">Edit form</router-link>
        <router-link class="btn btn-outline-secondary" :to="`/views/new?form=${form.id}`">Report on entries</router-link>
      </div>
    </div>

    <div v-if="error" class="alert alert-danger">{{ error }}</div>

    <div class="btn-row filters" role="group" aria-label="Show entries by status">
      <button class="btn" :class="status === '' ? 'btn-primary' : 'btn-outline-secondary'" @click="filter('')">All</button>
      <button
        v-for="s in form.definition.statuses" :key="s"
        class="btn" :class="status === s ? 'btn-primary' : 'btn-outline-secondary'"
        @click="filter(s)"
      >{{ s }}</button>
    </div>

    <div v-if="entries.length" class="card"><div class="card-body">
      <div class="table-wrap">
        <table class="table table-hover align-middle stack">
          <thead>
            <tr>
              <th>Sent</th>
              <th v-for="c in columns" :key="c.apiName">{{ c.label }}</th>
              <th>Status</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="entry in entries" :key="entry.id" :class="{ 'table-active': open?.id === entry.id }">
              <td data-label="Sent" class="nowrap">{{ when(entry.submittedAt) }}</td>
              <td v-for="c in columns" :key="c.apiName" :data-label="c.label">
                <FieldValue :field="c" :value="entry.data[c.apiName]" :reference="refFor(c, entry.data[c.apiName])" />
              </td>
              <td data-label="Status">
                <select class="form-select status" :value="entry.status" :aria-label="`Status of the entry sent ${when(entry.submittedAt)}`"
                  @change="move(entry, ($event.target as HTMLSelectElement).value)">
                  <option v-for="s in form.definition.statuses" :key="s" :value="s">{{ s }}</option>
                  <option v-if="!form.definition.statuses.includes(entry.status)" :value="entry.status">{{ entry.status }}</option>
                </select>
              </td>
              <td class="right">
                <button class="btn btn-outline-secondary" @click="open = open?.id === entry.id ? null : entry">
                  {{ open?.id === entry.id ? 'Close' : 'View' }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="pages > 1" class="btn-row pager">
        <button class="btn btn-outline-secondary" :disabled="page === 1" @click="turn(-1)">Previous</button>
        <span class="muted">Page {{ page }} of {{ pages }}</span>
        <button class="btn btn-outline-secondary" :disabled="page === pages" @click="turn(1)">Next</button>
      </div>
    </div></div>
    <div v-else class="empty">{{ status ? `No entries with status ${status}.` : 'No entries yet.' }}</div>

    <div v-if="open" class="card"><div class="card-body">
      <div class="section-title">Entry sent {{ when(open.submittedAt) }}</div>
      <dl class="answers">
        <template v-for="a in answers(open)" :key="a.field.apiName">
          <dt>{{ a.field.label }}</dt>
          <dd><FieldValue :field="a.field" :value="a.value" :reference="refFor(a.field, a.value)" :labels="labels" full /></dd>
        </template>
      </dl>
      <div class="btn-row">
        <span class="muted">Status: {{ open.status }}<template v-if="open.updatedAt">, changed {{ when(open.updatedAt) }}</template></span>
        <button v-if="session.user?.isAdmin" class="btn btn-outline-danger" @click="remove(open)">Delete entry</button>
      </div>
    </div></div>
  </template>
</template>

<style scoped>
.filters { margin-bottom: 16px; flex-wrap: wrap; }
.status { min-width: 140px; }
.nowrap { white-space: nowrap; }
.pager { justify-content: center; margin-top: 12px; }
.answers { display: grid; grid-template-columns: minmax(140px, 1fr) 3fr; gap: 8px 20px; margin-bottom: 16px; }
.answers dt { font-weight: 500; color: var(--muted); }
.answers dd { margin: 0; }
@media (max-width: 720px) {
  .answers { grid-template-columns: 1fr; }
  .answers dd { margin-bottom: 8px; }
}
</style>
