<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { session } from '../session'
import FieldValue from '../components/FieldValue.vue'
import HelpTip from '../components/HelpTip.vue'
import RecordComments from '../components/RecordComments.vue'
import RecordEmails from '../components/RecordEmails.vue'
import RecordFiles from '../components/RecordFiles.vue'
import RecordHistory from '../components/RecordHistory.vue'
import type { FieldDef, LayoutDef, ObjectDetail, RecordDTO, RelatedList, RecordPage } from '../types'
import { t } from '../i18n'
import { pageName } from '../pageTitle'

const route = useRoute()
const router = useRouter()
const detail = ref<ObjectDetail | null>(null)
const layout = ref<LayoutDef | null>(null)
const record = ref<RecordDTO | null>(null)
const related = ref<{ list: RelatedList; columns: FieldDef[]; page: RecordPage }[]>([])
const error = ref('')

const title = computed(() => {
  if (!record.value || !detail.value) return ''
  return String(record.value.data[detail.value.schema.nameField] ?? t('common.record'))
})

/** The page's h1: the record's name, or what it is when the record won't open. */
const heading = computed(() => title.value || detail.value?.schema.label || t('recordDetail.recordNotAvailable'))
// The browser tab names the record too.
watch(() => [title.value, route.fullPath], () => { pageName.value = title.value }, { immediate: true })

/** The record's email addresses, which an email from it offers as To. */
const emailAddresses = computed(() => {
  if (!record.value || !detail.value) return []
  return detail.value.schema.fields
    .filter((f) => f.type === 'email')
    .map((f) => record.value!.data[f.apiName])
    .filter((v): v is string => typeof v === 'string' && v.includes('@'))
})

function fieldDef(apiName: string) {
  return detail.value?.schema.fields.find((f) => f.apiName === apiName)
}

function canCreate(objectApiName: string) {
  return session.objects.find((o) => o.apiName === objectApiName)?.permission.create ?? false
}

/// Link to the child object's new-record form with the lookup back to this
/// record already filled in.
function newChildLink(childObject: string, viaField: string) {
  return `/o/${childObject}/new?${viaField}=${route.params.id}`
}

async function load() {
  error.value = ''
  const object = route.params.object as string
  const id = route.params.id as string
  try {
    detail.value = await api.get<ObjectDetail>(`/metadata/objects/${object}`)
    layout.value = await api.get<LayoutDef>(`/metadata/objects/${object}/layout`)
    record.value = await api.get<RecordDTO>(`/records/${object}/${id}`)
    related.value = await api.get(`/records/${object}/${id}/related`)
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function remove() {
  if (!confirm(t('recordDetail.deleteThisRecord'))) return
  try {
    await api.del(`/records/${route.params.object}/${route.params.id}`)
    router.push(`/o/${route.params.object}`)
  } catch (e) {
    error.value = (e as Error).message
  }
}

watch(() => [route.params.object, route.params.id], load, { immediate: true })
</script>

<template>
  <template v-if="record || error">
    <div class="page-header">
      <div>
        <div v-if="detail && record" class="sub">{{ detail.schema.label }}</div>
        <h1>{{ heading }}</h1>
        <div v-if="record" class="sub">{{ t('recordDetail.owner', { ownerName: record.ownerName ?? '—' }) }}</div>
      </div>
      <div v-if="record" class="btn-row">
        <router-link class="btn btn-outline-secondary" :to="`/o/${detail!.schema.apiName}`">{{ t('recordDetail.backToList') }}</router-link>
        <router-link v-if="record.canEdit" class="btn btn-primary" :to="`/o/${detail!.schema.apiName}/${record.id}/edit`">
          {{ t('common.edit') }}
        </router-link>
        <button v-if="record.canDelete" class="btn btn-outline-danger" @click="remove">{{ t('common.delete') }}</button>
      </div>
    </div>
    <div v-if="error" class="alert alert-danger">{{ error }}</div>
  </template>
  <template v-if="detail && record && layout">

    <div v-for="section in layout.sections" :key="section.label" class="card"><div class="card-body">
      <div class="section-title">{{ section.label }}</div>
      <div class="grid" :class="`cols-${section.columns}`">
        <div v-for="item in section.fields" :key="item.fieldApiName" class="field" :class="{ 'span-all': fieldDef(item.fieldApiName)?.type === 'repeat' }">
          <template v-if="fieldDef(item.fieldApiName)">
            <label>
              {{ fieldDef(item.fieldApiName)!.label }}
              <HelpTip
                v-if="fieldDef(item.fieldApiName)!.helpText"
                :text="fieldDef(item.fieldApiName)!.helpText!"
                :label="t('common.helpFor', { label: fieldDef(item.fieldApiName)!.label })"
              />
            </label>
            <div>
              <FieldValue :field="fieldDef(item.fieldApiName)!" :value="record.data[item.fieldApiName]" :reference="record.references[item.fieldApiName]" full />
            </div>
          </template>
        </div>
      </div>
    </div></div>

    <div v-for="entry in related" :key="entry.list.label" class="card"><div class="card-body">
      <div class="toolbar" style="justify-content: space-between">
        <div class="section-title" style="border: 0; margin: 0">
          {{ entry.list.label }} ({{ entry.page.total }})
        </div>
        <router-link
          v-if="canCreate(entry.list.childObject)"
          class="btn btn-outline-secondary"
          :to="newChildLink(entry.list.childObject, entry.list.viaField)"
        >
          {{ t('common.new') }}
        </router-link>
      </div>
      <table v-if="entry.page.records.length" class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th v-for="column in entry.columns" :key="column.apiName">{{ column.label }}</th>
            <th>{{ t('common.link') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="child in entry.page.records" :key="child.id">
            <td v-for="column in entry.columns" :key="column.apiName" :data-label="column.label">
              <FieldValue
                :field="column"
                :value="child.data[column.apiName]"
                :reference="child.references[column.apiName]"
              />
            </td>
            <td class="right" style="width: 70px">
              <router-link :to="`/o/${entry.list.childObject}/${child.id}`">{{ t('common.viewIt') }}</router-link>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty">{{ t('recordDetail.nothingHereYet') }}</div>
    </div></div>

    <RecordComments :object="String(route.params.object)" :record-id="String(route.params.id)" />

    <RecordEmails :object="String(route.params.object)" :record-id="String(route.params.id)" :addresses="emailAddresses" />

    <RecordFiles
      :object="String(route.params.object)"
      :record-id="String(route.params.id)"
      :can-edit="record.canEdit"
    />

    <div id="history">
      <RecordHistory :object="String(route.params.object)" :record-id="String(route.params.id)" />
    </div>
  </template>
</template>
