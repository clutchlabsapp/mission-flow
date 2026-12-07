<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, type ApiError } from '../api'
import FieldInput from '../components/FieldInput.vue'
import HelpTip from '../components/HelpTip.vue'
import { session } from '../session'
import { useUnsavedGuard } from '../unsaved'
import type { LayoutDef, ObjectDetail, RecordDTO, UserPublic } from '../types'

const route = useRoute()
const router = useRouter()
const detail = ref<ObjectDetail | null>(null)
const layout = ref<LayoutDef | null>(null)
const values = ref<Record<string, unknown>>({})
const fieldErrors = ref<Record<string, string>>({})
const error = ref('')
const busy = ref(false)
// Ownership decides who may edit a record, and on Tasks it is the assignee.
// Only administrators can hand a record to someone else.
const owners = ref<UserPublic[]>([])
const ownerId = ref<string | null>(null)

const isNew = computed(() => !route.params.id)

const { markSaved } = useUnsavedGuard(() => ({ values: values.value, ownerId: ownerId.value }))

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
  if (session.user?.isAdmin && !owners.value.length) {
    owners.value = (await api.get<UserPublic[]>('/admin/users')).filter((u) => u.isActive)
  }
  if (isNew.value) {
    const defaults: Record<string, unknown> = {}
    for (const field of detail.value.schema.fields) {
      // Auto-numbers keep their format string in defaultValue, and formulas are
      // computed — neither is a value to prefill.
      if (field.type === 'autoNumber' || field.type === 'formula') continue
      if (field.defaultValue !== undefined && field.defaultValue !== null) {
        defaults[field.apiName] = field.defaultValue
      }
      // ?person=<id> arrives from a related list's New button
      const fromQuery = route.query[field.apiName]
      if (typeof fromQuery === 'string' && fromQuery) defaults[field.apiName] = fromQuery
    }
    values.value = defaults
  } else {
    const record = await api.get<RecordDTO>(`/records/${object}/${route.params.id}`)
    values.value = { ...record.data }
    ownerId.value = record.ownerId ?? null
  }
  markSaved()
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
    const body = { data: payload, ownerId: session.user?.isAdmin ? ownerId.value : undefined }
    const saved = isNew.value
      ? await api.post<RecordDTO>(`/records/${object}`, body)
      : await api.patch<RecordDTO>(`/records/${object}/${route.params.id}`, body)
    markSaved()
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
        <button class="btn btn-outline-secondary" @click="router.back()">Cancel</button>
        <button class="btn btn-primary" :disabled="busy" @click="save">{{ busy ? 'Saving…' : 'Save' }}</button>
      </div>
    </div>

    <div v-if="error" class="alert alert-danger">{{ error }}</div>

    <form class="card" @submit.prevent="save"><div class="card-body">
      <div v-if="session.user?.isAdmin" style="margin-bottom: 22px">
        <div class="section-title">Ownership</div>
        <div class="grid cols-2">
          <div class="field">
            <label>
              Owner
              <HelpTip
                text="The owner can always edit and delete this record, whatever the object's sharing model says. On a Task, the owner is the person the task is assigned to. Only administrators can change it. [Permissions](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/permissions.md)"
                label="Help for Owner"
              />
            </label>
            <select class="form-select" v-model="ownerId">
              <option :value="null">{{ isNew ? 'Me' : 'Unchanged' }}</option>
              <option v-for="user in owners" :key="user.id" :value="user.id">{{ user.name }}</option>
            </select>
          </div>
        </div>
      </div>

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
    </div></form>
  </template>
</template>
