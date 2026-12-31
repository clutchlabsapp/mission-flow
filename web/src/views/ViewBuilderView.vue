<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { session } from '../session'
import FieldPicker, { type FieldOption } from '../components/FieldPicker.vue'
import HelpTip from '../components/HelpTip.vue'
import ViewBody from '../components/ViewBody.vue'
import FilterRows from '../components/FilterRows.vue'
import { useUnsavedGuard } from '../unsaved'
import { blankView, formDetail, valueType } from '../types'
import type {
  AggregateFunction, FieldDef, FormSummary, ObjectDetail, SavedView, ViewDef, ViewLayout, ViewResult, ViewVisibility,
} from '../types'
import { t } from '../i18n'
import SaveBar from '../components/SaveBar.vue'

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
  { value: 'count', label: t('viewBuilder.countWithAValue') },
  { value: 'sum', label: t('common.sum') },
  { value: 'avg', label: t('common.average') },
  { value: 'min', label: t('common.smallest') },
  { value: 'max', label: t('common.largest') },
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
    NUMBER_TYPES.includes(valueType(f) ?? 'number')))
const canAddGrouping = computed(() => definition.value.summarizeBy.length < 2)

/// The layouts a view can take. A view of form entries is a table: its
/// entries are not records to drag or edit.
const layouts = computed<{ value: ViewLayout; label: string }[]>(() => [
  { value: 'table', label: t('viewBuilder.layoutTable') },
  ...(definition.value.form ? [] : [
    { value: 'kanban' as const, label: t('viewBuilder.layoutKanban') },
    { value: 'calendar' as const, label: t('viewBuilder.layoutCalendar') },
    { value: 'grid' as const, label: t('viewBuilder.layoutGrid') },
  ]),
])
const layout = computed(() => definition.value.layout ?? 'table')
/// What a kanban can make its columns from, and a calendar put records on.
const picklistFields = computed(() => comparableFields.value.filter((f) =>
  valueType(f) === 'picklist' && schema.value?.fieldAccess[f.apiName] !== 'hidden'))
const dateFields = computed(() => comparableFields.value.filter((f) =>
  ['date', 'datetime'].includes(valueType(f) ?? '') && schema.value?.fieldAccess[f.apiName] !== 'hidden'))
/// A calendar's end is the same kind of date as its start.
const endFields = computed(() => {
  const start = dateFields.value.find((f) => f.apiName === definition.value.layoutField)
  return dateFields.value.filter((f) => f.apiName !== start?.apiName && valueType(f) === valueType(start))
})

/** A kanban, calendar or grid draws records, so it doesn't summarize. */
function changeLayout(value: ViewLayout) {
  const d = definition.value
  d.layout = value === 'table' ? undefined : value
  d.endField = undefined
  d.layoutField = value === 'kanban' ? picklistFields.value[0]?.apiName
    : value === 'calendar' ? dateFields.value[0]?.apiName : undefined
  if (value !== 'table') {
    d.summarizeBy = []
    d.aggregates = []
  }
}

function changeLayoutField(value: string) {
  definition.value.layoutField = value
  if (!endFields.value.some((f) => f.apiName === definition.value.endField)) definition.value.endField = undefined
}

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
  schema.value = formDetail(fields, t('common.entriesOf', { name: forms.value.find((f) => f.id === id)?.name ?? t('common.form') }))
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

function addFilter() {
  definition.value.filters.push({ field: comparableFields.value[0]?.apiName ?? '', op: 'eq', value: '' })
}

function addSort() {
  definition.value.sorts.push({ field: comparableFields.value[0]?.apiName ?? '', direction: 'asc' })
}

