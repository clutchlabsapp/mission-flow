<script setup lang="ts">
import { computed } from 'vue'
import type { FieldDef } from '../types'
import HelpTip from './HelpTip.vue'
import LookupInput from './LookupInput.vue'

const props = defineProps<{
  field: FieldDef
  modelValue: unknown
  disabled?: boolean
  error?: string | null
  required?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [unknown] }>()

const value = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
})

const multiSelected = computed<string[]>(() =>
  Array.isArray(props.modelValue) ? (props.modelValue as string[]) : [],
)

function toggleMulti(option: string, checked: boolean) {
  const next = new Set(multiSelected.value)
  checked ? next.add(option) : next.delete(option)
  emit('update:modelValue', [...next])
}

const activeOptions = computed(() => (props.field.picklistValues ?? []).filter((p) => p.active))

// Values the user never types, so the empty box says where they come from.
const generatedPlaceholder = computed(() => {
  if (props.field.type === 'autoNumber') return 'Assigned when saved'
  if (props.field.type === 'formula') return 'Calculated'
  return undefined
})

// <input type="datetime-local"> only accepts YYYY-MM-DDTHH:mm; the API stores
// a full ISO timestamp.
const localDateTime = computed({
  get: () => String(props.modelValue ?? '').slice(0, 16),
  set: (v: string) => emit('update:modelValue', v),
})
</script>

<template>
  <div class="field">
    <label>
      {{ field.label }}
      <span v-if="required || field.required" class="req">*</span>
      <HelpTip v-if="field.helpText" :text="field.helpText" :label="`Help for ${field.label}`" />
    </label>

    <textarea v-if="field.type === 'textarea'" v-model="value as string" :disabled="disabled" />

    <input
      v-else-if="field.type === 'checkbox'"
      type="checkbox"
      :checked="!!modelValue"
      :disabled="disabled"
      @change="emit('update:modelValue', ($event.target as HTMLInputElement).checked)"
    />

    <select v-else-if="field.type === 'picklist'" v-model="value as string" :disabled="disabled">
      <option value="">—</option>
      <option v-for="option in activeOptions" :key="option.value" :value="option.value">
        {{ option.label }}
      </option>
    </select>

    <div v-else-if="field.type === 'multipicklist'">
      <label v-for="option in activeOptions" :key="option.value" style="display: flex; gap: 6px; align-items: center; color: var(--text)">
        <input
          type="checkbox"
          :checked="multiSelected.includes(option.value)"
          :disabled="disabled"
          @change="toggleMulti(option.value, ($event.target as HTMLInputElement).checked)"
        />
        {{ option.label }}
      </label>
    </div>

    <LookupInput
      v-else-if="field.type === 'reference'"
      :model-value="modelValue"
      :reference-to="field.referenceTo!"
      :disabled="disabled"
      @update:model-value="emit('update:modelValue', $event)"
    />

    <input
      v-else-if="field.type === 'number' || field.type === 'currency' || field.type === 'percent'"
      v-model.number="value as number"
      type="number"
      :step="field.scale ? Math.pow(10, -field.scale) : 'any'"
      :min="field.minValue"
      :max="field.maxValue"
      :disabled="disabled"
    />

    <input v-else-if="field.type === 'date'" v-model="value as string" type="date" :disabled="disabled" />
    <input v-else-if="field.type === 'datetime'" v-model="localDateTime" type="datetime-local" :disabled="disabled" />
    <input v-else-if="field.type === 'email'" v-model="value as string" type="email" :disabled="disabled" />
    <input v-else-if="field.type === 'url'" v-model="value as string" type="url" :disabled="disabled" />
    <input
      v-else
      v-model="value as string"
      type="text"
      :maxlength="field.maxLength"
      :placeholder="generatedPlaceholder"
      :disabled="disabled || field.type === 'formula' || field.type === 'autoNumber'"
    />

    <div v-if="error" class="error">{{ error }}</div>
  </div>
</template>
