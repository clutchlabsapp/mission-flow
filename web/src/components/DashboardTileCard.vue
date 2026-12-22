<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { isChart, MAXIMUM_SLICES, render } from '../charts'
import { downloadSpec, vegaLiteExport } from '../export'
import { groupLabel } from '../groups'
import { session } from '../session'
import { preference } from '../theme'
import CheckedOnlyNote from './CheckedOnlyNote.vue'
import ViewTable from './ViewTable.vue'
import type { DashboardTile, ObjectDetail, TileResult, ViewGroup } from '../types'
import { t } from '../i18n'

const props = defineProps<{ tile: DashboardTile; result?: TileResult; schema?: ObjectDetail | null }>()

const plot = ref<HTMLDivElement | null>(null)
let view: { finalize: () => void } | null = null

const title = computed(() => props.tile.title || props.result?.viewName || t('dashboardTileCard.tile'))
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
  if (props.tile.measure === 'count') return t('dashboardTileCard.records')
  const [fn, field] = props.tile.measure.split(':')
  const label = props.schema?.schema.fields.find((f) => f.apiName === field)?.label ?? field
  return t('dashboardTileCard.of2', { fn, label }).toLowerCase()
})

const formatted = (value: number) =>
  Number.isInteger(value) ? value.toLocaleString() : value.toLocaleString(undefined, { maximumFractionDigits: 2 })

const gaugePercent = computed(() => {
  const target = props.tile.target ?? 0
  if (!target) return 0
  return Math.min(Math.round((figure(total.value) / target) * 100), 999)
})

/// The rows as drawn, which is what an exported spec should carry.
function plotted(): { label: string; value: number }[] {
  const isRound = props.tile.kind === 'pie' || props.tile.kind === 'donut'
  return isRound
    ? folded(groups.value)
    : groups.value.map((group) => ({ label: labelFor(group), value: figure(group) }))
}

/// Exporting hands over the chart's definition, not records anyone could not
/// already see — but it is a developer's errand, so only administrators are
/// offered it.
const canExport = computed(() =>
  session.user?.isAdmin === true && groups.value.length > 0 && isChart(props.tile.kind))

function exportSpec() {
  if (!props.result) return
  const name = props.tile.title || props.result.viewName || 'chart'
  downloadSpec(name, vegaLiteExport(props.tile, props.result, props.schema ?? null, plotted(), preference.resolved))
}

function labelFor(group: ViewGroup): string {
  return groupLabel(group.keys, props.result?.definition?.summarizeBy ?? [], props.schema ?? null, props.result?.labels)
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
  return [...kept, { label: t('dashboardTileCard.other'), value: rest }]
}

async function draw() {
  view?.finalize()
  view = null
  if (!plot.value || !groups.value.length) return

  view = await render(plot.value, props.tile.kind, plotted(), preference.resolved)
}

onMounted(draw)
onBeforeUnmount(() => view?.finalize())
// Redraw when the data changes, when the object's labels arrive — they decide
// what each slice is called — and when the theme does, since the spec is built
// from CSS custom properties read at draw time.
watch(() => [props.result, props.tile, props.schema, preference.resolved], draw, { deep: true })
</script>

<template>
  <div class="card tile" :style="{ gridColumn: `span ${Math.min(tile.width, 4)}` }"><div class="card-body">
    <div class="tile-header">
      <strong>{{ title }}</strong>
      <span v-if="tile.kind !== 'metric' && tile.kind !== 'table'" class="muted tile-measure">{{ measureLabel }}</span>
      <button
        v-if="canExport"
        class="link-button muted"
        :title="t('dashboardTileCard.downloadThisChartAs')"
        @click="exportSpec"
      >
        {{ t('dashboardTileCard.exportSpec') }}
      </button>
      <router-link v-if="result?.viewName" class="muted" :to="`/views/${tile.viewId}`">{{ t('dashboardTileCard.openView') }}</router-link>
    </div>

    <!-- A table says so itself. -->
    <CheckedOnlyNote v-if="!result?.error && tile.kind !== 'table' && result?.page?.checkedOnly" :checked="result.page.checkedOnly" />
    <div v-if="result?.error" class="alert alert-danger" style="margin: 0">{{ result.error }}</div>

    <template v-else-if="tile.kind === 'metric'">
      <div class="tile-metric">{{ formatted(figure(total)) }}</div>
      <div class="muted">{{ measureLabel }}</div>
    </template>

    <template v-else-if="tile.kind === 'gauge'">
      <div class="tile-metric">{{ formatted(figure(total)) }}</div>
      <div class="gauge-track" :title="t('dashboardTileCard.ofTarget', { gaugePercent })">
        <div class="gauge-fill" :style="{ width: `${Math.min(gaugePercent, 100)}%` }"></div>
      </div>
      <div class="muted">{{ t('dashboardTileCard.of', { gaugePercent, target: formatted(tile.target ?? 0) }) }}</div>
    </template>

    <ViewTable
      v-else-if="tile.kind === 'table' && result?.definition"
      :result="{ definition: result.definition, columns: result.columns ?? [], page: result.page!, summary: result.summary ?? null }"
      :schema="schema ?? null"
    />

    <div v-else class="tile-chart">
      <div ref="plot" class="tile-plot"></div>
      <div v-if="!groups.length" class="empty">{{ t('dashboardTileCard.nothingToChartYet') }}</div>
    </div>
  </div></div>
</template>
