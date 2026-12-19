<script setup lang="ts">
import { DATE_OPERATORS, OPERATORS, isDateField, needsDays, takesValue } from '../dateFilters'
import type { FieldDef, ViewFilter } from '../types'

/// The rows of a filter list: a field, an operator and, where the
/// operator takes one, a value. Numbered so filter logic can refer to them.
const props = defineProps<{ fields: FieldDef[] }>()
const filters = defineModel<ViewFilter[]>({ required: true })

/** The operators a filter on this field may use: dates can also compare with today. */
function operatorsFor(name: string) {
  const field = props.fields.find((f) => f.apiName === name)
  return isDateField(field) ? [...OPERATORS, ...DATE_OPERATORS] : OPERATORS
}

/** A new field keeps the operator only if it still offers it. */
function onField(filter: ViewFilter) {
  if (!operatorsFor(filter.field).some((o) => o.value === filter.op)) filter.op = 'eq'
}

/** Days start at 30; the other date operators have no value. */
function onOp(filter: ViewFilter) {
  if (needsDays(filter.op)) filter.value = typeof filter.value === 'number' ? filter.value : 30
  else if (!takesValue(filter.op)) filter.value = undefined
  else if (typeof filter.value === 'number') filter.value = ''
}
</script>

<template>
  <div v-for="(filter, index) in filters" :key="index" class="toolbar">
    <span class="badge rounded-pill bg-body-secondary text-body-secondary">{{ index + 1 }}</span>
    <select class="form-select" v-model="filter.field" style="max-width: 200px" aria-label="Field" @change="onField(filter)">
      <option v-for="field in fields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
    </select>
    <select class="form-select" v-model="filter.op" style="max-width: 190px" aria-label="Operator" @change="onOp(filter)">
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
      aria-label="Value"
      style="max-width: 220px"
    />
    <button class="btn btn-outline-secondary" type="button" @click="filters.splice(index, 1)">Remove</button>
  </div>
</template>
