<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api } from '../api'
import { session } from '../session'
import FilterRows from './FilterRows.vue'
import HelpTip from './HelpTip.vue'
import { valueType, type AggregateFunction, type FieldDef, type ObjectSchema, type RollupDef } from '../types'

/// Picks what a roll-up counts or totals: which related records (an object
/// with a lookup pointing here), how, and which of them.
const props = defineProps<{ parent: ObjectSchema }>()
const rollup = defineModel<RollupDef>({ required: true })

const functions: { value: AggregateFunction; label: string }[] = [
  { value: 'count', label: 'Count' },
  { value: 'sum', label: 'Sum' },
  { value: 'avg', label: 'Average' },
  { value: 'min', label: 'Smallest' },
  { value: 'max', label: 'Largest' },
]
const NUMBER_TYPES = ['number', 'currency', 'percent']
const DATE_TYPES = ['date', 'datetime']

/** Every other object's saved definition; this object's own is the draft. */
const others = ref<ObjectSchema[]>([])
const error = ref('')
Promise.all(session.objects.filter((o) => o.apiName !== props.parent.apiName)
  .map((o) => api.get<ObjectSchema>(`/admin/objects/${o.apiName}`)))
  .then((list) => { others.value = list })
  .catch((e) => { error.value = (e as Error).message })

const lookupsHere = (schema: ObjectSchema) =>
  schema.fields.filter((f) => f.type === 'reference' && f.referenceTo === props.parent.apiName)

/** Objects with at least one lookup pointing at this one. */
const children = computed(() =>
  [props.parent, ...others.value].filter((schema) => lookupsHere(schema).length > 0))
const child = computed(() => children.value.find((c) => c.apiName === rollup.value.object))
const vias = computed(() => (child.value ? lookupsHere(child.value) : []))

/** Formulas are worked out when read, so a roll-up can't count by them. */
const usable = (f: FieldDef) => f.type !== 'formula' && f.type !== 'repeat' && !f.encrypted
const filterFields = computed(() => child.value?.fields.filter(usable) ?? [])
/** Sum and average need numbers; smallest and largest can also take dates. */
const valueFields = computed(() => {
  const types = rollup.value.function === 'min' || rollup.value.function === 'max'
    ? [...NUMBER_TYPES, ...DATE_TYPES] : NUMBER_TYPES
  return filterFields.value.filter((f) => types.includes(valueType(f) ?? ''))
})

/** A new related object starts on its first lookup here, with no filters. */
function onObject() {
  rollup.value.via = vias.value[0]?.apiName ?? ''
  rollup.value.field = null
  rollup.value.filters = []
  onFunction()
}

/** A count has no field; the others keep theirs only if it still fits. */
function onFunction() {
  if (rollup.value.function === 'count') rollup.value.field = null
  else if (!valueFields.value.some((f) => f.apiName === rollup.value.field)) rollup.value.field = valueFields.value[0]?.apiName ?? null
}

// The object list arrives after the editor opens; a brand-new roll-up then
// starts on the first object that can be counted.
watch(children, (list) => {
  if (!rollup.value.object && list.length) {
    rollup.value.object = list[0].apiName
    onObject()
  }
})

function addFilter() {
  rollup.value.filters = [...(rollup.value.filters ?? []), { field: filterFields.value[0]?.apiName ?? '', op: 'eq', value: '' }]
}
</script>

<template>
  <div class="section-title">
    Roll-up
    <HelpTip
      text="Counts or totals the related records whose lookup points at this record, such as the confirmed signups on a shift. It is saved on the record and recounted whenever one of those records is added, changed or deleted, so views can filter, sort and total by it. It counts every related record, including ones the viewer can't see. [Roll-ups](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/fields.md#roll-ups)"
      label="Help for Roll-up"
    />
  </div>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <p v-else-if="!children.length && others.length" class="help">
    No object has a lookup to {{ parent.labelPlural }} yet. Add a lookup field on the related object first.
  </p>
  <div class="grid cols-2">
    <div class="field">
      <label for="rollup-object">Related records</label>
      <select id="rollup-object" class="form-select" v-model="rollup.object" @change="onObject">
        <option v-for="c in children" :key="c.apiName" :value="c.apiName">{{ c.labelPlural }}</option>
      </select>
    </div>
    <div v-if="vias.length > 1" class="field">
      <label for="rollup-via">Linked by</label>
      <select id="rollup-via" class="form-select" v-model="rollup.via">
        <option v-for="f in vias" :key="f.apiName" :value="f.apiName">{{ f.label }}</option>
      </select>
    </div>
    <div class="field">
      <label for="rollup-function">Work out</label>
      <select id="rollup-function" class="form-select" v-model="rollup.function" @change="onFunction">
        <option v-for="f in functions" :key="f.value" :value="f.value">{{ f.label }}</option>
      </select>
    </div>
    <div v-if="rollup.function !== 'count'" class="field">
      <label for="rollup-field">Of</label>
      <select id="rollup-field" class="form-select" v-model="rollup.field">
        <option v-for="f in valueFields" :key="f.apiName" :value="f.apiName">{{ f.label }}</option>
      </select>
      <div v-if="child && !valueFields.length" class="help">
        {{ child.labelPlural }} have no {{ rollup.function === 'min' || rollup.function === 'max' ? 'number or date' : 'number' }} fields.
      </div>
    </div>
  </div>
  <div class="field">
    <label>Only count related records where</label>
    <FilterRows v-model="rollup.filters!" :fields="filterFields" />
    <div class="btn-row">
      <button class="btn btn-outline-secondary" type="button" :disabled="!filterFields.length" @click="addFilter">Add filter</button>
      <span class="help">All filters must match. A date compared with today, such as <em>is this year</em>, is recounted every night.</span>
    </div>
  </div>
</template>
