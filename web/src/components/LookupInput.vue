<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { api } from '../api'
import type { LookupChoices } from '../types'

// Picks a record by typing part of its name. In the app it searches the
// object as the signed-in user; on a form, find searches what the form
// offers instead.
const props = defineProps<{
  modelValue: unknown
  referenceTo?: string
  disabled?: boolean
  find?: (term: string, id?: string) => Promise<LookupChoices>
  inputId?: string
}>()
const emit = defineEmits<{ 'update:modelValue': [string | null] }>()

const term = ref('')
const results = ref<{ id: string; label: string }[]>([])
const open = ref(false)
const selectedLabel = ref('')
/** The record selectedLabel names; a reused input may now hold another. */
const labelled = ref('')
const more = ref(false)
const failed = ref('')

async function search() {
  failed.value = ''
  try {
    if (props.find) {
      const found = await props.find(term.value)
      results.value = found.choices
      more.value = found.more
    } else {
      results.value = await api.get<{ id: string; label: string }[]>(
        `/lookup/${props.referenceTo}?q=${encodeURIComponent(term.value)}`,
      )
      more.value = false
    }
  } catch (e) {
    results.value = []
    failed.value = (e as Error).message
  }
  open.value = true
}

function choose(result: { id: string; label: string }) {
  selectedLabel.value = result.label
  labelled.value = result.id
  term.value = result.label
  open.value = false
  emit('update:modelValue', result.id)
}

function clear() {
  term.value = ''
  selectedLabel.value = ''
  emit('update:modelValue', null)
}

async function loadCurrent() {
  if (!props.modelValue) {
    term.value = ''
    return
  }
  // A form's choice was labelled when it was picked; one it was
  // prefilled with is named by the form, if the form offers it.
  if (props.find) {
    const id = String(props.modelValue)
    if (labelled.value === id) {
      term.value = selectedLabel.value
      return
    }
    try {
      const found = await props.find('', id)
      selectedLabel.value = found.choices[0]?.label ?? ''
      labelled.value = id
    } catch { /* shown by its id */ }
    term.value = selectedLabel.value || String(props.modelValue)
    return
  }
  try {
    const matches = await api.get<{ id: string; label: string }[]>(
      `/lookup/${props.referenceTo}?id=${props.modelValue}`,
    )
    selectedLabel.value = matches[0]?.label ?? String(props.modelValue)
    term.value = selectedLabel.value
  } catch {
    term.value = String(props.modelValue)
  }
}

onMounted(loadCurrent)
watch(() => props.modelValue, loadCurrent)
</script>

<template>
  <div class="lookup">
    <div style="display: flex; gap: 6px">
      <input
        :id="inputId"
        class="form-control"
        v-model="term"
        :disabled="disabled"
        type="text"
        placeholder="Search…"
        @input="search"
        @focus="search"
        @blur="open = false"
      />
      <button v-if="modelValue" class="btn btn-outline-secondary" type="button" :disabled="disabled" @click="clear">×</button>
    </div>
    <div v-if="open && (results.length || find)" class="lookup-results">
      <div v-for="r in results" :key="r.id" @mousedown.prevent="choose(r)">{{ r.label }}</div>
      <div v-if="!results.length" class="muted">{{ failed || 'Nothing matches' }}</div>
      <div v-if="more" class="muted">Type more to see other matches</div>
    </div>
  </div>
</template>
