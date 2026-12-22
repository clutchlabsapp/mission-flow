<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import HelpTip from '../components/HelpTip.vue'
import { session } from '../session'
import { useUnsavedGuard } from '../unsaved'
import type { Dashboard, DashboardTile, SavedView, TileKind, ViewVisibility } from '../types'

const route = useRoute()
const router = useRouter()

const name = ref('')
const description = ref('')
const tiles = ref<DashboardTile[]>([])
const visibility = ref<ViewVisibility>('private')
const visibleToProfiles = ref<string[]>([])
const views = ref<SavedView[]>([])
const profiles = ref<{ id: string; name: string }[]>([])
const error = ref('')

const isNew = computed(() => !route.params.id)

const { markSaved } = useUnsavedGuard(() => ({
  name: name.value,
  description: description.value,
  tiles: tiles.value,
  visibility: visibility.value,
  visibleToProfiles: visibleToProfiles.value,
}))

const kinds: { value: TileKind; label: string; needsGroups: boolean }[] = [
  { value: 'metric', label: 'Big number', needsGroups: false },
  { value: 'gauge', label: 'Progress to a target', needsGroups: false },
  { value: 'column', label: 'Column chart', needsGroups: true },
  { value: 'bar', label: 'Bar chart', needsGroups: true },
  { value: 'line', label: 'Line chart', needsGroups: true },
  { value: 'pie', label: 'Pie chart', needsGroups: true },
  { value: 'donut', label: 'Donut chart', needsGroups: true },
  { value: 'table', label: 'The view’s own table', needsGroups: false },
]

function viewFor(tile: DashboardTile): SavedView | undefined {
  return views.value.find((v) => v.id === tile.viewId)
}

/** Which figures a tile can draw: the record count, plus the view's totals. */
function measures(tile: DashboardTile): { value: string; label: string }[] {
  const view = viewFor(tile)
  const options = [{ value: 'count', label: 'Number of records' }]
  for (const aggregate of view?.definition.aggregates ?? []) {
    if (!aggregate.field) continue
    options.push({
      value: `${aggregate.function}:${aggregate.field}`,
      label: `${aggregate.function} of ${aggregate.field}`,
    })
  }
  return options
}

/** A chart needs groups to plot, which only a summarized view has. */
function kindsFor(tile: DashboardTile) {
  const summarized = (viewFor(tile)?.definition.summarizeBy.length ?? 0) > 0
  return kinds.filter((kind) => summarized || !kind.needsGroups)
}

async function load() {
  views.value = await api.get<SavedView[]>('/views')
  profiles.value = session.user?.isAdmin ? await api.get('/admin/profiles') : []
  if (!isNew.value) {
    const dashboard = await api.get<Dashboard>(`/dashboards/${route.params.id}`)
    name.value = dashboard.name
    description.value = dashboard.description ?? ''
    tiles.value = dashboard.tiles
    visibility.value = dashboard.visibility
    visibleToProfiles.value = dashboard.visibleToProfiles
  }
  markSaved()
}

function addTile() {
  const view = views.value[0]
  if (!view) return
  tiles.value.push({
    id: crypto.randomUUID(),
    viewId: view.id,
    title: '',
    kind: 'metric',
    measure: 'count',
    target: null,
    width: 1,
  })
}

function onViewChange(tile: DashboardTile) {
  // The new view may not have the figure or the groups the old one did.
  if (!measures(tile).some((m) => m.value === tile.measure)) tile.measure = 'count'
  if (!kindsFor(tile).some((k) => k.value === tile.kind)) tile.kind = 'metric'
}

function move(index: number, delta: number) {
  const next = index + delta
  if (next < 0 || next >= tiles.value.length) return
  const [tile] = tiles.value.splice(index, 1)
  tiles.value.splice(next, 0, tile)
}

function toggleProfile(id: string, checked: boolean) {
  const set = new Set(visibleToProfiles.value)
  checked ? set.add(id) : set.delete(id)
  visibleToProfiles.value = [...set]
}

async function save() {
  error.value = ''
  try {
    const body = {
      name: name.value,
      description: description.value,
      tiles: tiles.value,
      visibility: visibility.value,
      visibleToProfiles: visibleToProfiles.value,
    }
    const saved = isNew.value
      ? await api.post<Dashboard>('/dashboards', body)
      : await api.patch<Dashboard>(`/dashboards/${route.params.id}`, body)
    markSaved()
    router.push(`/dashboards/${saved.id}`)
  } catch (e) {
    error.value = (e as Error).message
  }
}

watch(() => route.params.id, load, { immediate: true })
</script>

