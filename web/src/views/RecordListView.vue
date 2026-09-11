<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import FieldValue from '../components/FieldValue.vue'
import type { FieldDef, LayoutDef, ObjectDetail, RecordPage } from '../types'

const route = useRoute()
const detail = ref<ObjectDetail | null>(null)
const layout = ref<LayoutDef | null>(null)
const page = ref<RecordPage | null>(null)
const columns = ref<FieldDef[]>([])
const search = ref('')
const sortField = ref('')
const sortDirection = ref<'asc' | 'desc'>('asc')
const pageNumber = ref(1)
const error = ref('')

async function load() {
  error.value = ''
  const object = route.params.object as string
  try {
    detail.value = await api.get<ObjectDetail>(`/metadata/objects/${object}`)
    layout.value = await api.get<LayoutDef>(`/metadata/objects/${object}/layout`)
    columns.value = layout.value.listViewColumns
      .map((name) => detail.value!.schema.fields.find((f) => f.apiName === name))
      .filter((f): f is FieldDef => !!f)
    await loadRecords()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function loadRecords() {
  const object = route.params.object as string
  const params = new URLSearchParams({ page: String(pageNumber.value), pageSize: '25' })
  if (search.value) params.set('search', search.value)
  if (sortField.value) {
    params.set('sortField', sortField.value)
    params.set('sortDirection', sortDirection.value)
  }
  page.value = await api.get<RecordPage>(`/records/${object}?${params}`)
}

function sortBy(field: string) {
  if (sortField.value === field) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortField.value = field
    sortDirection.value = 'asc'
  }
  loadRecords()
}

function turnPage(delta: number) {
  pageNumber.value = Math.max(1, pageNumber.value + delta)
  loadRecords()
}

watch(() => route.params.object, () => {
  pageNumber.value = 1
  search.value = ''
  sortField.value = ''
  load()
}, { immediate: true })
</script>

<template>
  <div v-if="error" class="banner error">{{ error }}</div>
  <template v-if="detail">
    <div class="page-header">
      <div>
        <h1>{{ detail.schema.labelPlural }}</h1>
        <div class="sub">{{ page?.total ?? 0 }} record(s)</div>
      </div>
      <router-link v-if="detail.permission.create" class="btn primary" :to="`/o/${detail.schema.apiName}/new`">
        New {{ detail.schema.label }}
      </router-link>
    </div>

    <div class="card">
      <div class="toolbar">
        <input v-model="search" type="search" placeholder="Search…" @input="pageNumber = 1; loadRecords()" />
      </div>

      <table v-if="page && page.records.length" class="stack">
        <thead>
          <tr>
            <th v-for="column in columns" :key="column.apiName" @click="sortBy(column.apiName)">
              {{ column.label }}
              <span v-if="sortField === column.apiName">{{ sortDirection === 'asc' ? '▲' : '▼' }}</span>
            </th>
            <th>Owner</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="record in page.records" :key="record.id">
            <td v-for="(column, index) in columns" :key="column.apiName" :data-label="column.label">
              <router-link v-if="index === 0" :to="`/o/${detail.schema.apiName}/${record.id}`">
                <FieldValue :field="column" :value="record.data[column.apiName]" :reference="record.references[column.apiName]" />
              </router-link>
              <FieldValue v-else :field="column" :value="record.data[column.apiName]" :reference="record.references[column.apiName]" />
            </td>
            <td class="muted" data-label="Owner">{{ record.ownerName ?? '—' }}</td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty">No records yet.</div>

      <div v-if="page && page.total > page.pageSize" class="btn-row" style="margin-top: 14px">
        <button :disabled="pageNumber === 1" @click="turnPage(-1)">Previous</button>
        <span class="muted">Page {{ page.page }} of {{ Math.ceil(page.total / page.pageSize) }}</span>
        <button :disabled="pageNumber * page.pageSize >= page.total" @click="turnPage(1)">Next</button>
      </div>
    </div>
  </template>
</template>
