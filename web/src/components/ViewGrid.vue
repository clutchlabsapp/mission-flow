<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { api } from '../api'
import { saveChanges } from '../saveRecord'
import FieldInput from './FieldInput.vue'
import FieldValue from './FieldValue.vue'
import SaveBar from './SaveBar.vue'
import { type Draft, type Outcome, type Values, changes, isChanged, saveRows } from '../grid'
import { useUnsavedGuard } from '../unsaved'
import type { FieldDef, ObjectDetail, RecordDTO, ViewResult } from '../types'
import { t } from '../i18n'

/// An editable grid: the view's rows with a box in each cell someone may
/// change. A row saves on its own, or every changed row with Save all
/// changes; a row that is refused stays highlighted with why, and the rest
/// are saved. Changes are kept while paging, and asked about before leaving.
/// New adds an empty row where it was clicked, at the top or the bottom,
/// which is created when it is saved.
const props = withDefaults(defineProps<{
  result: ViewResult
  schema: ObjectDetail | null
  linkRecords?: boolean
  /** Off in the builder's preview, where nothing is changed. */
  editable?: boolean
  /** Saves changed rows some other way than one record at a time, such as
   *  a plugin screen's handler: each row's changed fields by id, and what
   *  became of each. */
  saver?: (rows: Map<string, Values>) => Promise<Map<string, Outcome>>
}>(), { linkRecords: true, editable: true, saver: undefined })

const definition = computed(() => props.result.definition)
const fields = computed<FieldDef[]>(() => props.result.columns.map((c) => props.schema?.schema.fields.find((f) => f.apiName === c.apiName) ?? c))
const records = ref<RecordDTO[]>([])
/** Rows added with New and not saved yet, by where they were added. They
 *  stay put while paging, as changes to other rows do. */
const added = reactive({ top: [] as RecordDTO[], bottom: [] as RecordDTO[] })
watch(() => props.result, () => {
  records.value = [...added.top, ...props.result.page.records.map((r) => ({ ...r, data: { ...r.data } })), ...added.bottom]
}, { immediate: true })

/** A row added with New has an id of its own until it is saved. */
const NEW = 'new-'
const isNew = (record: RecordDTO) => record.id.startsWith(NEW)
let addedCount = 0
/** New is offered where rows are saved one record at a time, to someone
 *  who may create the object's records. */
const canAdd = computed(() => props.editable && !props.saver && !!props.schema?.permission.create)

function addRow(where: 'top' | 'bottom') {
  const row = { id: `${NEW}${++addedCount}`, data: {}, references: {}, canEdit: true } as unknown as RecordDTO
  added[where].push(row)
  if (where === 'top') records.value.unshift(row)
  else records.value.push(row)
}

const CALCULATED = new Set(['formula', 'rollup', 'autoNumber'])
const canChange = (record: RecordDTO, field: FieldDef) =>
  props.editable && record.canEdit && !CALCULATED.has(field.type) && props.schema?.fieldAccess[field.apiName] === 'edit'

/** Each changed row's values, kept by record id, so paging keeps them. */
const drafts = reactive(new Map<string, Draft>())
const outcomes = reactive(new Map<string, Outcome>())
const busy = ref(false)

function valueOf(record: RecordDTO, field: string) {
  return drafts.get(record.id)?.now[field] ?? record.data[field] ?? null
}
function change(record: RecordDTO, field: string, value: unknown) {
  const draft = drafts.get(record.id) ?? { before: Object.fromEntries(fields.value.map((f) => [f.apiName, record.data[f.apiName] ?? null])), now: {} }
  draft.now = { ...draft.before, ...draft.now, [field]: value }
  drafts.set(record.id, draft)
  if (outcomes.get(record.id)?.ok) outcomes.delete(record.id)
}
const changed = (record: RecordDTO) => isChanged(drafts.get(record.id))
const changedCount = computed(() => [...drafts.values()].filter(isChanged).length)

const guard = useUnsavedGuard(() => changedCount.value)
guard.markSaved()

/** The records rows added with New became, by the row's own id. */
const created = new Map<string, RecordDTO>()
const store = async (id: string, data: Record<string, unknown>) => {
  const object = definition.value.objectApiName
  if (!id.startsWith(NEW)) {
    // A row saves from the version it was shown, and then shows the new one.
    const row = records.value.find((r) => r.id === id)!
    const saved = await saveChanges(api, `/records/${object}/${id}`, row, data)
    row.updatedAt = saved.updatedAt
    return saved.data
  }
  const record = await api.post<RecordDTO>(`/records/${object}`, { data })
  created.set(id, record)
  return record.data
}

/** A saved new row takes on its record's id, so it saves as any row from then on. */
function settleNewRow(id: string) {
  const record = created.get(id)
  if (!record) return
  created.delete(id)
  added.top = added.top.filter((r) => r.id !== id)
  added.bottom = added.bottom.filter((r) => r.id !== id)
  const at = records.value.findIndex((r) => r.id === id)
  if (at >= 0) records.value[at] = { ...record, data: { ...record.data } }
  const outcome = outcomes.get(id)
  outcomes.delete(id)
  if (outcome) outcomes.set(record.id, outcome)
}

