<script setup lang="ts">
import { computed, ref } from 'vue'
import { t } from '../i18n'

export interface FieldOption {
  value: string
  label: string
  /** A heading the option is listed under in the search results, e.g. "Person". */
  group?: string
}

/**
 * An ordered choice of fields: the chosen ones as tokens, in order, that can
 * be dragged or nudged into place, and a search box to add more.
 */
const props = defineProps<{
  modelValue: string[]
  options: FieldOption[]
  placeholder?: string
}>()
const emit = defineEmits<{ 'update:modelValue': [string[]] }>()

const query = ref('')
const open = ref(false)
const highlighted = ref(0)
const dragging = ref<number | null>(null)

const byValue = computed(() => new Map(props.options.map((o) => [o.value, o])))

function tokenLabel(value: string) {
  const option = byValue.value.get(value)
  if (!option) return value
  return option.group ? `${option.group} › ${option.label}` : option.label
}

const matches = computed(() => {
  const chosen = new Set(props.modelValue)
  const words = query.value.toLowerCase().split(/\s+/).filter(Boolean)
  return props.options.filter((o) => {
    if (chosen.has(o.value)) return false
    const haystack = `${o.group ?? ''} ${o.label} ${o.value}`.toLowerCase()
    return words.every((w) => haystack.includes(w))
  })
})

function add(value: string) {
  emit('update:modelValue', [...props.modelValue, value])
  query.value = ''
  highlighted.value = 0
}

function remove(index: number) {
  const next = [...props.modelValue]
  next.splice(index, 1)
  emit('update:modelValue', next)
}

function move(from: number, to: number) {
  if (to < 0 || to >= props.modelValue.length || from === to) return
  const next = [...props.modelValue]
  const [item] = next.splice(from, 1)
  next.splice(to, 0, item)
  emit('update:modelValue', next)
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowDown') {
    open.value = true
    highlighted.value = Math.min(highlighted.value + 1, matches.value.length - 1)
    event.preventDefault()
  } else if (event.key === 'ArrowUp') {
    highlighted.value = Math.max(highlighted.value - 1, 0)
    event.preventDefault()
  } else if (event.key === 'Enter') {
    event.preventDefault()
    const option = matches.value[highlighted.value]
    if (option) add(option.value)
  } else if (event.key === 'Escape') {
    open.value = false
  } else if (event.key === 'Backspace' && !query.value && props.modelValue.length) {
    remove(props.modelValue.length - 1)
  }
}

// Closing on blur waits a beat, so a click on a result lands first.
function onBlur() {
  setTimeout(() => { open.value = false }, 150)
}

function onDrop(index: number) {
  if (dragging.value !== null) move(dragging.value, index)
  dragging.value = null
}
</script>

<template>
  <div class="field-picker">
    <div class="field-picker-tokens">
      <span
        v-for="(value, index) in modelValue"
        :key="value"
        class="field-token"
        :class="{ dragging: dragging === index }"
        draggable="true"
        @dragstart="dragging = index"
        @dragend="dragging = null"
        @dragover.prevent
        @drop.prevent="onDrop(index)"
      >
        <span class="field-token-order">{{ index + 1 }}</span>
        {{ tokenLabel(value) }}
        <button type="button" :title="t('fieldPicker.moveEarlier')" :disabled="index === 0" @click="move(index, index - 1)">‹</button>
        <button type="button" :title="t('fieldPicker.moveLater')" :disabled="index === modelValue.length - 1" @click="move(index, index + 1)">›</button>
        <button type="button" :title="t('fieldPicker.remove')" @click="remove(index)">×</button>
      </span>
      <span v-if="!modelValue.length" class="muted">{{ t('fieldPicker.noneChosenYet') }}</span>
    </div>
    <div class="field-picker-search">
      <input
        class="form-control"
        v-model="query"
        type="search"
        :placeholder="placeholder ?? t('fieldPicker.searchFieldsToAdd')"
        @focus="open = true"
        @input="open = true; highlighted = 0"
        @blur="onBlur"
        @keydown="onKeydown"
      />
      <div v-if="open && matches.length" class="lookup-results">
        <div
          v-for="(option, index) in matches"
          :key="option.value"
          :class="{ active: index === highlighted }"
          @mousedown.prevent="add(option.value)"
        >
          <span v-if="option.group" class="muted">{{ option.group }} › </span>{{ option.label }}
        </div>
      </div>
    </div>
  </div>
</template>
