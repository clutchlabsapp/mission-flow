import { transforms } from 'vega-dataflow'
import * as encode from 'vega-encode'
import { parse } from 'vega-parser'
import * as tx from 'vega-transforms'
import { scheme } from 'vega-scale'
import { extend } from 'vega-util'

import { View } from 'vega-view'
import * as vtx from 'vega-view-transforms'
import { Handler as TooltipHandler } from 'vega-tooltip'
import compiledSpecs from 'virtual:vega-specs'
import type { TileKind } from './types'

// The Vega runtime, assembled from the pieces these charts use. The published
// `vega` bundle also carries geographic projections, force layouts, wordclouds
// and hierarchies — none of which a bar chart needs, and all of which a browser
// would otherwise download.
extend(transforms, tx, vtx, encode)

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
export const CATEGORICAL = {
  light: ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#e87ba4', '#008300', '#4a3aa7', '#e34948'],
  dark: ['#3987e5', '#d95926', '#199e70', '#c98500', '#d55181', '#008300', '#9085e9', '#e66767'],
}

/** Past the eighth slot a chart needs fewer series, not more hues. */
export const MAXIMUM_SLICES = CATEGORICAL.light.length

/** Reads a CSS custom property, so charts follow the branding and the theme. */
function token(name: string, fallback: string): string {
  const value = getComputedStyle(document.documentElement).getPropertyValue(name).trim()
  return value || fallback
}

export interface ChartRow {
  label: string
  value: number
}

/**
 * The theme, as Vega config. Colours are never compiled into a spec: the same
 * drawing is themed by what the page says at the moment it is drawn.
 */
export function chartTokens() {
  return {
    accent: token('--brand', '#1b7f6b'),
    surface: token('--surface', '#ffffff'),
  }
}

function themeConfig(mode: 'light' | 'dark') {
  const text = token('--text', '#16325c')
  const muted = token('--muted', '#54698d')
  const grid = token('--border', '#d8dde6')

  return {
    background: null,
    // Grid and axes stay recessive: the marks carry the reading.
    axis: {
      labelColor: muted,
      titleColor: muted,
      gridColor: grid,
      domainColor: grid,
      tickColor: grid,
      labelFontSize: 11,
      titleFontSize: 11,
    },
    legend: { labelColor: text, titleColor: muted, labelFontSize: 11, symbolType: 'square' },
    // No box drawn around the plotting area; the grid is enough.
    view: { stroke: null },
    style: { 'guide-label': { font: 'inherit' }, 'guide-title': { font: 'inherit' } },
  }
}

export const isChart = (kind: TileKind): kind is keyof typeof compiledSpecs => kind in compiledSpecs

/**
 * A compiled spec carries Vega-Lite's own config — its default blue and its
 * own type scale — and a spec's config outranks the one handed to the parser.
 * The theme is therefore merged into it rather than passed alongside it.
 */
function themed(spec: Record<string, unknown>, mode: 'light' | 'dark') {
  const base = (spec.config ?? {}) as Record<string, unknown>
  const theme = themeConfig(mode) as Record<string, unknown>
  const config: Record<string, unknown> = { ...base }
  for (const [key, value] of Object.entries(theme)) {
    const existing = config[key]
    config[key] = value && typeof value === 'object' && existing && typeof existing === 'object'
      ? { ...(existing as object), ...(value as object) }
      : value
  }
  // Vega-Lite also writes a white background into the spec itself, which is
  // not a config value and would sit as a white pane behind a dark tile.
  return { ...spec, background: null, config }
}

/**
 * Draws one chart into an element and returns its view, ready to be finalized.
 * The spec was compiled at build time; only the data and the theme are new.
 */
export async function render(
  element: HTMLElement,
  kind: TileKind,
  rows: ChartRow[],
  mode: 'light' | 'dark',
) {
  if (!isChart(kind)) return null
  // The grouped colours arrive as a scheme, the only place Vega lets a scale's
  // range be named rather than written into the spec. Every tile on a page
  // shares one theme, so one registration serves them all.
  scheme('missionflow', CATEGORICAL[mode])

  const view = new View(parse(themed(compiledSpecs[kind] as unknown as Record<string, unknown>, mode) as never), {
    renderer: 'svg',
    container: element,
    hover: true,
  })
  view.tooltip(new TooltipHandler({ theme: 'custom' }).call)
  view.signal('accentColor', token('--brand', '#1b7f6b'))
  view.signal('surfaceColor', token('--surface', '#ffffff'))
  view.data('table', rows)
  await view.runAsync()
  return view
}
