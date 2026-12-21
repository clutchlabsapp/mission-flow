<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import FieldValue from '../components/FieldValue.vue'
import LookupInput from '../components/LookupInput.vue'
import { session } from '../session'
import type { EntryPayment, FieldDef, FormEntry, FormSummary } from '../types'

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

// An open entry's payments, when its form takes them.
const payments = ref<EntryPayment[]>([])
const refunding = ref(false)
watch(open, async (entry) => {
  payments.value = []
  if (!entry || !form.value?.definition.payment) return
  try {
    const full = await api.get<{ payments?: EntryPayment[] }>(`/entry-forms/${route.params.id}/entries/${entry.id}`)
    payments.value = full.payments ?? []
  } catch (e) {
    error.value = (e as Error).message
  }
})
const paymentWords: Record<EntryPayment['status'], string> = {
  created: 'Starting', pending: 'Waiting for payment', completed: 'Paid', failed: 'Failed', cancelled: 'Cancelled',
  expired: 'Expired', mismatch: 'Needs a look', refunded: 'Refunded',
}
const paymentTone = (s: EntryPayment['status']) =>
  s === 'completed' ? 'success' : s === 'mismatch' ? 'danger' : s === 'pending' || s === 'created' ? 'warning' : 'secondary'
async function refund(entry: FormEntry, p: EntryPayment) {
  if (!confirm(`Refund ${p.amount} ${p.currency} in full? The payment service gives it back to the payer.`)) return
  refunding.value = true
  error.value = ''
  try {
    payments.value = await api.post<EntryPayment[]>(
      `/entry-forms/${route.params.id}/entries/${entry.id}/payments/${p.id}/refund`, {})
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    refunding.value = false
  }
}

/** Entries ticked for one PDF, by id, across pages. */
const selected = ref(new Set<string>())
const allTicked = computed(() => entries.value.length > 0 && entries.value.every((e) => selected.value.has(e.id)))
function tick(id: string, on: boolean) {
  const next = new Set(selected.value)
  if (on) next.add(id)
  else next.delete(id)
  selected.value = next
}
function tickPage(on: boolean) {
  const next = new Set(selected.value)
  for (const e of entries.value) {
    if (on) next.add(e.id)
    else next.delete(e.id)
  }
  selected.value = next
}
const printing = ref(false)
async function printSelected() {
  error.value = ''
  printing.value = true
  try {
    await api.download('POST', `/entry-forms/${route.params.id}/entries/pdf`, { ids: [...selected.value] }, 'entries.pdf')
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    printing.value = false
  }
}
const pdfLink = (entry: FormEntry) => `/api/entry-forms/${route.params.id}/entries/${entry.id}/pdf`

