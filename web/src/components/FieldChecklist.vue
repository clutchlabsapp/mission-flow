<script setup lang="ts">
import { computed, ref } from 'vue'
import { t } from '../i18n'

// A searchable, scrolling box of tick boxes for picking fields. What is
// ticked comes back in the options' order.
const props = defineProps<{
  options: { value: string; label: string }[]
  modelValue: string[]
  idPrefix: string
  /** Names the box for screen readers, as the label above it reads. */
  label: string
  /** What none ticked means, in place of the count. */
  none?: string
}>()
const emit = defineEmits<{ 'update:modelValue': [string[]] }>()

const search = ref('')
const shown = computed(() => {
  const term = search.value.trim().toLowerCase()
  if (!term) return props.options
  return props.options.filter((o) => o.label.toLowerCase().includes(term) || o.value.toLowerCase().includes(term))
})
const ticked = computed(() => new Set(props.modelValue))

function set(value: string, on: boolean) {
  const chosen = new Set(props.modelValue)
  on ? chosen.add(value) : chosen.delete(value)
  emit('update:modelValue', props.options.map((o) => o.value).filter((v) => chosen.has(v)))
}
</script>

<template>
  <div class="checklist">
    <input
      :id="`${idPrefix}-search`" class="form-control form-control-sm" v-model="search" type="search"
      :placeholder="t('fieldChecklist.searchFields', { count: options.length })" :aria-label="t('fieldChecklist.search', { label })"
    />
    <div class="box" role="group" :aria-label="label">
      <label v-for="o in shown" :key="o.value" class="check">
        <input class="form-check-input" type="checkbox" :checked="ticked.has(o.value)" @change="set(o.value, ($event.target as HTMLInputElement).checked)" />
        <span>{{ o.label }}</span>
        <code class="muted">{{ o.value }}</code>
      </label>
      <div v-if="!shown.length" class="muted none">{{ t('fieldChecklist.noFieldMatches') }}</div>
    </div>
    <div class="muted count">{{ modelValue.length || !none ? t('fieldChecklist.ticked', { count: modelValue.length }) : none }}</div>
  </div>
</template>

<style scoped>
.checklist { display: flex; flex-direction: column; gap: 6px; }
.box { max-height: 180px; overflow-y: auto; border: 1px solid var(--border); border-radius: 6px; padding: 4px 8px; background: var(--surface, transparent); }
.check { display: flex; gap: 8px; align-items: center; margin: 0; padding: 3px 0; color: var(--text); }
.check code { margin-left: auto; font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.none { padding: 6px 0; }
.count { font-size: 12px; }
</style>
