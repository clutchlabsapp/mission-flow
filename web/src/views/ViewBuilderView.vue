<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { session } from '../session'
import FieldPicker, { type FieldOption } from '../components/FieldPicker.vue'
import HelpTip from '../components/HelpTip.vue'
import ViewTable from '../components/ViewTable.vue'
import { DATE_OPERATORS, isDateField, needsDays, takesValue } from '../dateFilters'
import { useUnsavedGuard } from '../unsaved'
import { blankView, formDetail } from '../types'
import type {
  AggregateFunction, FieldDef, FilterOperator, FormSummary, ObjectDetail, SavedView, ViewDef, ViewResult, ViewVisibility,
} from '../types'

const route = useRoute()
const router = useRouter()

const name = ref('')
const description = ref('')
const definition = ref<ViewDef>(blankView(''))
const visibility = ref<ViewVisibility>('private')
const visibleToProfiles = ref<string[]>([])
const isDefault = ref(false)
const profiles = ref<{ id: string; name: string }[]>([])
const schema = ref<ObjectDetail | null>(null)
/** The objects this one's lookups point at, for related columns. */
const relatedSchemas = ref<Record<string, ObjectDetail>>({})
/** The forms an administrator can report on the entries of. */
const forms = ref<FormSummary[]>([])
const preview = ref<ViewResult | null>(null)
const error = ref('')
const previewing = ref(false)

// A group always shows how many records it holds, so plain Count is not
// offered — counting a *field* (how many have a value) is a different question.
const aggregateFunctions: { value: AggregateFunction; label: string }[] = [
  { value: 'count', label: 'Count with a value' },
  { value: 'sum', label: 'Sum' },
  { value: 'avg', label: 'Average' },
  { value: 'min', label: 'Smallest' },
  { value: 'max', label: 'Largest' },
]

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
/** The form whose entries the view reads, if it reads one. */
const form = computed(() => forms.value.find((f) => f.id === definition.value.form?.id) ?? null)
/** What the source picker shows: an object's name, or form: and its id. */
const source = computed(() => (definition.value.form ? `form:${definition.value.form.id}` : definition.value.objectApiName))
/** A form's repeating questions, each of which can have a line per row. */
const repeats = computed(() => form.value?.definition.sections.flatMap((s) => s.fields).filter((q) => q.type === 'repeat') ?? [])

const { markSaved } = useUnsavedGuard(() => ({
  name: name.value,
  description: description.value,
  definition: definition.value,
  visibility: visibility.value,
  visibleToProfiles: visibleToProfiles.value,
  isDefault: isDefault.value,
}))
/// What a view can filter, sort, group and total by. A calculated field
/// counts: the server works it out for each record when a view uses it. An
/// encrypted value is stored differently every time, so there is nothing to
/// compare or order by: such fields can be columns, nothing more. A repeating
/// section has no one value; a view of a form shows a line per row instead.
const comparableFields = computed(() => availableFields.value.filter((f) => !f.encrypted && f.type !== 'repeat'))
const encryptedLabels = computed(() => availableFields.value.filter((f) => f.encrypted).map((f) => f.label))
const NUMBER_TYPES = ['number', 'currency', 'percent']
/// A calculated field that does not say what it gives may give numbers.
const numberFields = computed(() =>
  comparableFields.value.filter((f) =>
    NUMBER_TYPES.includes(f.type) || (f.type === 'formula' && (!f.formulaReturnType || NUMBER_TYPES.includes(f.formulaReturnType)))))
const canAddGrouping = computed(() => definition.value.summarizeBy.length < 2)

/// Own fields, then each lookup's fields under the lookup's name. A related
/// column is display only, so formulas and further lookups are left out —
/// the server would refuse both.
const columnOptions = computed<FieldOption[]>(() => {
  const own = availableFields.value.map((f) => ({ value: f.apiName, label: f.label }))
  if (definition.value.form) return own
  const related = availableFields.value
    .filter((f) => f.type === 'reference' && f.referenceTo && relatedSchemas.value[f.referenceTo])
    .flatMap((lookup) => {
      const target = relatedSchemas.value[lookup.referenceTo!]
      return target.schema.fields
        .filter((f) => f.type !== 'formula' && f.type !== 'reference' && target.fieldAccess[f.apiName] !== 'hidden')
        .map((f) => ({ value: `${lookup.apiName}.${f.apiName}`, label: f.label, group: lookup.label }))
    })
  return [...own, ...related]
})

