<script setup lang="ts">
import { computed } from 'vue'
import type { FieldDef } from '../types'
import FieldInput from './FieldInput.vue'

// A repeating section's rows, each a small form of the section's fields.
// Rows are cards rather than table rows so they still fit on a phone.
const props = defineProps<{ field: FieldDef; modelValue: unknown; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [Record<string, unknown>[]] }>()

const rows = computed(() => (Array.isArray(props.modelValue) ? (props.modelValue as Record<string, unknown>[]) : []))
const limit = computed(() => Math.min(props.field.maxRows ?? 200, 200))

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
        <span class="muted">Row {{ index + 1 }}</span>
        <button v-if="!disabled" class="btn btn-sm btn-outline-secondary" type="button" @click="remove(index)">Remove</button>
      </div>
      <div class="grid cols-3">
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
      Add {{ rows.length ? 'another' : 'a row' }}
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
