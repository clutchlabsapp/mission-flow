<script setup lang="ts">
import { computed } from 'vue'
import FieldInput from './FieldInput.vue'
import { shownValues, span, type Worked } from '../forms'
import type { FormQuestion, LookupChoices } from '../types'

// A form's sections and fields, laid out by width and shown, hidden and
// required as worked out from the answers so far. The public page and the
// builder's preview both draw a form with this. values is changed in place
// as people answer.
const props = defineProps<{
  sections: { label?: string; fields: FormQuestion[] }[]
  values: Record<string, unknown>
  worked: Worked
  errors?: Record<string, string>
  /** How a lookup question finds what it offers, given what was typed. */
  find?: (question: string, term: string, row?: number, id?: string) => Promise<LookupChoices>
}>()

const questions = computed(() => props.sections.flatMap((s) => s.fields))
const shown = computed(() => shownValues(questions.value, props.values, props.worked))
</script>

<template>
  <div v-for="(section, i) in sections" :key="i" class="form-section">
    <div v-if="section.label && section.fields.some((q) => worked.visible.has(q.apiName))" class="section-title">
      {{ section.label }}
    </div>
    <div class="form-grid">
      <template v-for="q in section.fields" :key="q.apiName">
        <div v-if="worked.visible.has(q.apiName)" class="cell" :class="{ 'new-row': q.newRow }" :style="{ '--span': span(q) }">
          <FieldInput
            :model-value="shown[q.apiName]"
            @update:model-value="values[q.apiName] = $event"
            :field="{ ...q, required: worked.required.has(q.apiName) }"
            :row-rules="worked.rows[q.apiName] ?? []"
            :find="q.type === 'reference' && find ? (term: string, id?: string) => find!(q.apiName, term, 0, id) : undefined"
            :row-find="q.type === 'repeat' && find ? (column: string, row: number, term: string, id?: string) => find!(`${q.apiName}.${column}`, term, row, id) : undefined"
            :error="errors?.[q.apiName]"
          />
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.form-section { margin-bottom: 16px; }
</style>
