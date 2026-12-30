<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import type { FieldDef, LookupChoices } from '../types'
import type { WorkedRow } from '../forms'
import FieldValue from './FieldValue.vue'
import HelpTip from './HelpTip.vue'
import LookupInput from './LookupInput.vue'
import RepeatInput from './RepeatInput.vue'
import { t } from '../i18n'
import { elsewhere, fromBox, orgZone, toBox } from '../zone'
import { choicesFor, subdivisionsOf } from '../places'

const props = defineProps<{
  field: FieldDef
  modelValue: unknown
  disabled?: boolean
  error?: string | null
  required?: boolean
  /** On a form, which of each row's fields are shown and required. */
  rowRules?: WorkedRow[]
  /** On a form, how a lookup finds what it offers, or names one record by id. */
  find?: (term: string, id?: string) => Promise<LookupChoices>
  /** On a form, how a lookup in a repeating question's rows finds what it offers. */
  rowFind?: (column: string, row: number, term: string, id?: string) => Promise<LookupChoices>
  /** The record's country, for a field that offers that country's states. */
  country?: unknown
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

// The label names the input for screen readers and for clicks, where the
// field is one input; sections, lookups and multi-selects hold several.
const inputId = useId()
const singleInput = computed(() => !['repeat', 'multipicklist'].includes(props.field.type) && (props.field.type !== 'reference' || !!props.find))

const activeOptions = computed(() => (props.field.picklistValues ?? []).filter((p) => p.active))
const picklistChoices = computed(() => choicesFor(props.field, props.modelValue))

// A state field picks from its country's states where the app knows them,
// keeping a value typed before, and is typed for any other country.
const states = computed(() => {
  if (props.field.valueList !== 'subdivisions') return undefined
  const list = subdivisionsOf(props.country)
  if (!list) return undefined
  const v = props.modelValue
  return typeof v === 'string' && v && !list.includes(v) ? [v, ...list] : list
})

// Values the user never types, so the empty box says where they come from.
const generatedPlaceholder = computed(() => (props.field.type === 'autoNumber' ? t('fieldInput.assignedWhenSaved') : undefined))

// Checked when the user leaves the field, so a mistake shows up there and
// then rather than only after Save. The server still has the final word.
const touched = ref(false)

const isBlank = (v: unknown) =>
  v === null || v === undefined || (typeof v === 'string' && v.trim() === '') || (Array.isArray(v) && v.length === 0)

const localError = computed<string | null>(() => {
  if (!touched.value || props.disabled) return null
  const { field } = props
  if (field.type === 'autoNumber' || field.type === 'formula' || field.type === 'rollup' || field.type === 'checkbox') return null
  // A section's rows check themselves, field by field.
  if (field.type === 'repeat') return null
  const v = props.modelValue
  if (isBlank(v)) return props.required || field.required ? t('fieldInput.isRequired', { label: field.label }) : null

  if (field.type === 'number' || field.type === 'currency' || field.type === 'percent') {
    const n = typeof v === 'number' ? v : Number(v)
    if (!Number.isFinite(n)) return t('fieldInput.enterANumber')
    if (field.minValue != null && n < field.minValue) return t('fieldInput.mustBeAtLeast', { minValue: field.minValue })
    if (field.maxValue != null && n > field.maxValue) return t('fieldInput.mustBeAtMost', { maxValue: field.maxValue })
    return null
  }
  const text = String(v).trim()
  if (field.maxLength && text.length > field.maxLength) return t('fieldInput.atMostCharacters', { maxLength: field.maxLength })
  if (field.type === 'email' && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(text)) return t('fieldInput.enterAValidEmail')
  if (field.type === 'url' && (/\s/.test(text) || !/[.:]/.test(text))) return t('fieldInput.enterAWebAddress')
  if (field.type === 'phone' && (text.match(/\d/g) ?? []).length < 7) return t('fieldInput.enterAPhoneNumber')
  return null
})

// A server error for this field is stale once the value changes.
const serverErrorShown = ref(true)
watch(() => props.error, () => { serverErrorShown.value = true })
watch(() => props.modelValue, () => { serverErrorShown.value = false })

const shownError = computed(() => (serverErrorShown.value && props.error) || localError.value)

// A date and time is typed in the organization's time zone and kept in UTC.
// The box shows what was typed for as long as it stands: a year half typed is
// a date of its own, and must not be rewritten under the person's hands.
const typed = ref<{ text: string; means: string } | null>(null)
const localDateTime = computed({
  get: () => (typed.value && typed.value.means === props.modelValue ? typed.value.text : toBox(props.modelValue)),
  set: (text: string) => {
    typed.value = { text, means: text && fromBox(text) }
    emit('update:modelValue', typed.value.means)
  },
})
</script>

<template>
  <div class="field" :class="{ invalid: !!shownError, 'span-all': field.type === 'repeat' }" @focusout="touched = true">
    <label :for="singleInput ? inputId : undefined">
      {{ field.label }}
      <span v-if="required || field.required" class="req">*</span>
      <HelpTip v-if="field.helpText" :text="field.helpText" :label="t('common.helpFor', { label: field.label })" />
    </label>

    <RepeatInput
      v-if="field.type === 'repeat'"
      :field="field"
      :model-value="modelValue"
      :disabled="disabled"
      :row-rules="rowRules"
      :row-find="rowFind"
      @update:model-value="emit('update:modelValue', $event)"
    />

    <output v-else-if="field.type === 'formula' || field.type === 'rollup'" :id="inputId" class="form-control calculated" aria-live="polite">
      <FieldValue v-if="!isBlank(modelValue)" :field="field" :value="modelValue" />
      <span v-else class="muted">{{ field.type === 'rollup' ? t('fieldInput.countedFromRelatedRecords') : t('common.calculated') }}</span>
    </output>

    <textarea v-else-if="field.type === 'textarea'" :id="inputId" class="form-control" v-model="value as string" :disabled="disabled" />

    <input
      class="form-check-input"
      v-else-if="field.type === 'checkbox'"
      :id="inputId"
      type="checkbox"
      :checked="!!modelValue"
      :disabled="disabled"
      @change="emit('update:modelValue', ($event.target as HTMLInputElement).checked)"
    />

    <select v-else-if="field.type === 'picklist'" :id="inputId" class="form-select" v-model="value as string" :disabled="disabled">
      <option value="">—</option>
      <option v-for="option in picklistChoices" :key="option.value" :value="option.value">
        {{ option.label }}
      </option>
    </select>

    <select v-else-if="states" :id="inputId" class="form-select" v-model="value as string" :disabled="disabled">
      <option value="">—</option>
      <option v-for="state in states" :key="state" :value="state">{{ state }}</option>
    </select>

    <div v-else-if="field.type === 'multipicklist'">
      <label v-for="option in activeOptions" :key="option.value" style="display: flex; gap: 6px; align-items: center; color: var(--text)">
        <input
          class="form-check-input"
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
      :find="find"
      :input-id="find ? inputId : undefined"
      :disabled="disabled"
      @update:model-value="emit('update:modelValue', $event)"
    />

    <input
      class="form-control"
      v-else-if="field.type === 'number' || field.type === 'currency' || field.type === 'percent'"
      :id="inputId"
      v-model.number="value as number"
      type="number"
      :step="field.scale ? Math.pow(10, -field.scale) : 'any'"
      :min="field.minValue"
      :max="field.maxValue"
      :disabled="disabled"
    />

    <input v-else-if="field.type === 'date'" :id="inputId" class="form-control" v-model="value as string" type="date" :disabled="disabled" />
    <template v-else-if="field.type === 'datetime'">
      <input
        :id="inputId" class="form-control" v-model="localDateTime" type="datetime-local" :disabled="disabled"
        :aria-describedby="elsewhere ? `${inputId}-zone` : undefined"
      />
      <small v-if="elsewhere" :id="`${inputId}-zone`" class="muted">{{ orgZone }}</small>
    </template>
    <input v-else-if="field.type === 'email'" :id="inputId" class="form-control" v-model="value as string" type="email" :disabled="disabled" />
    <input v-else-if="field.type === 'url'" :id="inputId" class="form-control" v-model="value as string" type="url" :disabled="disabled" />
    <input
      class="form-control"
      v-else
      :id="inputId"
      v-model="value as string"
      type="text"
      :maxlength="field.maxLength"
      :placeholder="generatedPlaceholder"
      :disabled="disabled || field.type === 'autoNumber'"
    />

    <div v-if="shownError" class="error">{{ shownError }}</div>
  </div>
</template>
