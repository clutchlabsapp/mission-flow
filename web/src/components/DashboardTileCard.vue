<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Chart, categorical, chartColors, MAXIMUM_SLICES } from '../charts'
import { groupLabel } from '../groups'
import { preference } from '../theme'
import ViewTable from './ViewTable.vue'
import type { DashboardTile, ObjectDetail, TileResult, ViewGroup } from '../types'

const props = defineProps<{ tile: DashboardTile; result?: TileResult; schema?: ObjectDetail | null }>()

const canvas = ref<HTMLCanvasElement | null>(null)
let chart: Chart | null = null

const title = computed(() => props.tile.title || props.result?.viewName || 'Tile')
const groups = computed<ViewGroup[]>(() => props.result?.summary?.groups ?? [])
const total = computed(() => props.result?.summary?.total)

/** The figure a tile draws: a chosen aggregate, or the record count. */
function figure(group: ViewGroup | undefined): number {
  if (!group) {
    // A view that isn't summarized has no totals row, but it still counted the
    // records it matched.
    return props.tile.measure === 'count' ? (props.result?.page?.total ?? 0) : 0
  }
  if (props.tile.measure === 'count') return group.count
  return group.values[props.tile.measure] ?? 0
}

const measureLabel = computed(() => {
  if (props.tile.measure === 'count') return 'records'
  const [fn, field] = props.tile.measure.split(':')
  const label = props.schema?.schema.fields.find((f) => f.apiName === field)?.label ?? field
  return `${fn} of ${label}`.toLowerCase()
})

const formatted = (value: number) =>
  Number.isInteger(value) ? value.toLocaleString() : value.toLocaleString(undefined, { maximumFractionDigits: 2 })

const gaugePercent = computed(() => {
  const target = props.tile.target ?? 0
  if (!target) return 0
  return Math.min(Math.round((figure(total.value) / target) * 100), 999)
})

function labelFor(group: ViewGroup): string {
  return groupLabel(group.keys, props.result?.definition?.summarizeBy ?? [], props.schema ?? null)
}

/**
 * A pie with thirty slices is unreadable and a ninth colour would be one
 * nobody can distinguish, so the long tail becomes a single "Other".
 */
function folded(all: ViewGroup[]): { label: string; value: number }[] {
  const sorted = [...all].map((group) => ({ label: labelFor(group), value: figure(group) }))
    .sort((a, b) => b.value - a.value)
  if (sorted.length <= MAXIMUM_SLICES) return sorted
  const kept = sorted.slice(0, MAXIMUM_SLICES - 1)
  const rest = sorted.slice(MAXIMUM_SLICES - 1).reduce((sum, group) => sum + group.value, 0)
  return [...kept, { label: 'Other', value: rest }]
}

function draw() {
  chart?.destroy()
  chart = null
  if (!canvas.value || !groups.value.length) return

  const colors = chartColors()
  const isRound = props.tile.kind === 'pie' || props.tile.kind === 'donut'
  const plotted = isRound
    ? folded(groups.value)
    : groups.value.map((group) => ({ label: labelFor(group), value: figure(group) }))
  const labels = plotted.map((group) => group.label)
  const data = plotted.map((group) => group.value)
  // Slices are separate things and carry the categorical palette; bars and
  // lines are one series, where the axis names each mark and the accent is the
  // honest colour.
  const palette = isRound ? categorical(data.length, preference.resolved) : [colors.accent]

  chart = new Chart(canvas.value, {
    type: props.tile.kind === 'donut' ? 'doughnut'
      : props.tile.kind === 'pie' ? 'pie'
        : props.tile.kind === 'line' ? 'line' : 'bar',
    data: {
      labels,
      datasets: [{
        label: measureLabel.value,
        data,
        backgroundColor: isRound ? palette : palette[0],
        borderColor: props.tile.kind === 'line' ? palette[0] : colors.surface,
        // A hairline of the surface colour between slices keeps neighbouring
        // fills apart without adding a colour.
        borderWidth: props.tile.kind === 'line' ? 2 : isRound ? 2 : 0,
        borderRadius: isRound ? 0 : 4,
        barPercentage: 0.72,
        pointRadius: 4,
        tension: 0.25,
      }],
    },
    options: {
      // A bar chart lying on its side is the same chart with the axes swapped.
      indexAxis: props.tile.kind === 'bar' ? 'y' : 'x',
      responsive: true,
      maintainAspectRatio: false,
      plugins: {
        legend: { display: isRound, labels: { color: colors.text, boxWidth: 12 } },
      },
      // Grid and axes stay recessive: the marks carry the reading.
      scales: isRound ? {} : {
        x: { ticks: { color: colors.muted }, grid: { color: colors.grid, drawTicks: false } },
        y: { ticks: { color: colors.muted }, grid: { color: colors.grid, drawTicks: false }, beginAtZero: true },
      },
    },
  })
}

onMounted(draw)
onBeforeUnmount(() => chart?.destroy())
// Redraw when the data changes, when the object's labels arrive — they decide
// what each slice is called — and when the theme does, since the colours come
// from CSS custom properties a canvas cannot inherit.
watch(() => [props.result, props.tile, props.schema, preference.resolved], draw, { deep: true })
</script>

<template>
  <div class="card tile" :style="{ gridColumn: `span ${Math.min(tile.width, 4)}` }">
    <div class="tile-header">
      <strong>{{ title }}</strong>
      <router-link v-if="result?.viewName" class="muted" :to="`/views/${tile.viewId}`">Open view</router-link>
    </div>

    <div v-if="result?.error" class="banner error" style="margin: 0">{{ result.error }}</div>

    <template v-else-if="tile.kind === 'metric'">
      <div class="tile-metric">{{ formatted(figure(total)) }}</div>
      <div class="muted">{{ measureLabel }}</div>
    </template>

    <template v-else-if="tile.kind === 'gauge'">
      <div class="tile-metric">{{ formatted(figure(total)) }}</div>
      <div class="gauge-track" :title="`${gaugePercent}% of target`">
        <div class="gauge-fill" :style="{ width: `${Math.min(gaugePercent, 100)}%` }"></div>
      </div>
      <div class="muted">{{ gaugePercent }}% of {{ formatted(tile.target ?? 0) }}</div>
    </template>

    <ViewTable
      v-else-if="tile.kind === 'table' && result?.definition"
      :result="{ definition: result.definition, columns: result.columns ?? [], page: result.page!, summary: result.summary ?? null }"
      :schema="schema ?? null"
    />

    <div v-else class="tile-chart">
      <canvas ref="canvas"></canvas>
      <div v-if="!groups.length" class="empty">Nothing to chart yet.</div>
    </div>
  </div>
</template>
