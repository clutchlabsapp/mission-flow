<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import DashboardTileCard from '../components/DashboardTileCard.vue'
import { formDetail, type Dashboard, type ObjectDetail, type TileResult } from '../types'

const route = useRoute()
const dashboard = ref<Dashboard | null>(null)
const results = ref<TileResult[]>([])
const schemas = ref<Record<string, ObjectDetail>>({})
const error = ref('')
const busy = ref(false)

async function load() {
  error.value = ''
  busy.value = true
  try {
    dashboard.value = await api.get<Dashboard>(`/dashboards/${route.params.id}`)
    results.value = await api.get<TileResult[]>(`/dashboards/${route.params.id}/run`)
    // Tiles show field labels, which live on the object, not on the result.
    for (const result of results.value) {
      const object = result.objectApiName
      if (object && !schemas.value[object]) {
        schemas.value[object] = await api.get<ObjectDetail>(`/metadata/objects/${object}`)
      }
    }
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

const resultFor = (tileId: string) => results.value.find((r) => r.tileId === tileId)
/** A tile's field labels: its object's, or a form view's own. */
function schemaFor(tileId: string): ObjectDetail | null {
  const result = resultFor(tileId)
  if (result?.fields) return formDetail(result.fields)
  return schemas.value[result?.objectApiName ?? ''] ?? null
}

watch(() => route.params.id, load, { immediate: true })
</script>

<template>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <template v-if="dashboard">
    <div class="page-header">
      <div>
        <h1>{{ dashboard.name }}</h1>
        <div v-if="dashboard.description" class="sub">{{ dashboard.description }}</div>
      </div>
      <div class="btn-row">
        <button class="btn btn-outline-secondary" :disabled="busy" @click="load">{{ busy ? 'Refreshing…' : 'Refresh' }}</button>
        <router-link v-if="dashboard.canEdit" class="btn btn-outline-secondary" :to="`/dashboards/${dashboard.id}/edit`">Edit</router-link>
      </div>
    </div>

    <div v-if="dashboard.tiles.length" class="dashboard-grid">
      <DashboardTileCard
        v-for="tile in dashboard.tiles"
        :key="tile.id"
        :tile="tile"
        :result="resultFor(tile.id)"
        :schema="schemaFor(tile.id)"
      />
    </div>
    <div v-else class="empty">No tiles yet. Edit the dashboard to add one.</div>
  </template>
</template>
