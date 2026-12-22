<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import CheckedOnlyNote from './CheckedOnlyNote.vue'
import FieldValue from './FieldValue.vue'
import { groupLabel } from '../groups'
import { nextSort, sortShown } from '../columnSort'
import type { ColumnSort, FieldDef, ObjectDetail, RecordDTO, ViewAggregate, ViewGroup, ViewResult } from '../types'
import { t } from '../i18n'

/// `linkRecords` needs a stated default: Vue turns an absent boolean prop into
/// `false`, not `undefined`, so a default of "on unless asked otherwise" has to
/// be written down or every caller that stays quiet loses its record links.
const props = withDefaults(
  defineProps<{
    result: ViewResult
    schema: ObjectDetail | null
    linkRecords?: boolean
    /// Headers sort on click — the list screens; a dashboard tile or a preview does not.
    sortable?: boolean
    sort?: ColumnSort | null
  }>(),
  { linkRecords: true, sortable: false, sort: null },
)

/// A header clicked to sort. The caller decides what that means — re-running
/// the view with that order — so the table only reports which column.
const emit = defineEmits<{ sort: [field: string] }>()

const definition = computed(() => props.result.definition)
/// A view of a form's entries: its lines are not records to open, and have
/// no owner.
const isForm = computed(() => !!definition.value.form)
const links = computed(() => props.linkRecords && !isForm.value)
const isSummarized = computed(() => definition.value.summarizeBy.length > 0)
/// Groups alone, with no records underneath.
const groupsOnly = computed(() => isSummarized.value && !definition.value.showRows)

function field(apiName: string): FieldDef | undefined {
  return props.schema?.schema.fields.find((f) => f.apiName === apiName)
}

function label(apiName: string): string {
  return field(apiName)?.label ?? apiName
}

const AGGREGATE_WORDS: Record<string, string> = {
  count: t('viewTable.count'), sum: t('viewTable.sumOf'), avg: t('viewTable.average'), min: t('viewTable.smallest'), max: t('viewTable.largest'),
}

function aggregateLabel(aggregate: ViewAggregate): string {
  if (!aggregate.field) return t('viewTable.records')
  if (aggregate.function === 'count') return t('viewTable.filledIn', { field: label(aggregate.field) })
  return `${AGGREGATE_WORDS[aggregate.function]} ${label(aggregate.field)}`
}

/// Every group already shows its record count, so a plain Count aggregate
/// would print the same number twice.
const shownAggregates = computed(() => definition.value.aggregates.filter((a) => a.field))

/// Totals of a column on screen sit under it, a row per kind of total;
/// the rest read as badges.
const FOOT_ORDER: ViewAggregate['function'][] = ['sum', 'avg', 'min', 'max', 'count']
const FOOT_WORDS: Record<string, string> = { sum: t('viewTable.sum'), avg: t('viewTable.average'), min: t('viewTable.smallest'), max: t('viewTable.largest'), count: t('viewTable.filledIn2') }
const shownColumns = computed(() => new Set(props.result.columns.map((c) => c.apiName)))
const footAggregates = computed(() => shownAggregates.value.filter((a) => shownColumns.value.has(a.field!)))
const badgeAggregates = computed(() => shownAggregates.value.filter((a) => !shownColumns.value.has(a.field!)))
const footFunctions = computed(() => FOOT_ORDER.filter((fn) => footAggregates.value.some((a) => a.function === fn)))

function footAggregate(column: FieldDef, fn: string): ViewAggregate | undefined {
  return footAggregates.value.find((a) => a.field === column.apiName && a.function === fn)
}

function aggregateKey(aggregate: ViewAggregate): string {
  return aggregate.field ? `${aggregate.function}:${aggregate.field}` : aggregate.function
}

/** A total reads as the field it came from: money as money, counts as whole numbers. */
function formatAggregate(group: ViewGroup, aggregate: ViewAggregate): string {
  const value = group.values[aggregateKey(aggregate)]
  if (value === null || value === undefined) return '—'
  const type = aggregate.field ? field(aggregate.field)?.type : undefined
  if (aggregate.function === 'count') return String(Math.round(value))
  if (type === 'currency') {
    return new Intl.NumberFormat(undefined, { style: 'currency', currency: 'USD' }).format(value)
  }
  if (type === 'percent') return `${round(value)}%`
  return round(value)
}

function round(value: number): string {
  return Number.isInteger(value) ? String(value) : value.toFixed(2)
}

/** The group's own heading: "Won" or "Won · Austin". */
function groupHeading(group: ViewGroup): string {
  return groupLabel(group.keys, definition.value.summarizeBy, props.schema, props.result.labels)
}

/// What the server can order the whole view by: not an encrypted field, and
/// not a column from a related record. Those sort in the page instead.
function sortsInDatabase(column: FieldDef): boolean {
  // A form's entries are sorted whole on the server, row fields included.
  if (isForm.value) return column.type !== 'repeat'
  return !column.apiName.includes('.') && !column.encrypted
}

