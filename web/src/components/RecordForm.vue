<script setup lang="ts">
// The fields of one record, laid out by its object's page layout, to fill in
// and save. The edit page uses it, and so does a home page's new-record form.
import { computed, nextTick, ref, watch } from 'vue'
import { api, type ApiError } from '../api'
import FieldInput from './FieldInput.vue'
import HelpTip from './HelpTip.vue'
import { focusFirst } from '../focusFirst'
import { lookupsPicked } from '../lookups'
import { session } from '../session'
import { useUnsavedGuard } from '../unsaved'
import type { LayoutDef, ObjectDetail, RecordDTO, UserPublic } from '../types'
import { t } from '../i18n'

const props = withDefaults(defineProps<{
  object: string
  /** The record to edit; none for a new one. */
  recordId?: string
  /** Values a new record starts with, such as a related list's parent. */
  defaults?: Record<string, unknown>
  /** On its own page: asks before leaving with unsaved changes, and lets
   *  administrators pick the owner. */
  page?: boolean
}>(), { recordId: undefined, defaults: () => ({}), page: false })
const emit = defineEmits<{ saved: [record: RecordDTO]; loaded: [detail: ObjectDetail] }>()

const detail = ref<ObjectDetail | null>(null)
const layout = ref<LayoutDef | null>(null)
const values = ref<Record<string, unknown>>({})
const fieldErrors = ref<Record<string, string>>({})
const error = ref('')
const busy = ref(false)
// The record as it was opened, and as someone else saved it since when a
// save was refused for that.
const opened = ref<RecordDTO | null>(null)
const theirs = ref<RecordDTO | null>(null)
const root = ref<HTMLFormElement | null>(null)
// Ownership decides who may edit a record, and on Tasks it is the assignee.
// Only administrators can hand a record to someone else.
const owners = ref<UserPublic[]>([])
const ownerId = ref<string | null>(null)
const choosesOwner = computed(() => props.page && !!session.user?.isAdmin)

const isNew = computed(() => !props.recordId)
const state = () => ({ values: values.value, ownerId: ownerId.value })
const guard = props.page ? useUnsavedGuard(state) : null
const markSaved = () => guard?.markSaved()

function fieldDef(apiName: string) {
  return detail.value?.schema.fields.find((f) => f.apiName === apiName)
}

/** The record's country, which a state field offers the states of. */
const countryValue = computed(() => {
  const country = detail.value?.schema.fields.find((f) => f.valueList === 'countries')
  return country ? values.value[country.apiName] : undefined
})

function editable(apiName: string) {
  return detail.value?.fieldAccess[apiName] === 'edit'
}

function startValues() {
  const start: Record<string, unknown> = {}
  for (const field of detail.value!.schema.fields) {
    // Auto-numbers keep their format string in defaultValue, and formulas and
    // roll-ups are worked out — none is a value to prefill.
    if (field.type === 'autoNumber' || field.type === 'formula' || field.type === 'rollup') continue
    if (field.defaultValue !== undefined && field.defaultValue !== null) start[field.apiName] = field.defaultValue
    const given = props.defaults[field.apiName]
    if (given !== undefined && given !== null && given !== '') start[field.apiName] = given
  }
  return start
}

async function load() {
  error.value = ''
  detail.value = await api.get<ObjectDetail>(`/metadata/objects/${props.object}`)
  layout.value = await api.get<LayoutDef>(`/metadata/objects/${props.object}/layout`)
  emit('loaded', detail.value)
  if (choosesOwner.value && !owners.value.length) {
    owners.value = (await api.get<UserPublic[]>('/admin/users')).filter((u) => u.isActive)
  }
  if (isNew.value) {
    values.value = startValues()
  } else {
    const record = await api.get<RecordDTO>(`/records/${props.object}/${props.recordId}`)
    opened.value = record
    theirs.value = null
    values.value = { ...record.data }
    ownerId.value = record.ownerId ?? null
  }
  markSaved()
  // A new record on its own page starts with the cursor in its first box, so
  // people can type straight away. The owner comes after the layout's fields.
  if (isNew.value && props.page) {
    await nextTick()
    focusFirst(root.value)
  }
}

