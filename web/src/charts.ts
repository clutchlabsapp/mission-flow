import embed from 'vega-embed'
import type { VisualizationSpec } from 'vega-embed'
import type { TileKind } from './types'

/**
 * Categorical slots in a fixed order, stepped once for each surface. The order
 * is the colour-blind-safety mechanism, not decoration: it was validated for
 * adjacent-pair separation in both modes, so slots are assigned in order and
 * never cycled or generated.
 *
 * Branding deliberately does not feed this. An accent walked around the colour
 * wheel produces neighbours nobody can tell apart; the accent instead colours
 * the single-series charts, where identity comes from the axis rather than the
 * colour.
 */
const CATEGORICAL = {
  light: ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#e87ba4', '#008300', '#4a3aa7', '#e34948'],
  dark: ['#3987e5', '#d95926', '#199e70', '#c98500', '#d55181', '#008300', '#9085e9', '#e66767'],
}

/** Past the eighth slot a chart needs fewer series, not more hues. */
export const MAXIMUM_SLICES = CATEGORICAL.light.length

export function categorical(count: number, mode: 'light' | 'dark'): string[] {
  const slots = CATEGORICAL[mode]
  return Array.from({ length: Math.min(count, slots.length) }, (_, index) => slots[index])
}

/** Reads a CSS custom property, so charts follow the branding and the theme. */
function token(name: string, fallback: string): string {
  const value = getComputedStyle(document.documentElement).getPropertyValue(name).trim()
  return value || fallback
}

export const chartColors = () => ({
  text: token('--text', '#16325c'),
  muted: token('--muted', '#54698d'),
  grid: token('--border', '#d8dde6'),
  accent: token('--brand', '#1b7f6b'),
  surface: token('--surface', '#ffffff'),
})

export interface ChartRow {
  label: string
  value: number
}

/**
 * The chart as a Vega-Lite spec: what to draw, described once, rather than a
 * pile of renderer options. Text, grid and surface come from the app's own
 * tokens, so a chart follows the theme and the branding without being redrawn
 * by hand.
 */
export function specFor(
  kind: TileKind,
  rows: ChartRow[],
  measureLabel: string,
  mode: 'light' | 'dark',
): VisualizationSpec {
  const colors = chartColors()
  const isRound = kind === 'pie' || kind === 'donut'
  const labels = rows.map((row) => row.label)

  const config = {
    background: 'transparent',
    font: 'inherit',
    // Grid and axes stay recessive: the marks carry the reading.
    axis: {
      labelColor: colors.muted,
      titleColor: colors.muted,
      gridColor: colors.grid,
      domainColor: colors.grid,
      tickColor: colors.grid,
      labelFontSize: 11,
      titleFontSize: 11,
      titlePadding: 8,
    },
    legend: {
      labelColor: colors.text,
      titleColor: colors.muted,
      labelFontSize: 11,
      symbolType: 'square',
    },
    view: { stroke: null },
  }

  const value = {
    field: 'value',
    type: 'quantitative' as const,
    title: measureLabel,
    axis: { format: '~s' },
  }
  // Categories keep the order the view gave them, rather than being re-sorted
  // by size, so the same group sits in the same place run after run.
  const category = { field: 'label', type: 'nominal' as const, title: null, sort: labels }
  // Upright labels, truncated rather than turned on their side: a tile is wide
  // and short, and sideways text costs more height than it saves.
  const acrossTheBottom = { ...category, axis: { labelAngle: 0, labelLimit: 90 } }
  const tooltip = [
    { field: 'label', type: 'nominal' as const, title: 'Group' },
    { field: 'value', type: 'quantitative' as const, title: measureLabel, format: ',' },
  ]

  if (isRound) {
    return {
      $schema: 'https://vega.github.io/schema/vega-lite/v6.json',
      data: { values: rows },
      // A hairline of the surface colour keeps neighbouring slices apart
      // without adding another colour.
      mark: { type: 'arc', innerRadius: kind === 'donut' ? 55 : 0, stroke: colors.surface, strokeWidth: 2 },
      encoding: {
        theta: { field: 'value', type: 'quantitative', stack: true },
        color: {
          ...category,
          scale: { domain: labels, range: categorical(rows.length, mode) },
          legend: { orient: 'top', title: null },
        },
        tooltip,
      },
      autosize: { type: 'fit', contains: 'padding' },
      width: 'container',
      height: 'container',
      config,
    } as VisualizationSpec
  }

  if (kind === 'line') {
    return {
      $schema: 'https://vega.github.io/schema/vega-lite/v6.json',
      data: { values: rows },
      mark: {
        type: 'line',
        color: colors.accent,
        strokeWidth: 2,
        point: { filled: true, size: 64, color: colors.accent },
      },
      encoding: { x: acrossTheBottom, y: value, tooltip },
      autosize: { type: 'fit', contains: 'padding' },
      width: 'container',
      height: 'container',
      config,
    } as VisualizationSpec
  }

  // One series, so the axis names each mark and a single colour — the install's
  // own accent — is the honest choice.
  const horizontal = kind === 'bar'
  return {
    $schema: 'https://vega.github.io/schema/vega-lite/v6.json',
    data: { values: rows },
    mark: { type: 'bar', color: colors.accent, cornerRadiusEnd: 4 },
    encoding: {
      x: horizontal ? value : acrossTheBottom,
      y: horizontal ? category : value,
      tooltip,
    },
    autosize: { type: 'fit', contains: 'padding' },
    width: 'container',
    height: 'container',
    config,
  } as VisualizationSpec
}

/** Draws a spec into an element, replacing whatever was there. */
export async function render(element: HTMLElement, spec: VisualizationSpec) {
  const result = await embed(element, spec, {
    actions: false,
    renderer: 'svg',
    tooltip: { theme: 'custom' },
  })
  return result.view
}
