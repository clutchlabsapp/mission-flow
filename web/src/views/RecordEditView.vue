<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, type ApiError } from '../api'
import FieldInput from '../components/FieldInput.vue'
import type { LayoutDef, ObjectDetail, RecordDTO } from '../types'

const route = useRoute()
const router = useRouter()
const detail = ref<ObjectDetail | null>(null)
const layout = ref<LayoutDef | null>(null)
const values = ref<Record<string, unknown>>({})
const fieldErrors = ref<Record<string, string>>({})
const error = ref('')
const busy = ref(false)

const isNew = computed(() => !route.params.id)

function fieldDef(apiName: string) {
  return detail.value?.schema.fields.find((f) => f.apiName === apiName)
}

function editable(apiName: string) {
  return detail.value?.fieldAccess[apiName] === 'edit'
}

async function load() {
  error.value = ''
  const object = route.params.object as string
  detail.value = await api.get<ObjectDetail>(`/metadata/objects/${object}`)
  layout.value = await api.get<LayoutDef>(`/metadata/objects/${object}/layout`)
  if (isNew.value) {
    const defaults: Record<string, unknown> = {}
    for (const field of detail.value.schema.fields) {
      if (field.defaultValue !== undefined && field.defaultValue !== null) {
        defaults[field.apiName] = field.defaultValue
      }
    }
    values.value = defaults
  } else {
    const record = await api.get<RecordDTO>(`/records/${object}/${route.params.id}`)
    values.value = { ...record.data }
  }
}

async function save() {
  busy.value = true
  error.value = ''
  fieldErrors.value = {}
  const object = route.params.object as string
  const payload: Record<string, unknown> = {}
  for (const field of detail.value!.schema.fields) {
    if (editable(field.apiName)) payload[field.apiName] = values.value[field.apiName] ?? null
  }
  try {
    const saved = isNew.value
      ? await api.post<RecordDTO>(`/records/${object}`, { data: payload })
      : await api.patch<RecordDTO>(`/records/${object}/${route.params.id}`, { data: payload })
    router.push(`/o/${object}/${saved.id}`)
  } catch (e) {
    const apiError = e as ApiError
    error.value = apiError.message
    for (const item of apiError.fieldErrors ?? []) {
      if (item.field) fieldErrors.value[item.field] = item.message
    }
  } finally {
    busy.value = false
  }
}

watch(() => [route.params.object, route.params.id], load, { immediate: true })
</script>

<template>
  <template v-if="detail && layout">
    <div class="page-header">
      <h1>{{ isNew ? `New ${detail.schema.label}` : `Edit ${detail.schema.label}` }}</h1>
      <div class="btn-row">
        <button @click="router.back()">Cancel</button>
        <button class="primary" :disabled="busy" @click="save">{{ busy ? 'Saving…' : 'Save' }}</button>
      </div>
    </div>

    <div v-if="error" class="banner error">{{ error }}</div>

    <form class="card" @submit.prevent="save">
      <div v-for="section in layout.sections" :key="section.label" style="margin-bottom: 22px">
        <div class="section-title">{{ section.label }}</div>
        <div class="grid" :class="`cols-${section.columns}`">
          <template v-for="item in section.fields" :key="item.fieldApiName">
            <FieldInput
              v-if="fieldDef(item.fieldApiName)"
              v-model="values[item.fieldApiName]"
              :field="fieldDef(item.fieldApiName)!"
              :required="item.required"
              :disabled="item.readOnly || !editable(item.fieldApiName)"
              :error="fieldErrors[item.fieldApiName]"
            />
          </template>
        </div>
      </div>
    </form>
  </template>
</template>
