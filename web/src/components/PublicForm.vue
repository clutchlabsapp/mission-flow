<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { api, type ApiError } from '../api'
import FormFields from './FormFields.vue'
import { prefilledRows, workForm, type Prefill, type PublicForm, type Related } from '../forms'
import { followRelated } from '../related'
import type { LookupChoices } from '../types'

// A form anyone can fill in, with no sign-in: on its own page, or embedded
// on another site. Calculations update as people type; the server works
// them out again when the entry is sent. A prefill counts as a default,
// apart from prefilled rows, which start as the rows to edit.
const props = defineProps<{ slug: string; prefill: Prefill }>()
const emit = defineEmits<{ loaded: [form: PublicForm] }>()

const root = ref<HTMLElement | null>(null)
const form = ref<PublicForm | null>(null)
const values = ref<Record<string, unknown>>({})
const fieldErrors = ref<Record<string, string>>({})
const error = ref('')
const closed = ref('')
const thanks = ref('')
const busy = ref(false)

const questions = computed(() => form.value?.sections.flatMap((s) => s.fields) ?? [])
/** What lookups let formulas read of the records picked, as their
 *  choices carry it. */
const related = reactive<Related>({})
const worked = computed(() => workForm(questions.value, values.value, props.prefill, related))
const visible = computed(() => worked.value.visible)

/** A lookup offers what the server says, given the answers so far. */
const find = followRelated(related, () => questions.value, () => worked.value, (question, search, row = 0, id) =>
  api.post<LookupChoices>(`/forms/${props.slug}/lookup/${question}`, { values: values.value, prefill: props.prefill, search, row, id }))

async function load() {
  form.value = null
  closed.value = thanks.value = error.value = ''
  try {
    form.value = await api.get<PublicForm>(`/forms/${props.slug}`)
    // Defaults are shown, not filled in, so a calculated one can follow
    // the other answers until something is typed.
    const start: Record<string, unknown> = {}
    for (const q of form.value.sections.flatMap((s) => s.fields)) {
      const rows = q.type === 'repeat' ? prefilledRows(props.prefill, q.apiName) : null
      if (rows) start[q.apiName] = rows.map((row) => ({ ...row }))
    }
    values.value = start
    emit('loaded', form.value)
  } catch (e) {
    closed.value = (e as Error).message
  }
}

async function submit() {
  busy.value = true
  error.value = ''
  fieldErrors.value = {}
  // Only what is asked is sent; the server ignores anything else anyway.
  const sent: Record<string, unknown> = {}
  for (const q of questions.value) {
    // A question never touched is left out, so it takes its default.
    if (visible.value.has(q.apiName) && values.value[q.apiName] !== undefined) sent[q.apiName] = values.value[q.apiName]
  }
  try {
    const reply = await api.post<{ message: string }>(`/forms/${props.slug}/submit`, { values: sent, prefill: props.prefill })
    thanks.value = reply.message
    // The thanks replaces the form, so bring its top into view: on another
    // site the form may sit anywhere down the page.
    if (root.value && root.value.getBoundingClientRect().top < 0) root.value.scrollIntoView({ block: 'start' })
  } catch (e) {
    const apiError = e as ApiError
    error.value = apiError.fieldErrors?.length ? 'Please check the answers marked below.' : apiError.message
    for (const item of apiError.fieldErrors ?? []) {
      if (item.field && visible.value.has(item.field)) fieldErrors.value[item.field] = item.message
      else error.value = item.message
    }
  } finally {
    busy.value = false
  }
}

function again() {
  thanks.value = ''
  load()
}

watch(() => props.slug, load, { immediate: true })
</script>

<template>
  <div ref="root" class="mf-form">
    <div v-if="closed" class="card card-body">
      <h1>{{ closed }}</h1>
    </div>
    <div v-else-if="thanks" class="card card-body">
      <h1>{{ form?.title }}</h1>
      <p class="thanks">{{ thanks }}</p>
      <button class="btn btn-outline-secondary" type="button" @click="again">Send another entry</button>
    </div>
    <form v-else-if="form" class="card" novalidate @submit.prevent="submit"><div class="card-body">
      <h1>{{ form.title }}</h1>
      <p v-if="form.description" class="muted description">{{ form.description }}</p>
      <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
      <FormFields :sections="form.sections" :values="values" :worked="worked" :errors="fieldErrors" :find="find" />
      <button class="btn btn-primary" type="submit" :disabled="busy">
        {{ busy ? 'Sending…' : form.submitLabel || 'Submit' }}
      </button>
    </div></form>
  </div>
</template>

<style scoped>
.mf-form h1 { font-size: 24px; margin-bottom: 8px; }
.description { white-space: pre-line; margin-bottom: 20px; }
.thanks { white-space: pre-line; font-size: 17px; margin: 12px 0 20px; }
</style>
