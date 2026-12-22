<script setup lang="ts">
import { computed } from 'vue'
import type { FieldDef, FormColumn, LookupChoices } from '../types'
import { span, type WorkedRow } from '../forms'
import FieldInput from './FieldInput.vue'
import { t } from '../i18n'

// A repeating section's rows, each a small form of the section's fields.
// Rows are cards rather than table rows so they still fit on a phone.
const props = defineProps<{
  field: FieldDef
  modelValue: unknown
  disabled?: boolean
  /** On a form, which of each row's fields are shown and required. */
  rowRules?: WorkedRow[]
  /** On a form, how a row's lookup finds what it offers. */
  rowFind?: (column: string, row: number, term: string, id?: string) => Promise<LookupChoices>
}>()
const emit = defineEmits<{ 'update:modelValue': [Record<string, unknown>[]] }>()

const rows = computed(() => (Array.isArray(props.modelValue) ? (props.modelValue as Record<string, unknown>[]) : []))
const limit = computed(() => Math.min(props.field.maxRows ?? 200, 200))
const columns = computed(() => (props.field.fields ?? []) as FormColumn[])
/** A form lays its row fields out by width; a record's sit three to a line. */
const laidOut = computed(() => props.rowRules !== undefined)
const shownIn = (index: number, column: FormColumn) => props.rowRules?.[index]?.visible.has(column.apiName) ?? !column.hidden
const requiredIn = (index: number, column: FormColumn) => props.rowRules?.[index]?.required.has(column.apiName) ?? !!column.required

function set(index: number, apiName: string, value: unknown) {
  emit('update:modelValue', rows.value.map((row, i) => (i === index ? { ...row, [apiName]: value } : row)))
}
function add() {
  emit('update:modelValue', [...rows.value, {}])
}
function remove(index: number) {
  emit('update:modelValue', rows.value.filter((_, i) => i !== index))
}
</script>

<template>
  <div class="repeat-input">
    <div v-for="(row, index) in rows" :key="index" class="repeat-row">
      <div class="repeat-row-head">
        <span class="muted">{{ t('repeatInput.row', { index: index + 1 }) }}</span>
        <button v-if="!disabled" class="btn btn-sm btn-outline-secondary" type="button" @click="remove(index)">{{ t('repeatInput.remove') }}</button>
      </div>
      <div v-if="laidOut" class="form-grid">
        <template v-for="column in columns" :key="column.apiName">
          <div v-if="shownIn(index, column)" class="cell" :class="{ 'new-row': column.newRow }" :style="{ '--span': span(column) }">
            <FieldInput
              :field="{ ...column, required: requiredIn(index, column) }"
              :model-value="row[column.apiName]"
              :disabled="disabled"
              :find="column.type === 'reference' && rowFind ? (term: string, id?: string) => rowFind!(column.apiName, index, term, id) : undefined"
              @update:model-value="set(index, column.apiName, $event)"
            />
          </div>
        </template>
      </div>
      <div v-else class="grid cols-3">
        <FieldInput
          v-for="column in field.fields ?? []"
          :key="column.apiName"
          :field="column"
          :model-value="row[column.apiName]"
          :disabled="disabled"
          @update:model-value="set(index, column.apiName, $event)"
        />
      </div>
    </div>
    <button v-if="!disabled && rows.length < limit" class="btn btn-outline-secondary" type="button" @click="add">
      {{ rows.length ? t('repeatInput.addAnother') : t('repeatInput.addARow') }}
    </button>
    <div v-if="!rows.length && disabled" class="muted">—</div>
  </div>
</template>

<style scoped>
.repeat-row {
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 10px 12px;
  margin-bottom: 10px;
}
.repeat-row-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}
</style>
