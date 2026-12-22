<script setup lang="ts">
import { computed, reactive, ref, useId, watch } from 'vue'
import { api } from '../api'
import { useSetupObjects } from '../setupObjects'
import FieldChecklist from './FieldChecklist.vue'
import HelpTip from './HelpTip.vue'
import Lightbox from './Lightbox.vue'
import type { FieldDef, FilterOperator, FormLookup, LookupFilter, ObjectSchema } from '../types'

// The form-builder controls for a record lookup, a question or a field of
// repeating rows: which object it looks up, which records it offers, which
// fields label each choice, and which fields of the picked record the
// form's formulas may read. Which records is a list of numbered rules,
// written in a box over the page. field is changed in place.
const props = defineProps<{
  field: FieldDef & { lookup?: FormLookup }
  idPrefix: string
  /** The answers a rule can compare with, as $Form.name or $Row.name. */
  answers: { value: string; label: string }[]
  /** The object is fixed once entries have answered it. */
  locked?: boolean
}>()

const fields = useObjectFields()
watch(() => props.field.referenceTo, (object) => fields.load(object), { immediate: true })
const all = computed(() => fields.of[props.field.referenceTo ?? ''] ?? [])
/** Fields a rule can test: stored ones, since calculations are not kept. */
const testable = computed(() => all.value.filter((f) => f.type !== 'formula'))
const fieldOf = (name: string) => all.value.find((f) => f.apiName === name)

const options = computed(() => all.value.map((f) => ({ value: f.apiName, label: f.label })))
function setPicked(key: 'show' | 'expose', names: string[]) {
  props.field.lookup = { ...props.field.lookup, [key]: names.length || key === 'show' ? names : undefined }
}
const { objects: setupObjects } = useSetupObjects()
const objectLabel = (object?: string) => setupObjects.value.find((o) => o.apiName === object)?.label ?? 'record'

// How a rule may compare a field of each kind; the server allows the same.
const opWords: Partial<Record<FilterOperator, string>> = {
  eq: 'equals', ne: 'does not equal', lt: 'is less than', lte: 'is at most', gt: 'is more than', gte: 'is at least',
  contains: 'contains', startsWith: 'starts with', includes: 'includes', isNull: 'is blank', notNull: 'is not blank',
}
function operators(field?: FieldDef): FilterOperator[] {
  const blank: FilterOperator[] = ['isNull', 'notNull']
  switch (field?.type) {
    case 'text': case 'textarea': case 'email': case 'phone': case 'url':
      return ['eq', 'ne', 'contains', 'startsWith', ...blank]
    case 'number': case 'currency': case 'percent': case 'date': case 'datetime':
      return ['eq', 'ne', 'lt', 'lte', 'gt', 'gte', ...blank]
    case 'checkbox':
      return ['eq']
    case 'multipicklist':
      return ['includes', ...blank]
  }
  return ['eq', 'ne', ...blank]
}
const needsValue = (rule: LookupFilter) => rule.op !== 'isNull' && rule.op !== 'notNull'

// The rules being written are a copy until saved.
interface Draft extends LookupFilter { by: 'value' | 'answer' }
const open = ref(false)
const draft = reactive<{ rules: Draft[]; logic: string }>({ rules: [], logic: '' })
const logicId = useId()

function edit() {
  draft.rules = (props.field.lookup?.filters ?? []).map((r) => ({ ...r, by: r.answer ? 'answer' : 'value' }))
  draft.logic = props.field.lookup?.logic ?? ''
  if (!draft.rules.length) addRule()
  open.value = true
}
function addRule() {
  const field = testable.value[0]
  draft.rules.push({ field: field?.apiName ?? '', op: operators(field)[0], by: 'value', value: field?.type === 'checkbox' ? true : '' })
  if (draft.logic.trim() && draft.rules.length > 1) draft.logic = `${draft.logic.trim()} AND ${draft.rules.length}`
}
function changedField(rule: Draft) {
  const field = fieldOf(rule.field)
  if (!operators(field).includes(rule.op)) rule.op = operators(field)[0]
  if (field?.type === 'checkbox') rule.by = 'value'
  rule.value = field?.type === 'checkbox' ? true : ''
}
function save() {
  const filters: LookupFilter[] = draft.rules.map(({ by, ...rule }) => {
    if (!needsValue(rule)) return { field: rule.field, op: rule.op }
    return by === 'answer' ? { field: rule.field, op: rule.op, answer: rule.answer } : { field: rule.field, op: rule.op, value: rule.value }
  })
  const logic = filters.length ? draft.logic.trim() || undefined : undefined
  props.field.lookup = { ...props.field.lookup, filters: filters.length ? filters : undefined, logic }
  open.value = false
}