/** Saving an entry's PDF to a record: which object, which record. */
const saveTo = ref<{ object: string; recordId: string | null } | null>(null)
const saved = ref<{ object: string; recordId: string } | null>(null)
function startSave() {
  saved.value = null
  saveTo.value = { object: session.objects[0]?.apiName ?? '', recordId: null }
}
async function savePDF(entry: FormEntry) {
  const target = saveTo.value
  if (!target?.recordId) return
  error.value = ''
  try {
    await api.post(`/entry-forms/${route.params.id}/entries/${entry.id}/pdf/save`, { object: target.object, recordId: target.recordId })
    saved.value = { object: target.object, recordId: target.recordId }
    saveTo.value = null
  } catch (e) {
    error.value = (e as Error).message
  }
}
watch(open, () => { saveTo.value = null; saved.value = null })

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
  selected.value = new Set()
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
    const saved = await api.patch<FormEntry | null>(`/entry-forms/${route.params.id}/entries/${entry.id}`, { status: next })
    // Nothing back means the new status took the entry out of the
    // viewer's access rules.
    if (saved) Object.assign(entry, saved)
    else await loadEntries()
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
      <div v-if="selected.size" class="btn-row selection">
        <span>{{ selected.size }} {{ selected.size === 1 ? 'entry' : 'entries' }} ticked</span>
        <button class="btn btn-primary" :disabled="printing" @click="printSelected">{{ printing ? 'Making the PDF…' : 'Download as one PDF' }}</button>
        <button class="btn btn-outline-secondary" @click="selected = new Set()">Clear</button>
      </div>
      <div class="table-wrap">
        <table class="table table-hover align-middle stack">
          <thead>
            <tr>
              <th class="tick"><input class="form-check-input" type="checkbox" :checked="allTicked" aria-label="Tick every entry on this page"
                @change="tickPage(($event.target as HTMLInputElement).checked)" /></th>
              <th>Sent</th>
              <th v-for="c in columns" :key="c.apiName">{{ c.label }}</th>
              <th>Status</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="entry in entries" :key="entry.id" :class="{ 'table-active': open?.id === entry.id }">
              <td class="tick"><input class="form-check-input" type="checkbox" :checked="selected.has(entry.id)"
                :aria-label="`Tick the entry sent ${when(entry.submittedAt)}`" @change="tick(entry.id, ($event.target as HTMLInputElement).checked)" /></td>
              <td data-label="Sent" class="nowrap">{{ when(entry.submittedAt) }}</td>
              <td v-for="c in columns" :key="c.apiName" :data-label="c.label">
                <FieldValue :field="c" :value="entry.data[c.apiName]" :reference="refFor(c, entry.data[c.apiName])" />
              </td>
              <td data-label="Status">
                <span v-if="entry.access !== 'edit'">{{ entry.status }}</span>
                <select v-else class="form-select status" :value="entry.status" :aria-label="`Status of the entry sent ${when(entry.submittedAt)}`"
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
      <div v-for="p in payments" :key="p.id" class="payment">
        <div class="section-title">
          Payment
          <span :class="`badge rounded-pill bg-${paymentTone(p.status)}-subtle text-${paymentTone(p.status)}-emphasis`">{{ paymentWords[p.status] }}</span>
        </div>
        <p>
          {{ p.amount }} {{ p.currency }}
          <span v-if="p.externalId" class="muted">· the service's id <code>{{ p.externalId }}</code></span>
        </p>
        <div v-if="p.error" class="alert alert-warning">{{ p.error }}</div>
        <details>
          <summary class="muted small">What happened</summary>
          <ul class="small steps">
            <li v-for="(s, n) in p.steps" :key="n">{{ when(s.at) }}: {{ paymentWords[s.status as EntryPayment['status']] ?? s.status }}<template v-if="s.note">, {{ s.note }}</template></li>
          </ul>
        </details>
        <button v-if="p.canRefund" class="btn btn-outline-danger" :disabled="refunding" @click="refund(open, p)">Refund</button>
      </div>
      <div class="btn-row">
        <span class="muted">Status: {{ open.status }}<template v-if="open.updatedAt">, changed {{ when(open.updatedAt) }}</template></span>
        <a class="btn btn-outline-secondary" :href="pdfLink(open)" download>Download PDF</a>
        <button v-if="!saveTo && open.access === 'edit'" class="btn btn-outline-secondary" @click="startSave">Save PDF to a record</button>
        <button v-if="session.user?.isAdmin" class="btn btn-outline-danger" @click="remove(open)">Delete entry</button>
      </div>
      <div v-if="saveTo" class="save-to">
        <div class="field">
          <label for="save-object">Type of record</label>
          <select id="save-object" class="form-select" v-model="saveTo.object" @change="saveTo.recordId = null">
            <option v-for="o in session.objects" :key="o.apiName" :value="o.apiName">{{ o.label }}</option>
          </select>
        </div>
        <div class="field">
          <label for="save-record">Record</label>
          <LookupInput :key="saveTo.object" v-model="saveTo.recordId" :reference-to="saveTo.object" input-id="save-record" />
        </div>
        <div class="btn-row">
          <button class="btn btn-primary" :disabled="!saveTo.recordId" @click="savePDF(open)">Save PDF</button>
          <button class="btn btn-outline-secondary" @click="saveTo = null">Cancel</button>
        </div>
      </div>
      <p v-if="saved" class="muted saved">
        Saved to the record's files. <router-link :to="`/o/${saved.object}/${saved.recordId}`">Open the record</router-link>
      </p>
    </div></div>
  </template>
</template>

<style scoped>
.filters { margin-bottom: 16px; flex-wrap: wrap; }
.payment { margin: 8px 0 16px; padding-top: 12px; border-top: 1px solid var(--bs-border-color); }
.payment .badge { margin-left: 6px; font-weight: 500; }
.steps { margin: 6px 0 10px; padding-left: 18px; }
.status { min-width: 140px; }
.nowrap { white-space: nowrap; }
.pager { justify-content: center; margin-top: 12px; }
.selection { align-items: center; margin-bottom: 12px; }
.tick { width: 36px; }
.save-to { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 0 16px; align-items: end; margin-top: 16px; }
.saved { margin: 12px 0 0; }
.answers { display: grid; grid-template-columns: minmax(140px, 1fr) 3fr; gap: 8px 20px; margin-bottom: 16px; }
.answers dt { font-weight: 500; color: var(--muted); }
.answers dd { margin: 0; }
@media (max-width: 720px) {
  .answers { grid-template-columns: 1fr; }
  .answers dd { margin-bottom: 8px; }
}
</style>
