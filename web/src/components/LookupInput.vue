<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { afterTyping } from '../typing'
import { api } from '../api'
import type { LookupChoices } from '../types'
import { t } from '../i18n'

// Picks a record by typing part of its name. In the app it searches the
// object as the signed-in user; on a form, find searches what the form
// offers instead. Typed text that no record was picked for is never saved, so
// the box is invalid until one is picked or the text is cleared.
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

const box = ref<HTMLInputElement | null>(null)
const problemId = useId()
/** Whether to say the text is no pick yet: once they leave the box or try
 *  to save, not while they type. */
const told = ref(false)
const unpicked = computed(() => !props.disabled && !!term.value.trim() && term.value.trim() !== selectedLabel.value.trim())
const problem = computed(() => (unpicked.value ? t('lookupInput.pickOne') : ''))
watch(problem, (text) => box.value?.setCustomValidity(text), { flush: 'post' })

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
/** An emptied box means no record, not the one it held. */
function typed() {
  told.value = false
  if (!term.value.trim() && props.modelValue) {
    searchAfterTyping.cancel()
    clear()
    return
  }
  searchAfterTyping()
}
function close() {
  searchAfterTyping.cancel()
  sequence++
  open.value = false
  told.value = true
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
    term.value = selectedLabel.value = labelled.value = ''
    return
  }
  // A record picked here is already labelled; one the box starts with is
  // named by the form, if the form offers it, or by the app.
  const id = String(props.modelValue)
  if (labelled.value !== id) {
    let label = ''
    try {
      const matches = props.find
        ? (await props.find('', id)).choices
        : await api.get<{ id: string; label: string }[]>(`/lookup/${props.referenceTo}?id=${id}`)
      label = matches[0]?.label ?? ''
    } catch { /* shown by its id */ }
    // Cleared or changed while its name was on the way: the name is no longer this box's.
    if (String(props.modelValue ?? '') !== id || labelled.value === id) return
    selectedLabel.value = label || id
    labelled.value = id
  }
  term.value = selectedLabel.value
}

onMounted(loadCurrent)
watch(() => props.modelValue, loadCurrent)
</script>

<template>
  <div class="lookup">
    <div style="display: flex; gap: 6px">
      <input
        ref="box"
        :id="inputId"
        class="form-control"
        v-model="term"
        :disabled="disabled"
        type="text"
        :placeholder="t('lookupInput.search')"
        :aria-invalid="told && unpicked ? true : undefined"
        :aria-describedby="told && unpicked ? problemId : undefined"
        @input="typed"
        @invalid="told = true"
        @focus="searchNow"
        @blur="close"
      />
      <button v-if="modelValue" class="btn btn-outline-secondary" type="button" :disabled="disabled" @click="clear">×</button>
    </div>
    <div v-if="open" class="lookup-results">
      <div v-for="r in results" :key="r.id" @mousedown.prevent="choose(r)">{{ r.label }}</div>
      <div v-if="!results.length" class="muted">{{ failed || t('lookupInput.nothingMatches') }}</div>
      <div v-if="more" class="muted">{{ t('lookupInput.typeMoreToSee') }}</div>
    </div>
    <div v-if="told && unpicked" :id="problemId" class="error" role="alert">{{ problem }}</div>
  </div>
</template>