/** Saves the record. Resolves to it, or to null when the save was refused. */
async function save(): Promise<RecordDTO | null> {
  if (!lookupsPicked(root.value)) return null
  busy.value = true
  error.value = ''
  fieldErrors.value = {}
  // An existing record sends only what was changed here, so a save never
  // puts back a field someone else changed.
  const payload: Record<string, unknown> = {}
  for (const field of detail.value!.schema.fields) {
    if (!editable(field.apiName)) continue
    const value = values.value[field.apiName] ?? null
    if (isNew.value || !same(value, opened.value?.data[field.apiName])) payload[field.apiName] = value
  }
  try {
    const body = { data: payload, ownerId: choosesOwner.value ? ownerId.value : undefined }
    const saved = isNew.value
      ? await api.post<RecordDTO>(`/records/${props.object}`, body)
      : await api.patch<RecordDTO>(`/records/${props.object}/${props.recordId}`, { ...body, updatedAt: opened.value?.updatedAt })
    if (!isNew.value) opened.value = saved
    theirs.value = null
    markSaved()
    emit('saved', saved)
    return saved
  } catch (e) {
    const apiError = e as ApiError
    if (apiError.status === 409 && !isNew.value) {
      theirs.value = await api.get<RecordDTO>(`/records/${props.object}/${props.recordId}`)
    }
    error.value = apiError.message
    for (const item of apiError.fieldErrors ?? []) {
      if (item.field) fieldErrors.value[item.field] = item.message
    }
    return null
  } finally {
    busy.value = false
  }
}

/** Whether two field values are the same, empty counting as empty. */
function same(a: unknown, b: unknown) {
  return JSON.stringify(a ?? null) === JSON.stringify(b ?? null)
}

/** The fields someone else changed since this form opened the record. */
const theirChanges = computed(() => {
  if (!theirs.value || !opened.value || !detail.value) return []
  return detail.value.schema.fields
    .filter((f) => !same(theirs.value!.data[f.apiName], opened.value!.data[f.apiName]))
    .map((f) => ({
      label: f.label,
      theirs: shown(theirs.value!.data[f.apiName]),
      yours: same(values.value[f.apiName], opened.value!.data[f.apiName]) ? t('recordForm.notChanged') : shown(values.value[f.apiName]),
    }))
})

function shown(value: unknown) {
  if (value === null || value === undefined || value === '') return '—'
  return typeof value === 'object' ? JSON.stringify(value) : String(value)
}

/** Drops the changes made here and shows the record as it is now. */
async function takeTheirs() {
  await load()
}

/** Saves the changes made here over the other person's. */
async function keepMine() {
  opened.value = { ...theirs.value!, data: opened.value!.data }
  await save()
}

/** Starts a new record again, after one was saved. */
function reset() {
  if (!detail.value) return
  values.value = startValues()
  fieldErrors.value = {}
  error.value = ''
  markSaved()
}

watch(() => [props.object, props.recordId], load, { immediate: true })
defineExpose({ save, reset, busy, detail })
</script>

<template>
  <div v-if="theirs" class="alert alert-warning" role="alert">
    <p>{{ t('recordForm.someoneElseSaved') }}</p>
    <table v-if="theirChanges.length" class="table table-sm">
      <thead>
        <tr>
          <th>{{ t('common.field') }}</th>
          <th>{{ t('recordForm.theirs') }}</th>
          <th>{{ t('recordForm.yours') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="change in theirChanges" :key="change.label">
          <td>{{ change.label }}</td>
          <td>{{ change.theirs }}</td>
          <td>{{ change.yours }}</td>
        </tr>
      </tbody>
    </table>
    <button type="button" class="btn btn-sm btn-outline-secondary me-2" :disabled="busy" @click="takeTheirs">{{ t('recordForm.useTheirs') }}</button>
    <button type="button" class="btn btn-sm btn-warning" :disabled="busy" @click="keepMine">{{ t('recordForm.keepMine') }}</button>
  </div>
  <div v-else-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <form v-if="detail && layout" ref="root" class="record-form" @submit.prevent="save">
    <div v-for="section in layout.sections" :key="section.label" style="margin-bottom: 22px">
      <div class="section-title">{{ section.label }}</div>
      <div class="grid" :class="`cols-${section.columns}`">
        <template v-for="item in section.fields" :key="item.fieldApiName">
          <FieldInput
            v-if="fieldDef(item.fieldApiName)"
            v-model="values[item.fieldApiName]"
            :field="fieldDef(item.fieldApiName)!"
            :country="countryValue"
            :required="item.required"
            :disabled="item.readOnly || !editable(item.fieldApiName)"
            :error="fieldErrors[item.fieldApiName]"
          />
        </template>
      </div>
    </div>
    <div v-if="choosesOwner" style="margin-bottom: 22px">
      <div class="section-title">{{ t('recordForm.ownership') }}</div>
      <div class="grid cols-2">
        <div class="field">
          <label for="record-owner">
            {{ t('common.owner') }}
            <HelpTip
              :text="t('recordForm.theOwnerCanAlways')"
              :label="t('recordForm.helpForOwner')"
            />
          </label>
          <select id="record-owner" class="form-select" v-model="ownerId">
            <option :value="null">{{ isNew ? t('recordForm.me') : t('recordForm.unchanged') }}</option>
            <option v-for="user in owners" :key="user.id" :value="user.id">{{ user.name }}</option>
          </select>
        </div>
      </div>
    </div>

    <slot :busy="busy" />
  </form>
</template>
