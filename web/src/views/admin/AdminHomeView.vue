<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import { labelFromApiName, pluralize } from '../../labels'
import { t } from '../../i18n'

interface ObjectRow {
  apiName: string
  label: string
  labelPlural: string
  fieldCount: number
  recordCount: number
  isActive: boolean
}

const objects = ref<ObjectRow[]>([])
const error = ref('')
const creating = ref(false)
const draft = ref({ apiName: '', label: '', labelPlural: '' })
// The labels follow the API name until the admin types one of their own.
const labelTouched = ref(false)
const pluralTouched = ref(false)

watch(() => draft.value.apiName, (apiName) => {
  if (!labelTouched.value) draft.value.label = labelFromApiName(apiName)
})
watch(() => draft.value.label, (label) => {
  if (!pluralTouched.value) draft.value.labelPlural = pluralize(label)
})

function startCreating() {
  creating.value = !creating.value
  draft.value = { apiName: '', label: '', labelPlural: '' }
  labelTouched.value = false
  pluralTouched.value = false
}

async function load() {
  objects.value = await api.get<ObjectRow[]>('/admin/objects')
}

async function create() {
  error.value = ''
  try {
    await api.post('/admin/objects', {
      apiName: draft.value.apiName,
      label: draft.value.label,
      labelPlural: draft.value.labelPlural || pluralize(draft.value.label),
      nameField: 'name',
      sharingModel: 'publicRead',
      showInNavigation: true,
      fields: [{ apiName: 'name', label: t('adminHome.name'), type: 'text', required: true, maxLength: 120 }],
      validationRules: [],
    })
    // A full load rather than a router push: the nav, lookups and every
    // object picker read the object list once at startup.
    window.location.assign(`/admin/objects/${draft.value.apiName}`)
  } catch (e) {
    error.value = (e as Error).message
  }
}

// The Setup overview's New object button opens the form straight away.
const route = useRoute()
onMounted(() => {
  if (route.query.new) startCreating()
  load()
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('adminHome.objectManager') }}</h1>
      <div class="sub">{{ t('adminHome.objectsFieldsValidationRules') }}</div>
    </div>
    <button class="btn btn-primary" @click="startCreating">{{ t('adminHome.newObject') }}</button>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-if="creating" class="card"><div class="card-body">
    <div class="section-title">{{ t('adminHome.newObject2') }}</div>
    <div class="grid cols-3">
      <div class="field">
        <label for="admin-api-name">{{ t('adminHome.apiName') }} <span class="req">*</span></label>
        <input id="admin-api-name" class="form-control" v-model="draft.apiName" :placeholder="t('adminHome.grant')" />
      </div>
      <div class="field">
        <label for="admin-label">{{ t('adminHome.label') }} <span class="req">*</span></label>
        <input id="admin-label" class="form-control" v-model="draft.label" :placeholder="t('adminHome.grant2')" @input="labelTouched = true" />
      </div>
      <div class="field">
        <label for="admin-plural-label">{{ t('adminHome.pluralLabel') }}</label>
        <input id="admin-plural-label" class="form-control" v-model="draft.labelPlural" :placeholder="t('adminHome.grants')" @input="pluralTouched = true" />
      </div>
    </div>
    <div class="btn-row">
      <button class="btn btn-primary" :disabled="!draft.apiName || !draft.label" @click="create">{{ t('adminHome.create') }}</button>
      <button class="btn btn-outline-secondary" @click="creating = false">{{ t('adminHome.cancel') }}</button>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead>
          <tr><th>{{ t('adminHome.label') }}</th><th>{{ t('adminHome.apiName') }}</th><th>{{ t('adminHome.fields') }}</th><th>{{ t('adminHome.records') }}</th><th>{{ t('adminHome.actions') }}</th></tr>
        </thead>
        <tbody>
          <tr v-for="object in objects" :key="object.apiName">
            <td>
              <router-link :to="`/admin/objects/${object.apiName}`">{{ object.labelPlural }}</router-link>
              <span v-if="!object.isActive" class="badge rounded-pill bg-body-secondary text-body-secondary" style="margin-left: 6px">{{ t('adminHome.inactive') }}</span>
            </td>
            <td class="muted">{{ object.apiName }}</td>
            <td>{{ object.fieldCount }}</td>
            <td>{{ object.recordCount }}</td>
            <td class="right">
              <router-link class="btn btn-outline-secondary" :to="`/admin/objects/${object.apiName}/layout`">{{ t('adminHome.layout') }}</router-link>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
</template>