<template>
  <div class="page-header">
    <h1>{{ isNew ? 'New Dashboard' : 'Edit Dashboard' }}</h1>
    <div class="btn-row">
      <button class="btn btn-primary" :disabled="!name" @click="save">Save</button>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div class="card"><div class="card-body">
    <div class="grid cols-2">
      <div class="field">
        <label for="dashboard-name">Dashboard name <span class="req">*</span></label>
        <input id="dashboard-name" class="form-control" v-model="name" type="text" maxlength="80" />
      </div>
      <div class="field">
        <label for="dashboard-who-can-see-it">
          Who can see it
          <HelpTip
            text="Sharing the dashboard does not share the views on it. Each tile is run as whoever is looking, so a tile whose view they cannot see says so instead of showing a number."
            label="Help for dashboard visibility"
          />
        </label>
        <select id="dashboard-who-can-see-it" class="form-select" v-model="visibility">
          <option value="private">Only me</option>
          <option value="shared">Everyone</option>
          <option value="profiles">Chosen profiles</option>
        </select>
      </div>
    </div>
    <div class="field">
      <label for="dashboard-description">Description</label>
      <input id="dashboard-description" class="form-control" v-model="description" type="text" />
    </div>
    <div v-if="visibility === 'profiles'" class="field">
      <label>Profiles</label>
      <label v-for="profile in profiles" :key="profile.id" style="display: flex; gap: 6px; color: var(--text)">
        <input
          class="form-check-input"
          type="checkbox"
          :checked="visibleToProfiles.includes(profile.id)"
          @change="toggleProfile(profile.id, ($event.target as HTMLInputElement).checked)"
        />
        {{ profile.name }}
      </label>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      Tiles
      <HelpTip
        text="Each tile draws one figure from one view: its record count, or one of its totals. Charts need a **summarized** view — one with a grouping — because that is what has groups to plot. A big number or progress tile can use any view, including one with totals but no grouping. [Dashboards](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/guide/dashboards.md)"
        label="Help for tiles"
      />
    </div>

    <div v-for="(tile, index) in tiles" :key="tile.id" class="card tile-editor"><div class="card-body">
      <div class="grid cols-3">
        <div class="field">
          <label :for="`dashboard-view-${index}`">View</label>
          <select :id="`dashboard-view-${index}`" class="form-select" v-model="tile.viewId" @change="onViewChange(tile)">
            <option v-for="view in views" :key="view.id" :value="view.id">{{ view.name }}</option>
          </select>
        </div>
        <div class="field">
          <label :for="`dashboard-draw-it-as-${index}`">Draw it as</label>
          <select :id="`dashboard-draw-it-as-${index}`" class="form-select" v-model="tile.kind">
            <option v-for="kind in kindsFor(tile)" :key="kind.value" :value="kind.value">{{ kind.label }}</option>
          </select>
        </div>
        <div class="field">
          <label :for="`dashboard-figure-${index}`">Figure</label>
          <select :id="`dashboard-figure-${index}`" class="form-select" v-model="tile.measure">
            <option v-for="measure in measures(tile)" :key="measure.value" :value="measure.value">
              {{ measure.label }}
            </option>
          </select>
        </div>
        <div class="field">
          <label :for="`dashboard-title-${index}`">Title</label>
          <input :id="`dashboard-title-${index}`" class="form-control" v-model="tile.title as string" type="text" :placeholder="viewFor(tile)?.name" />
        </div>
        <div class="field">
          <label :for="`dashboard-width-${index}`">Width</label>
          <select :id="`dashboard-width-${index}`" class="form-select" v-model.number="tile.width">
            <option :value="1">Quarter</option>
            <option :value="2">Half</option>
            <option :value="3">Three quarters</option>
            <option :value="4">Full width</option>
          </select>
        </div>
        <div v-if="tile.kind === 'gauge'" class="field">
          <label :for="`dashboard-target-${index}`">Target <span class="req">*</span></label>
          <input :id="`dashboard-target-${index}`" class="form-control" v-model.number="tile.target as number" type="number" />
        </div>
      </div>
      <div class="btn-row">
        <button class="btn btn-outline-secondary" :disabled="index === 0" @click="move(index, -1)">↑</button>
        <button class="btn btn-outline-secondary" :disabled="index === tiles.length - 1" @click="move(index, 1)">↓</button>
        <button class="btn btn-outline-danger" @click="tiles.splice(index, 1)">Remove tile</button>
      </div>
    </div></div>

    <div class="btn-row">
      <button class="btn btn-outline-secondary" :disabled="!views.length" @click="addTile">Add tile</button>
      <span v-if="!views.length" class="muted">Make a view first — a tile has to draw one.</span>
    </div>
  </div></div>
</template>
