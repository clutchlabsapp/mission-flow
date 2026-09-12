<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../../api'

interface ObjectRow {
  apiName: string
  label: string
  labelPlural: string
  fieldCount: number
  recordCount: number
  isActive: boolean
}

const router = useRouter()
const objects = ref<ObjectRow[]>([])
const error = ref('')
const creating = ref(false)
const draft = ref({ apiName: '', label: '', labelPlural: '' })

async function load() {
  objects.value = await api.get<ObjectRow[]>('/admin/objects')
}

async function create() {
  error.value = ''
  try {
    await api.post('/admin/objects', {
      apiName: draft.value.apiName,
      label: draft.value.label,
      labelPlural: draft.value.labelPlural || `${draft.value.label}s`,
      nameField: 'name',
      sharingModel: 'publicRead',
      showInNavigation: true,
      fields: [{ apiName: 'name', label: 'Name', type: 'text', required: true, maxLength: 120 }],
      validationRules: [],
    })
    creating.value = false
    router.push(`/admin/objects/${draft.value.apiName}`)
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(load)
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Object Manager</h1>
      <div class="sub">Objects, fields, validation rules and layouts</div>
    </div>
    <button class="primary" @click="creating = !creating">New Object</button>
  </div>

  <div v-if="error" class="banner error">{{ error }}</div>

  <div v-if="creating" class="card">
    <div class="section-title">New object</div>
    <div class="grid cols-3">
      <div class="field">
        <label>API name <span class="req">*</span></label>
        <input v-model="draft.apiName" placeholder="grant" />
      </div>
      <div class="field">
        <label>Label <span class="req">*</span></label>
        <input v-model="draft.label" placeholder="Grant" />
      </div>
      <div class="field">
        <label>Plural label</label>
        <input v-model="draft.labelPlural" placeholder="Grants" />
      </div>
    </div>
    <div class="btn-row">
      <button class="primary" :disabled="!draft.apiName || !draft.label" @click="create">Create</button>
      <button @click="creating = false">Cancel</button>
    </div>
  </div>

  <div class="card">
    <div class="table-wrap">
      <table>
        <thead>
          <tr><th>Label</th><th>API name</th><th>Fields</th><th>Records</th><th></th></tr>
        </thead>
        <tbody>
          <tr v-for="object in objects" :key="object.apiName">
            <td>
              <router-link :to="`/admin/objects/${object.apiName}`">{{ object.labelPlural }}</router-link>
              <span v-if="!object.isActive" class="pill" style="margin-left: 6px">inactive</span>
            </td>
            <td class="muted">{{ object.apiName }}</td>
            <td>{{ object.fieldCount }}</td>
            <td>{{ object.recordCount }}</td>
            <td class="right">
              <router-link class="btn" :to="`/admin/objects/${object.apiName}/layout`">Layout</router-link>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