/** A rule in words, such as "Type equals the answer to Kind". */
function describe(rule: LookupFilter): string {
  const field = fieldOf(rule.field)
  const parts = [field?.label ?? rule.field, opWords[rule.op] ?? rule.op]
  if (!needsValue(rule)) return parts.join(' ')
  if (rule.answer) {
    const label = props.answers.find((a) => a.value === rule.answer)?.label ?? rule.answer
    parts.push(rule.answer.startsWith('$Row.') ? label.replace(/^This/, 'this') : `the answer to ${label}`)
  }
  else if (field?.type === 'checkbox') parts.push(rule.value ? 'yes' : 'no')
  else parts.push(`“${field?.picklistValues?.find((p) => p.value === rule.value)?.label ?? String(rule.value ?? '')}”`)
  return parts.join(' ')
}
const inputType = (field?: FieldDef) =>
  field?.type === 'date' ? 'date' : ['number', 'currency', 'percent'].includes(field?.type ?? '') ? 'number' : 'text'
</script>

<script lang="ts">
// Each object's fields that can label a choice or be tested, loaded once
// and shared.
const cache = reactive<{ of: Record<string, FieldDef[]>; private: Record<string, boolean> }>({ of: {}, private: {} })
function useObjectFields() {
  return {
    of: cache.of,
    /** Objects whose records only their owners see: never offered here. */
    private: cache.private,
    async load(object?: string) {
      if (!object || cache.of[object]) return
      const schema = await api.get<ObjectSchema>(`/admin/objects/${object}`)
      cache.of[object] = schema.fields.filter((f) => !f.encrypted && f.type !== 'repeat')
      cache.private[object] = schema.sharingModel === 'private'
    },
  }
}
</script>