async function save(only?: RecordDTO) {
  busy.value = true
  const which = only ? new Map([[only.id, drafts.get(only.id)!]]) : new Map(drafts)
  for (const id of which.keys()) outcomes.delete(id)
  let done: Map<string, Outcome>
  if (props.saver) {
    const rows = new Map([...which].map(([id, draft]) => [id, changes(draft)] as const).filter(([, data]) => Object.keys(data).length))
    try {
      done = await props.saver(rows)
    } catch (e) {
      done = new Map([...rows.keys()].map((id) => [id, { ok: false, message: (e as Error).message, fields: {} }]))
    }
  } else {
    done = await saveRows(which, store)
  }
  for (const [id, outcome] of done) {
    outcomes.set(id, outcome)
    if (!outcome.ok) continue
    drafts.delete(id)
    const row = records.value.find((r) => r.id === id)
    if (row) row.data = { ...row.data, ...outcome.data }
    if (id.startsWith(NEW)) settleNewRow(id)
  }
  for (const [id, draft] of which) if (!isChanged(draft)) drafts.delete(id)
  if (!changedCount.value) guard.markSaved()
  busy.value = false
}

const failed = computed(() => [...outcomes.values()].filter((o) => !o.ok).length)
const savedCount = computed(() => [...outcomes.values()].filter((o) => o.ok).length)
const fieldError = (record: RecordDTO, field: string) => {
  const outcome = outcomes.get(record.id)
  return outcome && !outcome.ok ? outcome.fields[field] ?? null : null
}
const rowError = (record: RecordDTO) => {
  const outcome = outcomes.get(record.id)
  return outcome && !outcome.ok ? outcome.message : ''
}
const link = (record: RecordDTO) => `/o/${definition.value.objectApiName}/${record.id}`
const name = (record: RecordDTO) => String(record.data[fields.value[0]?.apiName] ?? '') || (isNew(record) ? t('viewGrid.theNewRow') : record.id)
</script>

<template>
  <div class="view-grid">
    <div v-if="editable" class="toolbar view-grid-bar">
      <span v-if="failed" class="alert alert-danger" role="alert">{{ t('viewGrid.rowsRefused', { count: failed }) }}</span>
      <span v-else-if="savedCount && !changedCount" class="alert alert-success" role="status">{{ t('viewGrid.rowsSaved', { count: savedCount }) }}</span>
      <span v-else-if="changedCount" class="muted">{{ t('viewGrid.rowsChanged', { count: changedCount }) }}</span>
      <button v-if="canAdd" class="btn btn-outline-secondary" type="button" :aria-label="t('viewGrid.addRowAtTop')" @click="addRow('top')">{{ t('common.new') }}</button>
      <button class="btn btn-primary" type="button" :disabled="!changedCount || busy" @click="save()">
        {{ busy ? t('common.saving') : t('viewGrid.saveAll') }}
      </button>
    </div>
    <div class="table-wrap">
      <table class="table view-grid-table">
        <thead>
          <tr>
            <th v-for="f in fields" :key="f.apiName">{{ f.label }}</th>
            <th v-if="editable" class="view-grid-save"><span class="visually-hidden">{{ t('common.save') }}</span></th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="!records.length"><td :colspan="fields.length + 1" class="muted">{{ t('viewTable.noRecordsMatched') }}</td></tr>
          <template v-for="record in records" :key="record.id">
            <tr :class="{ 'grid-row-changed': changed(record), 'grid-row-failed': !!rowError(record), 'grid-row-new': isNew(record) }" :data-record="record.id">
              <td v-for="(f, i) in fields" :key="f.apiName" class="grid-cell">
                <FieldInput
                  v-if="canChange(record, f)"
                  :field="f"
                  :model-value="valueOf(record, f.apiName)"
                  :error="fieldError(record, f.apiName)"
                  @update:model-value="change(record, f.apiName, $event)"
                />
                <template v-else>
                  <router-link v-if="i === 0 && linkRecords && !isNew(record)" :to="link(record)">
                    <FieldValue :field="f" :value="record.data[f.apiName]" :reference="record.references[f.apiName]" />
                  </router-link>
                  <FieldValue v-else :field="f" :value="record.data[f.apiName]" :reference="record.references[f.apiName]" />
                </template>
              </td>
              <td v-if="editable" class="grid-actions">
                <button class="btn btn-sm btn-outline-primary" type="button" :disabled="!changed(record) || busy" :aria-label="t('viewGrid.saveRow', { name: name(record) })" @click="save(record)">
                  {{ t('common.save') }}
                </button>
                <router-link v-if="linkRecords && !isNew(record) && canChange(record, fields[0])" :to="link(record)" class="btn btn-sm btn-link" :aria-label="t('common.openName', { name: name(record) })">↗</router-link>
                <span v-if="outcomes.get(record.id)?.ok" class="grid-saved" role="status">{{ t('common.saved') }}</span>
              </td>
            </tr>
            <tr v-if="rowError(record)" class="grid-row-failed grid-row-error">
              <td :colspan="fields.length + 1" role="alert">{{ t('viewGrid.rowRefused', { name: name(record), reason: rowError(record) }) }}</td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>
    <SaveBar v-if="editable && records.length > 8" :label="t('viewGrid.saveAll')" :disabled="!changedCount" :busy="busy" @save="save()">
      <button v-if="canAdd" class="btn btn-outline-secondary" type="button" :aria-label="t('viewGrid.addRowAtBottom')" @click="addRow('bottom')">{{ t('common.new') }}</button>
    </SaveBar>
  </div>
</template>
