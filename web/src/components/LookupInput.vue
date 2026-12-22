<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { afterTyping } from '../typing'
import { api } from '../api'
import type { LookupChoices } from '../types'
import { t } from '../i18n'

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

// Each search is numbered, so an answer that arrives after a newer search
// has started is dropped rather than shown over it.
let sequence = 0
async function search() {
  const mine = ++sequence
  try {
    let found: { choices: { id: string; label: string }[]; more: boolean }
    if (props.find) {
      found = await props.find(term.value)
    } else {
      const choices = await api.get<{ id: string; label: string }[]>(
        `/lookup/${props.referenceTo}?q=${encodeURIComponent(term.value)}`,
      )
      found = { choices, more: false }
    }
    if (mine !== sequence) return
    results.value = found.choices
    more.value = found.more
    failed.value = ''
  } catch (e) {
    if (mine !== sequence) return
    results.value = []
    failed.value = (e as Error).message
  }
  open.value = true
}

// Typing searches once the person pauses; focusing the box searches at once.
const searchAfterTyping = afterTyping(search)
function searchNow() {
  searchAfterTyping.cancel()
  search()
}
function close() {
  searchAfterTyping.cancel()
  sequence++
  open.value = false
}
onBeforeUnmount(() => searchAfterTyping.cancel())

function choose(result: { id: string; label: string }) {
  searchAfterTyping.cancel()
  sequence++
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
        :placeholder="t('lookupInput.search')"
        @input="searchAfterTyping()"
        @focus="searchNow"
        @blur="close"
      />
      <button v-if="modelValue" class="btn btn-outline-secondary" type="button" :disabled="disabled" @click="clear">×</button>
    </div>
    <div v-if="open && (results.length || find)" class="lookup-results">
      <div v-for="r in results" :key="r.id" @mousedown.prevent="choose(r)">{{ r.label }}</div>
      <div v-if="!results.length" class="muted">{{ failed || t('lookupInput.nothingMatches') }}</div>
      <div v-if="more" class="muted">{{ t('lookupInput.typeMoreToSee') }}</div>
    </div>
  </div>
</template>
