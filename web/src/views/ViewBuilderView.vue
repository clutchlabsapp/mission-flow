<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { session } from '../session'
import HelpTip from '../components/HelpTip.vue'
import ViewTable from '../components/ViewTable.vue'
import { useUnsavedGuard } from '../unsaved'
import { blankView } from '../types'
import type {
  AggregateFunction, FilterOperator, ObjectDetail, SavedView, ViewDef, ViewResult, ViewVisibility,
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

const { markSaved } = useUnsavedGuard(() => ({
  name: name.value,
  description: description.value,
  definition: definition.value,
  visibility: visibility.value,
  visibleToProfiles: visibleToProfiles.value,
  isDefault: isDefault.value,
}))
/// Grouping and totals happen in the database, so a calculated field — worked
/// out per record after the read — cannot be used for either.
const storedFields = computed(() => availableFields.value.filter((f) => f.type !== 'formula'))
const numberFields = computed(() =>
  storedFields.value.filter((f) => ['number', 'currency', 'percent'].includes(f.type)))
const canAddGrouping = computed(() => definition.value.summarizeBy.length < 2)

async function loadObject(apiName: string) {
  if (!apiName) return
  schema.value = await api.get<ObjectDetail>(`/metadata/objects/${apiName}`)
}

async function load() {
  profiles.value = session.user?.isAdmin ? await api.get('/admin/profiles') : []
  if (isNew.value) {
    const object = (route.query.object as string) || session.objects[0]?.apiName || ''
    definition.value = blankView(object)
    await loadObject(object)
    definition.value.columns = availableFields.value.slice(0, 4).map((f) => f.apiName)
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
  await loadObject(view.definition.objectApiName)
  markSaved()
}

async function changeObject(apiName: string) {
  definition.value.objectApiName = apiName
  await loadObject(apiName)
  definition.value.columns = availableFields.value.slice(0, 4).map((f) => f.apiName)
  definition.value.filters = []
  definition.value.sorts = []
  definition.value.summarizeBy = []
  definition.value.aggregates = []
}

function addGrouping() {
  definition.value.summarizeBy.push(storedFields.value[0]?.apiName ?? '')
}

function addAggregate() {
  definition.value.aggregates.push({ function: 'sum', field: numberFields.value[0]?.apiName ?? null })
}

/** Count works on any field; the rest need a number to work on. */
function onAggregateFunction(index: number) {
  const aggregate = definition.value.aggregates[index]
  const fields = aggregate.function === 'count' ? storedFields.value : numberFields.value
  if (!aggregate.field || !fields.some((f) => f.apiName === aggregate.field)) {
    aggregate.field = fields[0]?.apiName ?? null
  }
}

function toggleProfile(id: string, checked: boolean) {
  const set = new Set(visibleToProfiles.value)
  checked ? set.add(id) : set.delete(id)
  visibleToProfiles.value = [...set]
}

function toggleColumn(apiName: string, checked: boolean) {
  const columns = new Set(definition.value.columns)
  checked ? columns.add(apiName) : columns.delete(apiName)
  definition.value.columns = availableFields.value.map((f) => f.apiName).filter((f) => columns.has(f))
}

function addFilter() {
  definition.value.filters.push({ field: availableFields.value[0]?.apiName ?? '', op: 'eq', value: '' })
}

function addSort() {
  definition.value.sorts.push({ field: availableFields.value[0]?.apiName ?? '', direction: 'asc' })
}

async function runPreview() {
  if (!definition.value.objectApiName || !definition.value.columns.length) {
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
      <button @click="runPreview">Refresh preview</button>
      <button class="primary" :disabled="!name || !definition.columns.length" @click="save">Save</button>
    </div>
  </div>

  <div v-if="error" class="banner error">{{ error }}</div>

  <div class="builder-split">
  <div class="builder-main">
  <div class="card">
    <div class="grid cols-2">
      <div class="field">
        <label>View name <span class="req">*</span></label>
        <input v-model="name" type="text" />
      </div>
      <div class="field">
        <label>Object</label>
        <select :value="definition.objectApiName" @change="changeObject(($event.target as HTMLSelectElement).value)">
          <option v-for="o in session.objects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
        </select>
      </div>
    </div>
    <div class="field">
      <label>Description</label>
      <input v-model="description" type="text" />
    </div>

    <div class="grid cols-2">
      <div class="field">
        <label>
          Who can see it
          <HelpTip
            text="**Only me** keeps the view to yourself. **Everyone** shows it to anyone who can read the object. **Chosen profiles** shows it to the profiles you tick. Administrators can see every view."
            label="Help for visibility"
          />
        </label>
        <select v-model="visibility">
          <option value="private">Only me</option>
          <option value="shared">Everyone</option>
          <option value="profiles">Chosen profiles</option>
        </select>
      </div>
      <div v-if="visibility === 'profiles'" class="field">
        <label>Profiles</label>
        <label v-for="profile in profiles" :key="profile.id" style="display: flex; gap: 6px; color: var(--text)">
          <input
            type="checkbox"
            :checked="visibleToProfiles.includes(profile.id)"
            @change="toggleProfile(profile.id, ($event.target as HTMLInputElement).checked)"
          />
          {{ profile.name }}
        </label>
      </div>
    </div>

    <div v-if="session.user?.isAdmin" class="field">
      <label style="display: flex; gap: 6px; color: var(--text)">
        <input v-model="isDefault" type="checkbox" :disabled="visibility === 'private'" />
        Open this view first on the object's list screen
        <HelpTip
          text="One view per object can be the default. A private view cannot be one, because nobody else could open it."
          label="Help for default view"
        />
      </label>
    </div>
  </div>

  <div class="card">
    <div class="section-title">Columns</div>
    <div class="grid cols-3">
      <label v-for="field in availableFields" :key="field.apiName" style="display: flex; gap: 6px; color: var(--text)">
        <input
          type="checkbox"
          :checked="definition.columns.includes(field.apiName)"
          @change="toggleColumn(field.apiName, ($event.target as HTMLInputElement).checked)"
        />
        {{ field.label }}
      </label>
    </div>
  </div>

  <div class="card">
    <div class="section-title">
      Filters
      <HelpTip
        text="Filters combine with AND unless you write filter logic below, which refers to each filter by its number: `1 AND (2 OR 3)`. A view only ever shows records the person running it is allowed to see. [Views](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/views.md)"
        label="Help for Filters"
      />
    </div>
    <div v-for="(filter, index) in definition.filters" :key="index" class="toolbar">
      <span class="pill">{{ index + 1 }}</span>
      <select v-model="filter.field" style="max-width: 200px">
        <option v-for="field in availableFields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
      </select>
      <select v-model="filter.op" style="max-width: 160px">
        <option v-for="op in operators" :key="op.value" :value="op.value">{{ op.label }}</option>
      </select>
      <input
        v-if="filter.op !== 'isNull' && filter.op !== 'notNull'"
        v-model="filter.value as string"
        type="text"
        style="max-width: 220px"
      />
      <button @click="definition.filters.splice(index, 1)">Remove</button>
    </div>
    <div class="btn-row">
      <button @click="addFilter">Add filter</button>
      <input
        v-model="definition.filterLogic as string"
        type="text"
        placeholder="Filter logic, e.g. 1 AND (2 OR 3)"
        style="max-width: 280px"
      />
    </div>
  </div>

  <div class="card">
    <div class="section-title">
      Summarize
      <HelpTip
        text="Summarizing groups the records and works out a figure for each group — a count, a sum, an average. Group by up to two fields. Calculated fields are worked out per record after the read, so they cannot be grouped or totalled. [Views](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/views.md)"
        label="Help for Summarize"
      />
    </div>
    <div v-for="(_, index) in definition.summarizeBy" :key="index" class="toolbar">
      <span class="pill">{{ index === 0 ? 'Summarize by' : 'then by' }}</span>
      <select v-model="definition.summarizeBy[index]" style="max-width: 220px">
        <option v-for="field in storedFields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
      </select>
      <button @click="definition.summarizeBy.splice(index, 1)">Remove</button>
    </div>

    <div v-for="(aggregate, index) in definition.aggregates" :key="`a${index}`" class="toolbar">
      <select v-model="aggregate.function" style="max-width: 160px" @change="onAggregateFunction(index)">
        <option v-for="fn in aggregateFunctions" :key="fn.value" :value="fn.value">{{ fn.label }}</option>
      </select>
      <select v-model="aggregate.field as string" style="max-width: 220px">
        <option
          v-for="field in (aggregate.function === 'count' ? storedFields : numberFields)"
          :key="field.apiName"
          :value="field.apiName"
        >
          {{ field.label }}
        </option>
      </select>
      <button @click="definition.aggregates.splice(index, 1)">Remove</button>
    </div>

    <div class="btn-row">
      <button :disabled="!canAddGrouping" @click="addGrouping">Add grouping</button>
      <button :disabled="!definition.summarizeBy.length" @click="addAggregate">Add total</button>
      <label v-if="definition.summarizeBy.length" style="display: flex; gap: 6px; margin: 0 0 0 12px; color: var(--text)">
        <input v-model="definition.showRows" type="checkbox" />
        Keep the records on screen under each group
      </label>
    </div>
  </div>

  <div class="card">
    <div class="section-title">
      Sort &amp; limit
      <HelpTip
        text="Row limit caps how many rows the view returns per page, and Export CSV exports the rows shown — so raise it before exporting everything. Formula fields cannot be sorted, because there is no stored column behind them."
        label="Help for Sort and limit"
      />
    </div>
    <div v-for="(sort, index) in definition.sorts" :key="index" class="toolbar">
      <select v-model="sort.field" style="max-width: 200px">
        <option v-for="field in availableFields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
      </select>
      <select v-model="sort.direction" style="max-width: 140px">
        <option value="asc">Ascending</option>
        <option value="desc">Descending</option>
      </select>
      <button @click="definition.sorts.splice(index, 1)">Remove</button>
    </div>
    <div class="btn-row">
      <button @click="addSort">Add sort</button>
      <label style="margin: 0 0 0 12px">Row limit</label>
      <input v-model.number="definition.rowLimit" type="number" min="1" max="5000" style="max-width: 120px" />
    </div>
  </div>

  </div>

  <aside class="builder-preview card">
    <div class="section-title">
      Preview<template v-if="preview"> ({{ preview.page.total }} record(s))</template>
      <span v-if="previewing" class="muted" style="margin-left: 6px">updating…</span>
    </div>
    <ViewTable v-if="preview" :result="preview" :schema="schema" :link-records="false" />
    <div v-else class="empty">Pick at least one column to see a preview.</div>
  </aside>
  </div>
</template>