<template>
  <div class="grid cols-3">
    <div class="field">
      <label :for="`${idPrefix}-object`">Records of</label>
      <select :id="`${idPrefix}-object`" class="form-select" v-model="field.referenceTo" :disabled="locked">
        <option v-for="o in setupObjects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
      </select>
      <div v-if="field.referenceTo && fields.private[field.referenceTo]" class="help">
        {{ setupObjects.find((o) => o.apiName === field.referenceTo)?.labelPlural ?? 'These records' }} are private. People
        signed in are offered the ones they own or an access rule shares with them. Visitors who aren't signed in are offered none.
      </div>
    </div>
    <div class="field" style="grid-column: span 2">
      <div class="label">
        Only offer records where
        <HelpTip
          text="Rules on the record's own fields, such as *Type equals School*. A rule can compare with another answer on the form instead of a fixed value, so the list follows what was picked. Only the fields chosen below are ever shown to people filling in the form."
          label="Help for the lookup filter"
        />
      </div>
      <div class="filter-summary">
        <ol v-if="field.lookup?.filters?.length" class="rules-list">
          <li v-for="(rule, n) in field.lookup.filters" :key="n">{{ describe(rule) }}</li>
        </ol>
        <span v-else class="muted">Every record</span>
        <span v-if="field.lookup?.logic" class="muted">Logic: <code>{{ field.lookup.logic }}</code></span>
        <button :id="`${idPrefix}-filter`" type="button" class="btn btn-sm btn-outline-secondary" :disabled="!field.referenceTo" @click="edit">
          Edit filter
        </button>
      </div>
    </div>
    <div v-if="field.referenceTo && all.length" class="span-all picks">
      <div class="field">
        <div class="label">Show each choice as</div>
        <FieldChecklist
          :options="options" :model-value="field.lookup?.show ?? []" :id-prefix="`${idPrefix}-show`" label="Show each choice as"
          :none="`None ticked: the ${objectLabel(field.referenceTo)}'s name`"
          @update:model-value="setPicked('show', $event)"
        />
      </div>
      <div class="field">
        <div class="label">
          Formulas can read
          <HelpTip
            :text="`Fields of the picked ${objectLabel(field.referenceTo)} the form's formulas may read, by this field's name and the field's: \`${field.apiName || 'product'}.${options[0]?.value ?? 'price'}\`. In repeating rows, a row's formulas read its own lookups and the form's. Ticked fields are sent to the page with each choice, so tick only what people may see.`"
            label="Help for fields formulas can read"
          />
        </div>
        <FieldChecklist
          :options="options" :model-value="field.lookup?.expose ?? []" :id-prefix="`${idPrefix}-expose`" label="Formulas can read"
          none="None ticked"
          @update:model-value="setPicked('expose', $event)"
        />
      </div>
    </div>

    <Lightbox :open="open" :title="`Only offer ${setupObjects.find((o) => o.apiName === field.referenceTo)?.labelPlural ?? 'records'} where`" wide @close="open = false">
      <div v-for="(rule, n) in draft.rules" :key="n" class="rule-row">
        <span class="rule-number">{{ n + 1 }}</span>
        <select class="form-select" v-model="rule.field" :aria-label="`Rule ${n + 1} field`" @change="changedField(rule)">
          <option v-for="f in testable" :key="f.apiName" :value="f.apiName">{{ f.label }}</option>
        </select>
        <select class="form-select" v-model="rule.op" :aria-label="`Rule ${n + 1} comparison`">
          <option v-for="op in operators(fieldOf(rule.field))" :key="op" :value="op">{{ opWords[op] }}</option>
        </select>
        <template v-if="needsValue(rule)">
          <select v-if="fieldOf(rule.field)?.type !== 'checkbox'" class="form-select" v-model="rule.by" :aria-label="`Rule ${n + 1} compares with`">
            <option value="value">a value</option>
            <option value="answer" :disabled="!answers.length">an answer</option>
          </select>
          <span v-else></span>
          <select v-if="rule.by === 'answer'" class="form-select" v-model="rule.answer" :aria-label="`Rule ${n + 1} answer`">
            <option v-for="a in answers" :key="a.value" :value="a.value">{{ a.label }}</option>
          </select>
          <select v-else-if="fieldOf(rule.field)?.type === 'checkbox'" class="form-select" v-model="rule.value" :aria-label="`Rule ${n + 1} value`">
            <option :value="true">Yes</option>
            <option :value="false">No</option>
          </select>
          <select
            v-else-if="fieldOf(rule.field)?.picklistValues?.length" class="form-select" v-model="rule.value" :aria-label="`Rule ${n + 1} value`"
          >
            <option v-for="p in fieldOf(rule.field)!.picklistValues" :key="p.value" :value="p.value">{{ p.label }}</option>
          </select>
          <input v-else class="form-control" v-model="rule.value" :type="inputType(fieldOf(rule.field))" :aria-label="`Rule ${n + 1} value`" />
        </template>
        <template v-else><span></span><span></span></template>
        <button type="button" class="btn btn-outline-danger" :aria-label="`Remove rule ${n + 1}`" @click="draft.rules.splice(n, 1)">Remove</button>
      </div>
      <button type="button" class="btn btn-outline-secondary" :disabled="!testable.length" @click="addRule">Add a rule</button>
      <div v-if="draft.rules.length > 1" class="field logic">
        <label :for="logicId">
          Rule logic
          <HelpTip text="How the rules combine, by number: `(1 OR 2) AND 3`. Use every rule. Blank means every rule must hold." label="Help for rule logic" />
        </label>
        <input :id="logicId" class="form-control mono" v-model="draft.logic" type="text" :placeholder="draft.rules.map((_, i) => i + 1).join(' AND ')" />
      </div>
      <template #footer>
        <button type="button" class="btn btn-outline-secondary" @click="open = false">Cancel</button>
        <button type="button" class="btn btn-primary" @click="save">Save filter</button>
      </template>
    </Lightbox>
  </div>
</template>

<style scoped>
.picks { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.label { font-size: 12px; color: var(--muted); margin-bottom: 4px; }
.mono { font-family: var(--bs-font-monospace); }
.filter-summary { display: flex; flex-wrap: wrap; gap: 6px 12px; align-items: center; }
.rules-list { margin: 0; padding-left: 20px; flex-basis: 100%; }
.rule-row { display: grid; grid-template-columns: 24px 1.4fr 1.2fr 1fr 1.4fr auto; gap: 8px; align-items: center; margin-bottom: 8px; }
.rule-number { font-weight: 600; text-align: right; }
.logic { margin-top: 14px; }
@media (max-width: 720px) {
  .rule-row { grid-template-columns: 24px 1fr 1fr; }
  .picks { grid-template-columns: 1fr; }
}
</style>