async function loadObject(apiName: string) {
  if (!apiName) return
  schema.value = await api.get<ObjectDetail>(`/metadata/objects/${apiName}`)
  const targets = new Set(
    schema.value.schema.fields
      .filter((f) => f.type === 'reference' && f.referenceTo && schema.value!.fieldAccess[f.apiName] !== 'hidden')
      .map((f) => f.referenceTo!),
  )
  const loaded: Record<string, ObjectDetail> = {}
  await Promise.all([...targets].map(async (target) => {
    // An object this user cannot read simply offers no related columns.
    try { loaded[target] = await api.get<ObjectDetail>(`/metadata/objects/${target}`) } catch { /* skip */ }
  }))
  relatedSchemas.value = loaded
}

/** The fields a view of the form's entries can use, with a line per row
 *  of rows if set. */
async function loadForm(id: string, rows?: string) {
  const fields = await api.get<FieldDef[]>(`/views/form-fields?${new URLSearchParams({ form: id, rows: rows ?? '' })}`)
  schema.value = formDetail(fields, `${forms.value.find((f) => f.id === id)?.name ?? 'Form'} entries`)
  relatedSchemas.value = {}
}

async function load() {
  profiles.value = session.user?.isAdmin ? await api.get('/admin/profiles') : []
  forms.value = await api.get<FormSummary[]>('/entry-forms')
  if (isNew.value) {
    const fromForm = route.query.form as string | undefined
    if (fromForm) {
      await changeSource(`form:${fromForm}`)
    } else {
      const object = (route.query.object as string) || session.objects[0]?.apiName || ''
      definition.value = blankView(object)
      await loadObject(object)
      definition.value.columns = availableFields.value.slice(0, 4).map((f) => f.apiName)
    }
    markSaved()
    return
  }
  const view = await api.get<SavedView>(`/views/${route.params.id}`)
  name.value = view.name
  description.value = view.description ?? ''
  definition.value = view.definition
  visibility.value = view.visibility
  visibleToProfiles.value = view.visibleToProfiles
  isDefault.value = view.isDefault
  if (view.definition.form) await loadForm(view.definition.form.id, view.definition.form.rows)
  else await loadObject(view.definition.objectApiName)
  markSaved()
}

/** Picks what the view reads: an object, or form: and a form's id. */
async function changeSource(value: string) {
  if (!value.startsWith('form:')) return changeObject(value)
  definition.value = { ...blankView(''), form: { id: value.slice(5) } }
  await loadForm(value.slice(5))
  definition.value.columns = availableFields.value.slice(0, 4).map((f) => f.apiName)
  isDefault.value = false
}

/** A line per entry, or per row of a repeating question: what no longer
 *  exists is dropped, and the new row fields are offered. */
async function changeRows(rows: string) {
  if (!definition.value.form) return
  definition.value.form = { ...definition.value.form, rows: rows || undefined }
  await loadForm(definition.value.form.id, rows)
  const known = new Set(availableFields.value.map((f) => f.apiName))
  const d = definition.value
  d.columns = d.columns.filter((c) => known.has(c))
  for (const f of availableFields.value) if (rows && f.apiName.startsWith(`${rows}.`) && !d.columns.includes(f.apiName)) d.columns.push(f.apiName)
  d.filters = d.filters.filter((f) => known.has(f.field))
  d.sorts = d.sorts.filter((f) => known.has(f.field))
  d.summarizeBy = d.summarizeBy.filter((f) => known.has(f))
  d.aggregates = d.aggregates.filter((a) => !a.field || known.has(a.field))
}

async function changeObject(apiName: string) {
  definition.value.objectApiName = apiName
  definition.value.form = undefined
  await loadObject(apiName)
  definition.value.columns = availableFields.value.slice(0, 4).map((f) => f.apiName)
  definition.value.filters = []
  definition.value.sorts = []
  definition.value.summarizeBy = []
  definition.value.aggregates = []
}

function addGrouping() {
  definition.value.summarizeBy.push(comparableFields.value[0]?.apiName ?? '')
}

