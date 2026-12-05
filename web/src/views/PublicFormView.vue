<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api, type ApiError } from '../api'
import FieldInput from '../components/FieldInput.vue'
import { shownValues, visibleQuestions, type PublicForm } from '../forms'
import { branding, logoUrl } from '../theme'

// A form anyone with the link can fill in. It sits outside the app's
// navigation and needs no sign-in. Calculations update as people type; the
// server works them out again when the entry is sent.
const route = useRoute()
const form = ref<PublicForm | null>(null)
const values = ref<Record<string, unknown>>({})
const fieldErrors = ref<Record<string, string>>({})
const error = ref('')
const closed = ref('')
const thanks = ref('')
const busy = ref(false)

const questions = computed(() => form.value?.sections.flatMap((s) => s.fields) ?? [])
const visible = computed(() => visibleQuestions(questions.value, values.value))
const shown = computed(() => shownValues(questions.value, values.value, visible.value))

async function load() {
  form.value = null
  closed.value = thanks.value = error.value = ''
  try {
    form.value = await api.get<PublicForm>(`/forms/${route.params.slug}`)
    const defaults: Record<string, unknown> = {}
    for (const q of questions.value) {
      if (q.defaultValue !== undefined && q.defaultValue !== null) defaults[q.apiName] = q.defaultValue
    }
    values.value = defaults
    document.title = form.value.title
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
    if (visible.value.has(q.apiName)) sent[q.apiName] = values.value[q.apiName] ?? null
  }
  try {
    const reply = await api.post<{ message: string }>(`/forms/${route.params.slug}/submit`, { values: sent })
    thanks.value = reply.message
    window.scrollTo({ top: 0 })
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

watch(() => route.params.slug, load, { immediate: true })
</script>

<template>
  <div class="public-form">
    <img v-if="logoUrl()" :src="logoUrl()!" :alt="branding.appName" class="login-logo" />
    <div v-if="closed" class="card card-body">
      <h1>{{ closed }}</h1>
    </div>
    <div v-else-if="thanks" class="card card-body">
      <h1>{{ form?.title }}</h1>
      <p class="thanks">{{ thanks }}</p>
      <button class="btn btn-outline-secondary" @click="again">Send another entry</button>
    </div>
    <form v-else-if="form" class="card" novalidate @submit.prevent="submit"><div class="card-body">
      <h1>{{ form.title }}</h1>
      <p v-if="form.description" class="muted description">{{ form.description }}</p>
      <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
      <div v-for="(section, i) in form.sections" :key="i" class="form-section">
        <div v-if="section.label && section.fields.some((q) => visible.has(q.apiName))" class="section-title">
          {{ section.label }}
        </div>
        <div class="grid cols-1">
          <template v-for="q in section.fields" :key="q.apiName">
            <FieldInput
              v-if="visible.has(q.apiName)"
              :model-value="shown[q.apiName]"
              @update:model-value="values[q.apiName] = $event"
              :field="q"
              :error="fieldErrors[q.apiName]"
            />
          </template>
        </div>
      </div>
      <button class="btn btn-primary" type="submit" :disabled="busy">
        {{ busy ? 'Sending…' : form.submitLabel || 'Submit' }}
      </button>
    </div></form>
  </div>
</template>

<style scoped>
.public-form { max-width: 680px; margin: 6vh auto; padding: 0 16px; }
.public-form h1 { font-size: 24px; margin-bottom: 8px; }
.description { white-space: pre-line; margin-bottom: 20px; }
.form-section { margin-bottom: 16px; }
.thanks { white-space: pre-line; font-size: 17px; margin: 12px 0 20px; }
</style>
