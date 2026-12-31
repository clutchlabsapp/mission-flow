import { chartSpec } from '../charts/specs.mjs'
import { CATEGORICAL, chartTokens } from './charts'
import type { ChartRow } from './charts'
import type { DashboardTile, ObjectDetail, TileResult } from './types'

/**
 * A chart as a Vega-Lite spec that stands on its own — for Deneb in Power BI,
 * the Vega editor, or anywhere else that reads Vega-Lite.
 *
 * It is the same shape the tile draws, with three differences, all of them so
 * the spec means something away from this app: the fields are named after the
 * data rather than `label` and `value`, the colours are literal instead of
 * signals the app sets, and the rows travel with it under a name of their own,
 * so it can be previewed as-is and repointed at a real source by swapping one
 * reference.
 */
export function vegaLiteExport(
  tile: DashboardTile,
  result: TileResult,
  schema: ObjectDetail | null,
  rows: ChartRow[],
  mode: 'light' | 'dark',
): Record<string, unknown> {
  const names = {
    dataset: identifier(tile.title || result.viewName || 'view'),
    category: categoryName(result, schema),
    value: measureName(tile.measure, schema),
  }
  const tokens = chartTokens()

  return chartSpec(tile.kind, {
    names,
    colors: {
      accent: tokens.accent,
      surface: tokens.surface,
      scale: { range: CATEGORICAL[mode] },
    },
    data: { name: names.dataset },
    title: tile.title || result.viewName,
    // The rows, named, so the spec previews as-is; point `data` at your own
    // source to use it against live data.
    datasets: { [names.dataset]: rows.map((row) => ({ [names.category]: row.label, [names.value]: row.value })) },
  }) as Record<string, unknown>
}

/** What the chart is grouped by — `stage`, or `stage_and_city` for two levels. */
function categoryName(result: TileResult, schema: ObjectDetail | null): string {
  const fields = result.definition?.summarizeBy ?? []
  if (!fields.length) return 'category'
  return fields
    .map((apiName) => identifier(schema?.schema.fields.find((f) => f.apiName === apiName)?.label ?? apiName))
    .join('_and_')
}

/** What it measures — `record_count`, `sum_of_amount`. */
function measureName(measure: string, schema: ObjectDetail | null): string {
  if (measure === 'count') return 'record_count'
  const [fn, apiName] = measure.split(':')
  const label = schema?.schema.fields.find((f) => f.apiName === apiName)?.label ?? apiName
  return identifier(`${fn} of ${label}`)
}

/** A name that is safe to type in a formula bar: lower case, words joined. */
function identifier(value: string): string {
  return value
    .trim()
    .replace(/[^\w\s-]/g, '')
    .replace(/[\s-]+/g, '_')
    .toLowerCase() || 'data'
}

/** Hands the spec to the browser as a download. */
export function downloadSpec(name: string, spec: Record<string, unknown>) {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(new Blob([JSON.stringify(spec, null, 2)], { type: 'application/json' }))
  link.download = `${identifier(name)}.vl.json`
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}