/** A new total starts on the first number column shown, which it sits under. */
function addAggregate() {
  const field = numberFields.value.find((f) => definition.value.columns.includes(f.apiName)) ?? numberFields.value[0]
  definition.value.aggregates.push({ function: 'sum', field: field?.apiName ?? null })
}

/** Count works on any field; the rest need a number to work on. */
function onAggregateFunction(index: number) {
  const aggregate = definition.value.aggregates[index]
  const fields = aggregate.function === 'count' ? comparableFields.value : numberFields.value
  if (!aggregate.field || !fields.some((f) => f.apiName === aggregate.field)) {
    aggregate.field = fields[0]?.apiName ?? null
  }
}

function toggleProfile(id: string, checked: boolean) {
  const set = new Set(visibleToProfiles.value)
  checked ? set.add(id) : set.delete(id)
  visibleToProfiles.value = [...set]
}

/** The operators a filter on this field may use: dates can also compare with today. */
function operatorsFor(name: string) {
  const field = availableFields.value.find((f) => f.apiName === name)
  return isDateField(field) ? [...operators, ...DATE_OPERATORS] : operators
}

/** A new field keeps the operator only if it still offers it. */
function onFilterField(index: number) {
  const filter = definition.value.filters[index]
  if (!operatorsFor(filter.field).some((o) => o.value === filter.op)) filter.op = 'eq'
}

/** Days start at 30; the other date operators have no value. */
function onFilterOp(index: number) {
  const filter = definition.value.filters[index]
  if (needsDays(filter.op)) filter.value = typeof filter.value === 'number' ? filter.value : 30
  else if (!takesValue(filter.op)) filter.value = undefined
  else if (typeof filter.value === 'number') filter.value = ''
}

function addFilter() {
  definition.value.filters.push({ field: comparableFields.value[0]?.apiName ?? '', op: 'eq', value: '' })
}

function addSort() {
  definition.value.sorts.push({ field: comparableFields.value[0]?.apiName ?? '', direction: 'asc' })
}

async function runPreview() {
  if ((!definition.value.objectApiName && !definition.value.form) || !definition.value.columns.length) {
    preview.value = null
    return
  }
  error.value = ''
  previewing.value = true
  try {
    preview.value = await api.post<ViewResult>('/views/preview', definition.value)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    previewing.value = false
  }
}

// The preview sits beside the form, so it follows the definition as it is
// edited — after a pause, so typing a filter value doesn't fire a query per key.
let previewTimer: ReturnType<typeof setTimeout> | undefined
watch(definition, () => {
  clearTimeout(previewTimer)
  previewTimer = setTimeout(runPreview, 500)
}, { deep: true })
onBeforeUnmount(() => clearTimeout(previewTimer))

async function save() {
  error.value = ''
  try {
    const body = {
      name: name.value,
      description: description.value,
      definition: definition.value,
      visibility: visibility.value,
      visibleToProfiles: visibleToProfiles.value,
      isDefault: isDefault.value,
    }
    const saved = isNew.value
      ? await api.post<SavedView>('/views', body)
      : await api.patch<SavedView>(`/views/${route.params.id}`, body)
    markSaved()
    router.push(`/views/${saved.id}`)
  } catch (e) {
    error.value = (e as Error).message
  }
}

watch(() => route.params.id, load, { immediate: true })
</script>