/// A column the database cannot order, sorted here over the rows on screen.
/// It shows its own order on top of the view's, so the page stays the same
/// rows — only their order changes.
const shownSort = ref<ColumnSort | null>(null)
const shownColumn = computed(() =>
  shownSort.value ? props.result.columns.find((c) => c.apiName === shownSort.value!.field) ?? null : null,
)
// A new order from the database, or a column that has gone, ends it.
watch(() => props.sort, () => { shownSort.value = null })
watch(() => props.result.columns, () => { if (!shownColumn.value) shownSort.value = null })

/// The order in effect: a column sorted on the page, a header clicked, or
/// else the view's own first sort.
const activeSort = computed<ColumnSort | null>(() =>
  shownSort.value ?? props.sort ?? definition.value.sorts[0] ?? null,
)

function clickHeader(column: FieldDef) {
  if (!props.sortable) return
  if (sortsInDatabase(column)) {
    shownSort.value = null
    emit('sort', column.apiName)
  } else {
    shownSort.value = nextSort(column.apiName, shownSort.value)
  }
}

function shown(records: RecordDTO[]): RecordDTO[] {
  if (!shownSort.value || !shownColumn.value) return records
  return sortShown(records, shownColumn.value, shownSort.value.direction)
}

/// Sorting in the page only reorders what is loaded; the header says so
/// before it is clicked, and the footnote after.
function headerTitle(column: FieldDef): string | undefined {
  if (!props.sortable || sortsInDatabase(column)) return undefined
  return t('viewTable.sortsOnlyTheRecords')
}

function arrow(column: FieldDef): string {
  if (activeSort.value?.field !== column.apiName) return ''
  return activeSort.value.direction === 'asc' ? '▲' : '▼'
}

function ariaSort(column: FieldDef): 'ascending' | 'descending' | undefined {
  if (activeSort.value?.field !== column.apiName) return undefined
  return activeSort.value.direction === 'asc' ? 'ascending' : 'descending'
}

const shownNote = computed(() => {
  const label = shownColumn.value?.label ?? ''
  const shownCount = isSummarized.value
    ? (props.result.summary?.groups ?? []).reduce((n, g) => n + g.records.length, 0)
    : props.result.page.records.length
  const total = props.result.page.total
  return shownCount < total
    ? `* ${label} sorts only the ${shownCount} records shown here, not all ${total}.`
    : `* ${label} is sorted on this page; all ${total} records are shown, so the order is complete.`
})

function recordLink(id: string): string {
  return `/o/${definition.value.objectApiName}/${id}`
}
</script>

