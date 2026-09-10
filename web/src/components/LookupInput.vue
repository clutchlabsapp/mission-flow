<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { api } from '../api'

const props = defineProps<{ modelValue: unknown; referenceTo: string; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [string | null] }>()

const term = ref('')
const results = ref<{ id: string; label: string }[]>([])
const open = ref(false)
const selectedLabel = ref('')

async function search() {
  results.value = await api.get<{ id: string; label: string }[]>(
    `/lookup/${props.referenceTo}?q=${encodeURIComponent(term.value)}`,
  )
  open.value = true
}

function choose(result: { id: string; label: string }) {
  selectedLabel.value = result.label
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
  try {
    const record = await api.get<{ data: Record<string, unknown> }>(
      `/records/${props.referenceTo}/${props.modelValue}`,
    )
    const label = Object.values(record.data).find((v) => typeof v === 'string' && v) ?? String(props.modelValue)
    selectedLabel.value = String(label)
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
        v-model="term"
        :disabled="disabled"
        type="text"
        placeholder="Search…"
        @input="search"
        @focus="search"
      />
      <button v-if="modelValue" type="button" :disabled="disabled" @click="clear">×</button>
    </div>
    <div v-if="open && results.length" class="lookup-results">
      <div v-for="r in results" :key="r.id" @mousedown.prevent="choose(r)">{{ r.label }}</div>
    </div>
  </div>
</template>
