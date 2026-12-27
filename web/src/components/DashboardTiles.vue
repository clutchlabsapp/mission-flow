<script setup lang="ts">
// A dashboard's tiles, run as whoever is looking. Its own page and the home
// page both draw dashboards with this.
import { ref, watch } from 'vue'
import { api } from '../api'
import DashboardTileCard from './DashboardTileCard.vue'
import { formDetail, type Dashboard, type ObjectDetail, type TileResult } from '../types'
import { t } from '../i18n'
import { slowness } from '../slow'

const props = defineProps<{ id: string }>()
const emit = defineEmits<{ loaded: [dashboard: Dashboard] }>()

const dashboard = ref<Dashboard | null>(null)
const results = ref<TileResult[]>([])
const schemas = ref<Record<string, ObjectDetail>>({})
const error = ref('')
/** "Loading…" once a load takes longer than a moment. */
const loading = ref(false)
const track = slowness((on) => (loading.value = on))
const busy = ref(false)

function load() {
  return track(loadNow)
}

async function loadNow() {
  error.value = ''
  busy.value = true
  try {
    dashboard.value = await api.get<Dashboard>(`/dashboards/${props.id}`)
    emit('loaded', dashboard.value)
    results.value = await api.get<TileResult[]>(`/dashboards/${props.id}/run`)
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
  if (result?.fields) return formDetail(result.fields, t('common.entries'))
  return schemas.value[result?.objectApiName ?? ''] ?? null
}

watch(() => props.id, load, { immediate: true })
defineExpose({ load, busy })
</script>

<template>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <p v-if="loading" class="loading-note" role="status">{{ t('common.loading') }}</p>
  <template v-if="dashboard">
    <div v-if="dashboard.tiles.length" class="dashboard-grid">
      <DashboardTileCard
        v-for="tile in dashboard.tiles"
        :key="tile.id"
        :tile="tile"
        :result="resultFor(tile.id)"
        :schema="schemaFor(tile.id)"
      />
    </div>
    <div v-else class="empty">{{ t('dashboardTiles.noTilesYetEdit') }}</div>
  </template>
</template>