<template>
  <div class="page-header">
    <h1>{{ isNew ? 'New View' : 'Edit View' }}</h1>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="runPreview">Refresh preview</button>
      <button class="btn btn-primary" :disabled="!name || !definition.columns.length" @click="save">Save</button>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div class="builder-split">
  <div class="builder-main">
  <div class="card"><div class="card-body">
    <div class="grid cols-2">
      <div class="field">
        <label>View name <span class="req">*</span></label>
        <input class="form-control" v-model="name" type="text" />
      </div>
      <div class="field">
        <label for="view-source">Reads</label>
        <select id="view-source" class="form-select" :value="source" @change="changeSource(($event.target as HTMLSelectElement).value)">
          <optgroup label="Records">
            <option v-for="o in session.objects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
          </optgroup>
          <optgroup v-if="forms.length" label="Form entries">
            <option v-for="f in forms" :key="f.id" :value="`form:${f.id}`">{{ f.name }} entries</option>
          </optgroup>
        </select>
      </div>
    </div>
    <div v-if="definition.form" class="field">
      <label for="view-rows">
        One line per
        <HelpTip
          text="**Entry** shows each entry once. A repeating question shows each of its rows on a line of its own, with the entry's answers beside it, so you can filter, group and total the rows: loaves by product across every order. An entry with no rows still shows once. [Views over form entries](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/views.md#views-over-form-entries)"
          label="Help for One line per"
        />
      </label>
      <select id="view-rows" class="form-select" :value="definition.form.rows ?? ''" @change="changeRows(($event.target as HTMLSelectElement).value)">
        <option value="">Entry</option>
        <option v-for="q in repeats" :key="q.apiName" :value="q.apiName">Row of {{ q.label }}</option>
      </select>
    </div>
    <div class="field">
      <label>Description</label>
      <input class="form-control" v-model="description" type="text" />
    </div>

    <p v-if="definition.form" class="help muted">
      Form entries are for administrators, so only administrators can open this view, whoever it is shared with.
    </p>
    <div class="grid cols-2">
      <div class="field">
        <label>
          Who can see it
          <HelpTip
            text="**Only me** keeps the view to yourself. **Everyone** shows it to anyone who can read the object. **Chosen profiles** shows it to the profiles you tick. Administrators can see every view."
            label="Help for visibility"
          />
        </label>
        <select class="form-select" v-model="visibility">
          <option value="private">Only me</option>
          <option value="shared">Everyone</option>
          <option value="profiles">Chosen profiles</option>
        </select>
      </div>
      <div v-if="visibility === 'profiles'" class="field">
        <label>Profiles</label>
        <label v-for="profile in profiles" :key="profile.id" style="display: flex; gap: 6px; color: var(--text)">
          <input
            class="form-check-input"
            type="checkbox"
            :checked="visibleToProfiles.includes(profile.id)"
            @change="toggleProfile(profile.id, ($event.target as HTMLInputElement).checked)"
          />
          {{ profile.name }}
        </label>
      </div>
    </div>

    <div v-if="session.user?.isAdmin && !definition.form" class="field">
      <label style="display: flex; gap: 6px; color: var(--text)">
        <input class="form-check-input" v-model="isDefault" type="checkbox" :disabled="visibility === 'private'" />
        Open this view first on the object's list screen
        <HelpTip
          text="One view per object can be the default. A private view cannot be one, because nobody else could open it."
          label="Help for default view"
        />
      </label>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      Columns
      <HelpTip
        text="Search to add a column; drag a column, or use its arrows, to change the order. Fields from a related record — a Transaction's **Person › Email** — can be shown, but not filtered, sorted or grouped on."
        label="Help for Columns"
      />
    </div>
    <FieldPicker v-model="definition.columns" :options="columnOptions" />
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      Filters
      <HelpTip
        text="Filters combine with AND unless you write filter logic below, which refers to each filter by its number: `1 AND (2 OR 3)`. Date fields can also compare with today, such as *is in the next 30 days*, so the view keeps up by itself. A view only ever shows records the person running it is allowed to see. [Views](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/views.md)"
        label="Help for Filters"
      />
    </div>
    <div v-for="(filter, index) in definition.filters" :key="index" class="toolbar">
      <span class="badge rounded-pill bg-body-secondary text-body-secondary">{{ index + 1 }}</span>
      <select class="form-select" v-model="filter.field" style="max-width: 200px" @change="onFilterField(index)">
        <option v-for="field in comparableFields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
      </select>
      <select class="form-select" v-model="filter.op" style="max-width: 190px" @change="onFilterOp(index)">
        <option v-for="op in operatorsFor(filter.field)" :key="op.value" :value="op.value">{{ op.label }}</option>
      </select>
      <template v-if="needsDays(filter.op)">
        <input
          class="form-control"
          v-model.number="filter.value as number"
          type="number"
          min="0"
          max="3660"
          step="1"
          aria-label="Number of days"
          style="max-width: 100px"
        />
        <span class="muted">days</span>
      </template>
      <input
        class="form-control"
        v-else-if="takesValue(filter.op)"
        v-model="filter.value as string"
        type="text"
        style="max-width: 220px"
      />
      <button class="btn btn-outline-secondary" @click="definition.filters.splice(index, 1)">Remove</button>
    </div>
    <p v-if="encryptedLabels.length" class="help muted">
      {{ encryptedLabels.join(', ') }} {{ encryptedLabels.length === 1 ? 'is' : 'are' }} encrypted, so
      {{ encryptedLabels.length === 1 ? 'it is' : 'they are' }} not listed here or under sorting and grouping:
      encrypted fields cannot be filtered, sorted or grouped on. They can still be columns.
    </p>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="addFilter">Add filter</button>
      <input
        class="form-control"
        v-model="definition.filterLogic as string"
        type="text"
        placeholder="Filter logic, e.g. 1 AND (2 OR 3)"
        style="max-width: 280px"
      />
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      Summarize
      <HelpTip
        text="**Add total** works out a sum, average, smallest or largest value of a number field, over the whole table and, once grouped, for each group. A total of a column on screen shows under that column. **Add grouping** groups the records by up to two fields. Calculated fields can be grouped and totalled too; the server works them out over up to 20,000 matching records, and the view warns when more matched. [Views](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/views.md#summarizing)"
        label="Help for Summarize"
      />
    </div>
    <div v-for="(_, index) in definition.summarizeBy" :key="index" class="toolbar">
      <span class="badge rounded-pill bg-body-secondary text-body-secondary">{{ index === 0 ? 'Summarize by' : 'then by' }}</span>
      <select class="form-select" v-model="definition.summarizeBy[index]" style="max-width: 220px">
        <option v-for="field in comparableFields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
      </select>
      <button class="btn btn-outline-secondary" @click="definition.summarizeBy.splice(index, 1)">Remove</button>
    </div>

    <div v-for="(aggregate, index) in definition.aggregates" :key="`a${index}`" class="toolbar">
      <select class="form-select" v-model="aggregate.function" style="max-width: 160px" @change="onAggregateFunction(index)">
        <option v-for="fn in aggregateFunctions" :key="fn.value" :value="fn.value">{{ fn.label }}</option>
      </select>
      <select class="form-select" v-model="aggregate.field as string" style="max-width: 220px">
        <option
          v-for="field in (aggregate.function === 'count' ? comparableFields : numberFields)"
          :key="field.apiName"
          :value="field.apiName"
        >
          {{ field.label }}
        </option>
      </select>
      <button class="btn btn-outline-secondary" @click="definition.aggregates.splice(index, 1)">Remove</button>
    </div>

    <div class="btn-row">
      <button class="btn btn-outline-secondary" :disabled="!canAddGrouping" @click="addGrouping">Add grouping</button>
      <button class="btn btn-outline-secondary" @click="addAggregate">Add total</button>
      <label v-if="definition.summarizeBy.length" style="display: flex; gap: 6px; margin: 0 0 0 12px; color: var(--text)">
        <input class="form-check-input" v-model="definition.showRows" type="checkbox" />
        Keep the records on screen under each group
      </label>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      Sort &amp; limit
      <HelpTip
        text="Row limit caps how many rows the view returns per page, and Export CSV exports the rows shown — so raise it before exporting everything. Sorting by a calculated field works it out over up to 20,000 matching records."
        label="Help for Sort and limit"
      />
    </div>
    <div v-for="(sort, index) in definition.sorts" :key="index" class="toolbar">
      <select class="form-select" v-model="sort.field" style="max-width: 200px">
        <option v-for="field in comparableFields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
      </select>
      <select class="form-select" v-model="sort.direction" style="max-width: 140px">
        <option value="asc">Ascending</option>
        <option value="desc">Descending</option>
      </select>
      <button class="btn btn-outline-secondary" @click="definition.sorts.splice(index, 1)">Remove</button>
    </div>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="addSort">Add sort</button>
      <label style="margin: 0 0 0 12px">Row limit</label>
      <input class="form-control" v-model.number="definition.rowLimit" type="number" min="1" max="5000" style="max-width: 120px" />
    </div>
  </div></div>

  </div>

  <aside class="builder-preview card"><div class="card-body">
    <div class="section-title">
      Preview<template v-if="preview"> ({{ preview.page.total }} record(s))</template>
      <span v-if="previewing" class="muted" style="margin-left: 6px">updating…</span>
    </div>
    <ViewTable v-if="preview" :result="preview" :schema="schema" :link-records="false" />
    <div v-else class="empty">Pick at least one column to see a preview.</div>
  </div></aside>
  </div>
</template>
