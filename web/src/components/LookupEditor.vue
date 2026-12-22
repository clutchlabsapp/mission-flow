<script setup lang="ts">
import { computed, reactive, ref, useId, watch } from 'vue'
import { api } from '../api'
import { useSetupObjects } from '../setupObjects'
import FieldChecklist from './FieldChecklist.vue'
import HelpTip from './HelpTip.vue'
import Lightbox from './Lightbox.vue'
import type { FieldDef, FilterOperator, FormLookup, LookupFilter, ObjectSchema } from '../types'
import T from './T.vue'
import { t } from '../i18n'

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
const objectLabel = (object?: string) => setupObjects.value.find((o) => o.apiName === object)?.label ?? t('lookupEditor.record')

// How a rule may compare a field of each kind; the server allows the same.
const opWords: Partial<Record<FilterOperator, string>> = {
  eq: t('dateFilters.equals'), ne: t('lookupEditor.doesNotEqual'), lt: t('lookupEditor.isLessThan'), lte: t('lookupEditor.isAtMost'), gt: t('lookupEditor.isMoreThan'), gte: t('lookupEditor.isAtLeast'),
  contains: t('dateFilters.contains'), startsWith: t('lookupEditor.startsWith'), includes: t('dateFilters.includes'), isNull: t('lookupEditor.isBlank'), notNull: t('lookupEditor.isNotBlank'),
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
    parts.push(rule.answer.startsWith('$Row.') ? label.replace(/^This/, 'this') : t('lookupEditor.theAnswerTo', { label }))
  }
  else if (field?.type === 'checkbox') parts.push(rule.value ? t('lookupEditor.yes') : t('lookupEditor.no'))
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
      <label :for="`${idPrefix}-object`">{{ t('lookupEditor.recordsOf') }}</label>
      <select :id="`${idPrefix}-object`" class="form-select" v-model="field.referenceTo" :disabled="locked">
        <option v-for="o in setupObjects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
      </select>
      <div v-if="field.referenceTo && fields.private[field.referenceTo]" class="help">
        {{ t('lookupEditor.arePrivatePeopleSigned', { objects: setupObjects.find((o) => o.apiName === field.referenceTo)?.labelPlural ?? t('lookupEditor.theseRecords') }) }}
      </div>
    </div>
    <div class="field" style="grid-column: span 2">
      <div class="label">
        {{ t('lookupEditor.onlyOfferRecordsWhere') }}
        <HelpTip
          :text="t('lookupEditor.rulesOnTheRecords')"
          :label="t('lookupEditor.helpForTheLookup')"
        />
      </div>
      <div class="filter-summary">
        <ol v-if="field.lookup?.filters?.length" class="rules-list">
          <li v-for="(rule, n) in field.lookup.filters" :key="n">{{ describe(rule) }}</li>
        </ol>
        <span v-else class="muted">{{ t('lookupEditor.everyRecord') }}</span>
        <span v-if="field.lookup?.logic" class="muted"><T k="lookupEditor.logic"><template #code><code>{{ field.lookup.logic }}</code></template></T></span>
        <button :id="`${idPrefix}-filter`" type="button" class="btn btn-sm btn-outline-secondary" :disabled="!field.referenceTo" @click="edit">
          {{ t('lookupEditor.editFilter') }}
        </button>
      </div>
    </div>
    <div v-if="field.referenceTo && all.length" class="span-all picks">
      <div class="field">
        <div class="label">{{ t('lookupEditor.showEachChoiceAs') }}</div>
        <FieldChecklist
          :options="options" :model-value="field.lookup?.show ?? []" :id-prefix="`${idPrefix}-show`" :label="t('lookupEditor.showEachChoiceAs')"
          :none="t('lookupEditor.noneTickedTheS', { referenceTo: objectLabel(field.referenceTo) })"
          @update:model-value="setPicked('show', $event)"
        />
      </div>
      <div class="field">
        <div class="label">
          {{ t('lookupEditor.formulasCanRead') }}
          <HelpTip
            :text="t('lookupEditor.fieldsOfThePicked', { referenceTo: objectLabel(field.referenceTo), apiName: field.apiName || 'product', options: options[0]?.value ?? 'price' })"
            :label="t('lookupEditor.helpForFieldsFormulas')"
          />
        </div>
        <FieldChecklist
          :options="options" :model-value="field.lookup?.expose ?? []" :id-prefix="`${idPrefix}-expose`" :label="t('lookupEditor.formulasCanRead')"
          none="None ticked"
          @update:model-value="setPicked('expose', $event)"
        />
      </div>
    </div>

    <Lightbox :open="open" :title="t('lookupEditor.onlyOfferWhere', { labelPlural: setupObjects.find((o) => o.apiName === field.referenceTo)?.labelPlural ?? t('lookupEditor.records') })" wide @close="open = false">
      <div v-for="(rule, n) in draft.rules" :key="n" class="rule-row">
        <span class="rule-number">{{ n + 1 }}</span>
        <select class="form-select" v-model="rule.field" :aria-label="t('lookupEditor.ruleField', { n: n + 1 })" @change="changedField(rule)">
          <option v-for="f in testable" :key="f.apiName" :value="f.apiName">{{ f.label }}</option>
        </select>
        <select class="form-select" v-model="rule.op" :aria-label="t('lookupEditor.ruleComparison', { n: n + 1 })">
          <option v-for="op in operators(fieldOf(rule.field))" :key="op" :value="op">{{ opWords[op] }}</option>
        </select>
        <template v-if="needsValue(rule)">
          <select v-if="fieldOf(rule.field)?.type !== 'checkbox'" class="form-select" v-model="rule.by" :aria-label="t('lookupEditor.ruleComparesWith', { n: n + 1 })">
            <option value="value">{{ t('lookupEditor.aValue') }}</option>
            <option value="answer" :disabled="!answers.length">{{ t('lookupEditor.anAnswer') }}</option>
          </select>
          <span v-else></span>
          <select v-if="rule.by === 'answer'" class="form-select" v-model="rule.answer" :aria-label="t('lookupEditor.ruleAnswer', { n: n + 1 })">
            <option v-for="a in answers" :key="a.value" :value="a.value">{{ a.label }}</option>
          </select>
          <select v-else-if="fieldOf(rule.field)?.type === 'checkbox'" class="form-select" v-model="rule.value" :aria-label="t('lookupEditor.ruleValue', { n: n + 1 })">
            <option :value="true">{{ t('lookupEditor.yes') }}</option>
            <option :value="false">{{ t('lookupEditor.no') }}</option>
          </select>
          <select
            v-else-if="fieldOf(rule.field)?.picklistValues?.length" class="form-select" v-model="rule.value" :aria-label="t('lookupEditor.ruleValue', { n: n + 1 })"
          >
            <option v-for="p in fieldOf(rule.field)!.picklistValues" :key="p.value" :value="p.value">{{ p.label }}</option>
          </select>
          <input v-else class="form-control" v-model="rule.value" :type="inputType(fieldOf(rule.field))" :aria-label="t('lookupEditor.ruleValue', { n: n + 1 })" />
        </template>
        <template v-else><span></span><span></span></template>
        <button type="button" class="btn btn-outline-danger" :aria-label="t('lookupEditor.removeRule', { n: n + 1 })" @click="draft.rules.splice(n, 1)">{{ t('lookupEditor.remove') }}</button>
      </div>
      <button type="button" class="btn btn-outline-secondary" :disabled="!testable.length" @click="addRule">{{ t('lookupEditor.addARule') }}</button>
      <div v-if="draft.rules.length > 1" class="field logic">
        <label :for="logicId">
          {{ t('lookupEditor.ruleLogic') }}
          <HelpTip :text="t('lookupEditor.howTheRulesCombine')" :label="t('lookupEditor.helpForRuleLogic')" />
        </label>
        <input :id="logicId" class="form-control mono" v-model="draft.logic" type="text" :placeholder="draft.rules.map((_, i) => i + 1).join(' AND ')" />
      </div>
      <template #footer>
        <button type="button" class="btn btn-outline-secondary" @click="open = false">{{ t('lookupEditor.cancel') }}</button>
        <button type="button" class="btn btn-primary" @click="save">{{ t('lookupEditor.saveFilter') }}</button>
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