/** The preview run with more of the query, such as a calendar's days. */
const previewWith = (extra: URLSearchParams) => api.post<ViewResult>(`/views/preview?${extra}`, definition.value)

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
    <h1>{{ isNew ? t('common.newViewTitle') : t('viewBuilder.editView') }}</h1>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="runPreview">{{ t('viewBuilder.refreshPreview') }}</button>
      <button class="btn btn-primary" :disabled="!name || !definition.columns.length" @click="save">{{ t('common.save') }}</button>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div class="builder-split">
  <div class="builder-main">
  <div class="card"><div class="card-body">
    <div class="grid cols-2">
      <div class="field">
        <label for="view-name">{{ t('viewBuilder.viewName') }} <span class="req">*</span></label>
        <input id="view-name" class="form-control" v-model="name" type="text" />
      </div>
      <div class="field">
        <label for="view-source">{{ t('viewBuilder.reads') }}</label>
        <select id="view-source" class="form-select" :value="source" @change="changeSource(($event.target as HTMLSelectElement).value)">
          <optgroup :label="t('common.records')">
            <option v-for="o in session.objects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
          </optgroup>
          <optgroup v-if="forms.length" :label="t('nav.page.entries')">
            <option v-for="f in forms" :key="f.id" :value="`form:${f.id}`">{{ t('common.entriesOf', { name: f.name }) }}</option>
          </optgroup>
        </select>
      </div>
    </div>
    <div v-if="definition.form" class="field">
      <label for="view-rows">
        {{ t('viewBuilder.oneLinePer') }}
        <HelpTip
          :text="t('viewBuilder.entryShowsEachEntry')"
          :label="t('viewBuilder.helpForOneLine')"
        />
      </label>
      <select id="view-rows" class="form-select" :value="definition.form.rows ?? ''" @change="changeRows(($event.target as HTMLSelectElement).value)">
        <option value="">{{ t('viewBuilder.entry') }}</option>
        <option v-for="q in repeats" :key="q.apiName" :value="q.apiName">{{ t('viewBuilder.rowOf', { label: q.label }) }}</option>
      </select>
    </div>
    <div class="field">
      <label for="view-description">{{ t('common.description') }}</label>
      <input id="view-description" class="form-control" v-model="description" type="text" />
    </div>

    <p v-if="definition.form" class="help muted">
      {{ t('viewBuilder.onlyAdministratorsAndThe') }}
    </p>
    <div class="grid cols-2">
      <div class="field">
        <label for="view-who-can-see-it">
          {{ t('common.whoCanSeeIt') }}
          <HelpTip
            :text="t('viewBuilder.onlyMeKeepsThe')"
            :label="t('viewBuilder.helpForVisibility')"
          />
        </label>
        <select id="view-who-can-see-it" class="form-select" v-model="visibility">
          <option value="private">{{ t('common.onlyMe') }}</option>
          <option value="shared">{{ t('common.everyone') }}</option>
          <option value="profiles">{{ t('common.chosenProfiles') }}</option>
        </select>
      </div>
      <div v-if="visibility === 'profiles'" class="field">
        <label>{{ t('nav.admin.profiles') }}</label>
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
        {{ t('viewBuilder.openThisViewFirst') }}
        <HelpTip
          :text="t('viewBuilder.oneViewPerObject')"
          :label="t('viewBuilder.helpForDefaultView')"
        />
      </label>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      {{ t('common.columns') }}
      <HelpTip
        :text="t('viewBuilder.searchToAddA')"
        :label="t('viewBuilder.helpForColumns')"
      />
    </div>
    <FieldPicker v-model="definition.columns" :options="columnOptions" />
  </div></div>

  <div v-if="!definition.form" class="card"><div class="card-body">
    <div class="section-title">
      {{ t('viewBuilder.layout') }}
      <HelpTip :text="t('viewBuilder.layoutHelp')" :label="t('viewBuilder.helpForLayout')" />
    </div>
    <div class="grid cols-2">
      <div class="field">
        <label for="view-layout">{{ t('viewBuilder.showRecordsAs') }}</label>
        <select id="view-layout" class="form-select" :value="layout" @change="changeLayout(($event.target as HTMLSelectElement).value as ViewLayout)">
          <option v-for="l in layouts" :key="l.value" :value="l.value">{{ l.label }}</option>
        </select>
      </div>
      <div v-if="layout === 'kanban'" class="field">
        <label for="view-layout-field">{{ t('viewBuilder.columnsFrom') }}</label>
        <select v-if="picklistFields.length" id="view-layout-field" class="form-select" :value="definition.layoutField" @change="changeLayoutField(($event.target as HTMLSelectElement).value)">
          <option v-for="f in picklistFields" :key="f.apiName" :value="f.apiName">{{ f.label }}</option>
        </select>
        <p v-else class="help muted">{{ t('viewBuilder.noPicklistFields') }}</p>
      </div>
      <div v-if="layout === 'calendar'" class="field">
        <label for="view-layout-field">{{ t('viewBuilder.startsOn') }}</label>
        <select v-if="dateFields.length" id="view-layout-field" class="form-select" :value="definition.layoutField" @change="changeLayoutField(($event.target as HTMLSelectElement).value)">
          <option v-for="f in dateFields" :key="f.apiName" :value="f.apiName">{{ f.label }}</option>
        </select>
        <p v-else class="help muted">{{ t('viewBuilder.noDateFields') }}</p>
      </div>
      <div v-if="layout === 'calendar' && dateFields.length" class="field">
        <label for="view-end-field">{{ t('viewBuilder.endsOn') }}</label>
        <select id="view-end-field" class="form-select" :value="definition.endField ?? ''" @change="definition.endField = ($event.target as HTMLSelectElement).value || undefined">
          <option value="">{{ t('viewBuilder.noEnd') }}</option>
          <option v-for="f in endFields" :key="f.apiName" :value="f.apiName">{{ f.label }}</option>
        </select>
      </div>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      {{ t('viewBuilder.filters') }}
      <HelpTip
        :text="t('viewBuilder.filtersCombineWithAnd')"
        :label="t('viewBuilder.helpForFilters')"
      />
    </div>
    <FilterRows v-model="definition.filters" :fields="comparableFields" />
    <p v-if="encryptedLabels.length" class="help muted">
      {{ t('viewBuilder.areEncryptedSoThey', { count: encryptedLabels.length, encryptedLabels: encryptedLabels.join(', ') }) }}
    </p>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="addFilter">{{ t('common.addFilter') }}</button>
      <input
        class="form-control"
        v-model="definition.filterLogic as string"
        type="text"
        :placeholder="t('viewBuilder.filterLogicEG')"
        style="max-width: 280px"
      />
    </div>
  </div></div>

  <div v-if="layout === 'table'" class="card"><div class="card-body">
    <div class="section-title">
      {{ t('viewBuilder.summarize') }}
      <HelpTip
        :text="t('viewBuilder.addTotalWorksOut')"
        :label="t('viewBuilder.helpForSummarize')"
      />
    </div>
    <div v-for="(_, index) in definition.summarizeBy" :key="index" class="toolbar">
      <span class="badge rounded-pill bg-body-secondary text-body-secondary">{{ index === 0 ? t('viewBuilder.summarizeBy') : t('viewBuilder.thenBy') }}</span>
      <select class="form-select" v-model="definition.summarizeBy[index]" style="max-width: 220px">
        <option v-for="field in comparableFields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
        <option v-if="!definition.form" value="ownerId">{{ t('common.owner') }}</option>
      </select>
      <button class="btn btn-outline-secondary" @click="definition.summarizeBy.splice(index, 1)">{{ t('common.remove') }}</button>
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
      <button class="btn btn-outline-secondary" @click="definition.aggregates.splice(index, 1)">{{ t('common.remove') }}</button>
    </div>

    <div class="btn-row">
      <button class="btn btn-outline-secondary" :disabled="!canAddGrouping" @click="addGrouping">{{ t('viewBuilder.addGrouping') }}</button>
      <button class="btn btn-outline-secondary" @click="addAggregate">{{ t('viewBuilder.addTotal') }}</button>
      <label v-if="definition.summarizeBy.length" style="display: flex; gap: 6px; margin: 0 0 0 12px; color: var(--text)">
        <input class="form-check-input" v-model="definition.showRows" type="checkbox" />
        {{ t('viewBuilder.keepTheRecordsOn') }}
      </label>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      {{ t('viewBuilder.sortLimit') }}
      <HelpTip
        :text="t('viewBuilder.rowLimitCapsHow')"
        :label="t('viewBuilder.helpForSortAnd')"
      />
    </div>
    <div v-for="(sort, index) in definition.sorts" :key="index" class="toolbar">
      <select class="form-select" v-model="sort.field" :aria-label="t('viewBuilder.sortField')" style="max-width: 200px">
        <option v-for="field in comparableFields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
      </select>
      <select class="form-select" v-model="sort.direction" :aria-label="t('viewBuilder.sortDirection')" style="max-width: 140px">
        <option value="asc">{{ t('viewBuilder.ascending') }}</option>
        <option value="desc">{{ t('viewBuilder.descending') }}</option>
      </select>
      <button class="btn btn-outline-secondary" @click="definition.sorts.splice(index, 1)">{{ t('common.remove') }}</button>
    </div>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="addSort">{{ t('viewBuilder.addSort') }}</button>
      <label for="view-row-limit" style="margin: 0 0 0 12px">{{ t('viewBuilder.rowLimit') }}</label>
      <input id="view-row-limit" class="form-control" v-model.number="definition.rowLimit" type="number" min="1" max="5000" style="max-width: 120px" />
    </div>
  </div></div>

  <SaveBar :disabled="!name || !definition.columns.length" @save="save" />
  </div>

  <!-- Reachable by keyboard, since a long preview scrolls on its own. -->
  <aside class="builder-preview card" tabindex="0" :aria-label="t('common.preview')"><div class="card-body">
    <div class="section-title">
      {{ t('common.preview') }}<template v-if="preview"> {{ t('viewBuilder.recordS', { count: preview.page.total }) }}</template>
      <span v-if="previewing" class="muted" style="margin-left: 6px">{{ t('viewBuilder.updating') }}</span>
    </div>
    <ViewBody v-if="preview" :result="preview" :schema="schema" :link-records="false" :editable="false" :fetch="previewWith" />
    <div v-else class="empty">{{ t('viewBuilder.pickAtLeastOne') }}</div>
  </div></aside>
  </div>
</template>