<template>
  <CheckedOnlyNote v-if="result.page.checkedOnly" :checked="result.page.checkedOnly" />
  <!-- One row per group: no records read, so nothing to expand. -->
  <div v-if="groupsOnly" class="table-wrap">
    <table class="table table-hover align-middle">
      <thead>
        <tr>
          <th v-for="name in definition.summarizeBy" :key="name">{{ label(name) }}</th>
          <th>{{ t('viewTable.records') }}</th>
          <th v-for="aggregate in shownAggregates" :key="aggregateKey(aggregate)" class="right">
            {{ aggregateLabel(aggregate) }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(group, index) in result.summary?.groups ?? []" :key="index">
          <td v-for="(key, level) in group.keys" :key="level">{{ groupHeading({ ...group, keys: [key] }) }}</td>
          <td>{{ group.count }}</td>
          <td v-for="aggregate in shownAggregates" :key="aggregateKey(aggregate)" class="right">
            {{ formatAggregate(group, aggregate) }}
          </td>
        </tr>
      </tbody>
      <tfoot v-if="result.summary">
        <tr>
          <td :colspan="definition.summarizeBy.length"><strong>{{ t('viewTable.total') }}</strong></td>
          <td><strong>{{ result.summary.total.count }}</strong></td>
          <td v-for="aggregate in shownAggregates" :key="aggregateKey(aggregate)" class="right">
            <strong>{{ formatAggregate(result.summary.total, aggregate) }}</strong>
          </td>
        </tr>
      </tfoot>
    </table>
  </div>

  <!-- Records under their group headings. -->
  <template v-else-if="isSummarized">
    <div v-for="(group, index) in result.summary?.groups ?? []" :key="index" class="view-group">
      <div class="view-group-header">
        <strong>{{ groupHeading(group) }}</strong>
        <span class="muted">{{ t('viewTable.recordS', { count: group.count }) }}</span>
        <span class="spacer"></span>
        <span v-for="aggregate in badgeAggregates" :key="aggregateKey(aggregate)" class="badge rounded-pill bg-body text-body-secondary">
          {{ aggregateLabel(aggregate) }}: {{ formatAggregate(group, aggregate) }}
        </span>
      </div>
      <div class="table-wrap">
        <table class="table table-hover align-middle stack">
          <thead>
            <tr>
              <th
                v-for="column in result.columns"
                :key="column.apiName"
                :class="{ sortable }"
                :title="headerTitle(column)"
                :aria-sort="ariaSort(column)"
                :tabindex="sortable ? 0 : undefined"
                @click="clickHeader(column)"
                @keydown.enter="clickHeader(column)"
              >
                {{ column.label }}
                <span v-if="arrow(column)" class="sort-arrow">{{ arrow(column) }}<template v-if="shownSort?.field === column.apiName">*</template></span>
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="record in shown(group.records)" :key="record.id">
              <td v-for="(column, position) in result.columns" :key="column.apiName" :data-label="column.label">
                <router-link v-if="position === 0 && links" :to="recordLink(record.id)">
                  <FieldValue :field="column" :value="record.data[column.apiName]" :reference="record.references[column.apiName]" />
                </router-link>
                <FieldValue v-else :field="column" :value="record.data[column.apiName]" :reference="record.references[column.apiName]" />
              </td>
            </tr>
          </tbody>
          <tfoot v-if="group && footFunctions.length" class="view-foot">
            <tr v-for="fn in footFunctions" :key="fn">
              <td v-for="column in result.columns" :key="column.apiName" :data-label="column.label"><span v-if="footAggregate(column, fn)"><span class="foot-fn">{{ FOOT_WORDS[fn] }}</span> <strong>{{ formatAggregate(group, footAggregate(column, fn)!) }}</strong></span></td>
            </tr>
          </tfoot>
        </table>
      </div>
      <div v-if="group.records.length < group.count" class="muted group-note">
        {{ t('viewTable.showingOfRaiseThe', { count: group.records.length, count2: group.count }) }}
      </div>
    </div>
    <div v-if="result.summary" class="view-group-header total-row">
      <strong>{{ t('viewTable.total') }}</strong>
      <span class="muted">{{ t('viewTable.recordS', { count: result.summary.total.count }) }}</span>
      <span class="spacer"></span>
      <span v-for="aggregate in shownAggregates" :key="aggregateKey(aggregate)" class="badge rounded-pill bg-body text-body-secondary">
        {{ aggregateLabel(aggregate) }}: {{ formatAggregate(result.summary.total, aggregate) }}
      </span>
    </div>
    <div v-if="shownColumn" class="muted group-note">{{ shownNote }}</div>
  </template>

  <!-- A plain list. -->
  <template v-else-if="result.page.records.length">
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th
              v-for="column in result.columns"
              :key="column.apiName"
              :class="{ sortable }"
              :title="headerTitle(column)"
              :aria-sort="ariaSort(column)"
              :tabindex="sortable ? 0 : undefined"
              @click="clickHeader(column)"
              @keydown.enter="clickHeader(column)"
            >
              {{ column.label }}
              <span v-if="arrow(column)" class="sort-arrow">{{ arrow(column) }}<template v-if="shownSort?.field === column.apiName">*</template></span>
            </th>
            <th v-if="!isForm">{{ t('viewTable.owner') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="record in shown(result.page.records)" :key="record.id">
            <td v-for="(column, position) in result.columns" :key="column.apiName" :data-label="column.label">
              <router-link v-if="position === 0 && links" :to="recordLink(record.id)">
                <FieldValue :field="column" :value="record.data[column.apiName]" :reference="record.references[column.apiName]" />
              </router-link>
              <FieldValue v-else :field="column" :value="record.data[column.apiName]" :reference="record.references[column.apiName]" />
            </td>
            <td v-if="!isForm" class="muted" data-label="Owner">{{ record.ownerName ?? '—' }}</td>
          </tr>
        </tbody>
        <tfoot v-if="result.summary && footFunctions.length" class="view-foot">
          <tr v-for="fn in footFunctions" :key="fn">
            <td v-for="column in result.columns" :key="column.apiName" :data-label="column.label"><span v-if="footAggregate(column, fn)"><span class="foot-fn">{{ FOOT_WORDS[fn] }}</span> <strong>{{ formatAggregate(result.summary.total, footAggregate(column, fn)!) }}</strong></span></td>
            <td v-if="!isForm"></td>
          </tr>
        </tfoot>
      </table>
    </div>
    <div v-if="result.summary && badgeAggregates.length" class="view-group-header total-row">
      <strong>{{ t('viewTable.total') }}</strong>
      <span class="spacer"></span>
      <span v-for="aggregate in badgeAggregates" :key="aggregateKey(aggregate)" class="badge rounded-pill bg-body text-body-secondary">
        {{ aggregateLabel(aggregate) }}: {{ formatAggregate(result.summary.total, aggregate) }}
      </span>
    </div>
    <div v-if="shownColumn" class="muted group-note">{{ shownNote }}</div>
  </template>

  <div v-else class="empty">{{ t('viewTable.noRecordsMatched') }}</div>
</template>
