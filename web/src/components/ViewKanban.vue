<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api } from '../api'
import { saveChanges } from '../saveRecord'
import FieldValue from './FieldValue.vue'
import { kanbanColumns, moveCard, type KanbanColumn } from '../kanban'
import type { FieldDef, ObjectDetail, RecordDTO, ViewResult } from '../types'
import { t } from '../i18n'

/// A kanban board: a column per choice of the view's picklist. Someone who
/// may edit a record drags its card to another column, or picks one from its
/// Move to list, which changes that field through the normal save.
const props = withDefaults(defineProps<{
  result: ViewResult
  schema: ObjectDetail | null
  linkRecords?: boolean
  /** Off in the builder's preview, where nothing is changed. */
  editable?: boolean
  /** Moves a card some other way than saving its record, such as a plugin
   *  screen's handler. Resolves with the record as it now is, if known. */
  mover?: (record: RecordDTO, field: string, to: string | null) => Promise<RecordDTO | null>
}>(), { linkRecords: true, editable: true, mover: undefined })

const definition = computed(() => props.result.definition)
const field = computed<FieldDef | undefined>(() =>
  props.schema?.schema.fields.find((f) => f.apiName === definition.value.layoutField))
const columns = ref<KanbanColumn[]>([])
const error = ref('')
/** The card being dragged, and the column it is over. */
const dragging = ref<string | null>(null)
const over = ref<string | null | undefined>(undefined)

watch(() => [props.result, field.value] as const, () => {
  columns.value = field.value ? kanbanColumns(field.value, props.result.page.records, t('common.none')) : []
}, { immediate: true })

/** Whether this person may move a card: they may edit the record and the field. */
const fieldEditable = computed(() => props.editable && !!field.value && props.schema?.fieldAccess[field.value.apiName] === 'edit')
const movable = (record: RecordDTO) => fieldEditable.value && record.canEdit

const title = computed(() => props.result.columns[0])
const rest = computed(() => props.result.columns.slice(1))
const key = (value: string | null) => value ?? '\u0000none'
const name = (record: RecordDTO) => String(title.value ? record.data[title.value.apiName] ?? '' : record.id) || record.id

async function move(record: RecordDTO, to: string | null) {
  const from = record.data[definition.value.layoutField!] ?? null
  if (!field.value || from === to || (from === '' && to === null)) return
  error.value = ''
  const before = columns.value
  columns.value = moveCard(before, field.value.apiName, record.id, to)
  try {
    const saved = props.mover
      ? await props.mover(record, field.value.apiName, to)
      : await saveChanges(api, `/records/${definition.value.objectApiName}/${record.id}`, record, { [field.value.apiName]: to })
    if (saved) columns.value = columns.value.map((c) => ({ ...c, records: c.records.map((r) => (r.id === saved.id ? { ...r, ...saved, data: { ...r.data, ...saved.data } } : r)) }))
  } catch (e) {
    columns.value = before
    error.value = t('viewKanban.couldntMove', { name: name(record), reason: (e as Error).message })
  }
}

function drop(column: KanbanColumn) {
  const id = dragging.value
  dragging.value = null
  over.value = undefined
  const record = columns.value.flatMap((c) => c.records).find((r) => r.id === id)
  if (record) move(record, column.value)
}

const shown = computed(() => props.result.page.records.length)
</script>

<template>
  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <p v-if="result.page.total > shown" class="help muted">{{ t('viewKanban.showingFirst', { count: shown, total: result.page.total }) }}</p>
  <div class="kanban" role="list" :aria-label="field?.label">
    <div
      v-for="column in columns"
      :key="key(column.value)"
      class="kanban-column"
      :class="{ over: dragging && over === column.value }"
      role="listitem"
      :aria-label="column.label"
      @dragover.prevent="over = column.value"
      @dragleave="over === column.value && (over = undefined)"
      @drop.prevent="drop(column)"
    >
      <h2 class="kanban-heading">{{ column.label }} <span class="muted">{{ column.records.length }}</span></h2>
      <article
        v-for="record in column.records"
        :key="record.id"
        class="kanban-card"
        :draggable="movable(record)"
        :aria-label="name(record)"
        @dragstart="dragging = record.id"
        @dragend="dragging = null; over = undefined"
      >
        <div class="kanban-title">
          <router-link v-if="linkRecords && title" :to="`/o/${definition.objectApiName}/${record.id}`">
            <FieldValue :field="title" :value="record.data[title.apiName]" :reference="record.references[title.apiName]" />
          </router-link>
          <FieldValue v-else-if="title" :field="title" :value="record.data[title.apiName]" :reference="record.references[title.apiName]" />
        </div>
        <dl class="kanban-fields">
          <template v-for="c in rest" :key="c.apiName">
            <dt>{{ c.label }}</dt>
            <dd><FieldValue :field="c" :value="record.data[c.apiName]" :reference="record.references[c.apiName]" /></dd>
          </template>
        </dl>
        <select
          v-if="movable(record)"
          class="form-select form-select-sm"
          :aria-label="t('viewKanban.moveTo', { name: name(record) })"
          :value="key(column.value)"
          @change="move(record, columns.find((c) => key(c.value) === ($event.target as HTMLSelectElement).value)?.value ?? null)"
        >
          <option v-for="c in columns" :key="key(c.value)" :value="key(c.value)">{{ c.label }}</option>
        </select>
      </article>
      <p v-if="!column.records.length" class="kanban-empty muted">{{ t('viewKanban.noCards') }}</p>
    </div>
  </div>
</template>
