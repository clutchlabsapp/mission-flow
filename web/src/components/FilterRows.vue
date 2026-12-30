<script setup lang="ts">
import { DATE_OPERATORS, OPERATORS, isDateField, needsDays, takesValue } from '../dateFilters'
import { filterChoices } from '../filterChoices'
import type { FieldDef, ViewFilter } from '../types'
import { t } from '../i18n'

/// The rows of a filter list: a field, an operator and, where the
/// operator takes one, a value. Numbered so filter logic can refer to them.
const props = defineProps<{ fields: FieldDef[] }>()
const filters = defineModel<ViewFilter[]>({ required: true })

/** The operators a filter on this field may use: dates can also compare with today. */
function operatorsFor(name: string) {
  const field = props.fields.find((f) => f.apiName === name)
  return isDateField(field) ? [...OPERATORS, ...DATE_OPERATORS] : OPERATORS
}

/** The values a filter can pick from, where its field has set ones. */
const choices = (filter: ViewFilter) => filterChoices(props.fields.find((f) => f.apiName === filter.field), filter.op)

/** A saved value the list lacks still shows, so opening a view doesn't hide it. */
function shownChoices(filter: ViewFilter) {
  const list = choices(filter) ?? []
  const current = filter.value === undefined || filter.value === null ? '' : String(filter.value)
  return current && !list.some((c) => c.value === current) ? [{ value: current, label: current }, ...list] : list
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
    <select class="form-select" v-model="filter.field" style="max-width: 200px" :aria-label="t('common.field')" @change="onField(filter)">
      <option v-for="field in fields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
    </select>
    <select class="form-select" v-model="filter.op" style="max-width: 190px" :aria-label="t('filterRows.operator')" @change="onOp(filter)">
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
        :aria-label="t('filterRows.numberOfDays')"
        style="max-width: 100px"
      />
      <span class="muted">{{ t('common.days') }}</span>
    </template>
    <select
      v-else-if="takesValue(filter.op) && choices(filter)"
      class="form-select"
      :value="filter.value === undefined || filter.value === null ? '' : String(filter.value)"
      :aria-label="t('common.value')"
      style="max-width: 220px"
      @change="filter.value = ($event.target as HTMLSelectElement).value"
    >
      <option value="">—</option>
      <option v-for="choice in shownChoices(filter)" :key="choice.value" :value="choice.value">{{ choice.label }}</option>
    </select>
    <input
      class="form-control"
      v-else-if="takesValue(filter.op)"
      v-model="filter.value as string"
      type="text"
      :aria-label="t('common.value')"
      style="max-width: 220px"
    />
    <button class="btn btn-outline-secondary" type="button" @click="filters.splice(index, 1)">{{ t('common.remove') }}</button>
  </div>
</template>
