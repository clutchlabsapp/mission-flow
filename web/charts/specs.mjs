// The chart shapes, authored once in Vega-Lite.
//
// Two things read this file. The Vite plugin compiles each shape to Vega at
// build time, so the browser downloads the runtime that draws them rather than
// the compiler that produced them. The export builds the same shapes with real
// names and real colours, as a spec that stands on its own somewhere else —
// Deneb in Power BI, the Vega editor, anywhere that reads Vega-Lite.
//
// Because both come from here, an exported chart is the chart on screen.

/** The names a spec is built around: its dataset, and the two fields it plots. */
const RUNTIME_NAMES = { dataset: 'table', category: 'label', value: 'value' }

/**
 * Colours as the running app supplies them: signals the runtime sets from the
 * app's CSS tokens, and a scheme it registers for the theme in use. An export
 * replaces these with literal values, since a signal means nothing elsewhere.
 */
const RUNTIME_COLORS = {
  accent: { expr: 'accentColor' },
  surface: { expr: 'surfaceColor' },
  scale: { scheme: 'missionflow' },
  params: [
    { name: 'accentColor', value: '#1b7f6b' },
    { name: 'surfaceColor', value: '#ffffff' },
  ],
}

/**
 * One chart, in Vega-Lite.
 *
 * @param {string} kind          column | bar | line | pie | donut
 * @param {object} options
 * @param {object} [options.names]   dataset and field names
 * @param {object} [options.colors]  accent, surface, and the grouped scale
 * @param {object} [options.data]    what to plot; defaults to a named dataset
 * @param {string} [options.title]   a heading, for a spec read on its own
 * @param {object} [options.datasets] rows carried with the spec, by name
 */
export function chartSpec(kind, { names = RUNTIME_NAMES, colors = RUNTIME_COLORS, data, title, datasets } = {}) {
  const category = { field: names.category, type: 'nominal', title: null, sort: null }
  const value = { field: names.value, type: 'quantitative', title: null, axis: { format: '~s' } }
  // Upright labels, truncated rather than turned on their side: a tile is wide
  // and short, and sideways text costs more height than it saves.
  const upright = { ...category, axis: { labelAngle: 0, labelLimit: 90 } }
  const tooltip = [
    { field: names.category, type: 'nominal' },
    { field: names.value, type: 'quantitative', format: ',' },
  ]

  const base = {
    $schema: 'https://vega.github.io/schema/vega-lite/v6.json',
    ...(title ? { title } : {}),
    data: data ?? { name: names.dataset },
    ...(datasets ? { datasets } : {}),
    ...(colors.params ? { params: colors.params } : {}),
    autosize: { type: 'fit', contains: 'padding' },
    width: 'container',
    height: 'container',
  }

  switch (kind) {
    case 'bar':
      return {
        ...base,
        mark: { type: 'bar', color: colors.accent, cornerRadiusEnd: 4 },
        encoding: { y: category, x: value, tooltip },
      }
    case 'line':
      return {
        ...base,
        mark: { type: 'line', color: colors.accent, strokeWidth: 2, point: { filled: true, size: 64 } },
        encoding: { x: upright, y: value, tooltip },
      }
    case 'pie':
    case 'donut':
      return {
        ...base,
        // A hairline of the surface colour keeps neighbouring slices apart
        // without adding another colour.
        mark: { type: 'arc', innerRadius: kind === 'donut' ? 55 : 0, stroke: colors.surface, strokeWidth: 2 },
        encoding: {
          theta: { field: names.value, type: 'quantitative', stack: true },
          color: { ...category, scale: colors.scale, legend: { orient: 'top', title: null } },
          tooltip,
        },
      }
    case 'column':
    default:
      return {
        ...base,
        mark: { type: 'bar', color: colors.accent, cornerRadiusEnd: 4 },
        encoding: { x: upright, y: value, tooltip },
      }
  }
}

export const CHART_KINDS = ['column', 'bar', 'line', 'pie', 'donut']

/** The shapes as the app runs them, for the build-time compile. */
export const specs = Object.fromEntries(CHART_KINDS.map((kind) => [kind, chartSpec(kind)]))
