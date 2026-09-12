// The chart shapes, authored in Vega-Lite and compiled to Vega at build time —
// so the browser downloads the runtime that draws them, not the compiler that
// produced them.
//
// Nothing here may depend on a value only known at run time. Data arrives as
// the dataset named `table`; every colour comes from the config handed to the
// parser, which is built from the app's CSS tokens. Categories keep the order
// the view gave them.

const category = { field: 'label', type: 'nominal', title: null, sort: null }
const value = { field: 'value', type: 'quantitative', title: null, axis: { format: '~s' } }
const tooltip = [
  { field: 'label', type: 'nominal', title: 'Group' },
  { field: 'value', type: 'quantitative', title: 'Value', format: ',' },
]
const upright = { ...category, axis: { labelAngle: 0, labelLimit: 90 } }

// Vega-Lite bakes a mark's colour into the compiled spec, so the colours that
// vary — the install's accent, and the surface a slice is separated against —
// are signals the runtime sets instead. Grouped colours come from a scheme the
// runtime registers for the theme in use.
const base = {
  $schema: 'https://vega.github.io/schema/vega-lite/v6.json',
  data: { name: 'table' },
  params: [
    { name: 'accentColor', value: '#1b7f6b' },
    { name: 'surfaceColor', value: '#ffffff' },
  ],
  autosize: { type: 'fit', contains: 'padding' },
  width: 'container',
  height: 'container',
}

const accent = { expr: 'accentColor' }

/** A pie or a donut: one slice per group, named by the legend. */
const round = (innerRadius) => ({
  ...base,
  // A hairline of the surface colour keeps neighbouring slices apart without
  // adding another colour.
  mark: { type: 'arc', innerRadius, stroke: { expr: 'surfaceColor' }, strokeWidth: 2 },
  encoding: {
    theta: { field: 'value', type: 'quantitative', stack: true },
    color: { ...category, scale: { scheme: 'missionflow' }, legend: { orient: 'top', title: null } },
    tooltip,
  },
})

export const specs = {
  column: {
    ...base,
    mark: { type: 'bar', color: accent, cornerRadiusEnd: 4 },
    encoding: { x: upright, y: value, tooltip },
  },
  bar: {
    ...base,
    mark: { type: 'bar', color: accent, cornerRadiusEnd: 4 },
    encoding: { y: category, x: value, tooltip },
  },
  line: {
    ...base,
    mark: { type: 'line', color: accent, strokeWidth: 2, point: { filled: true, size: 64 } },
    encoding: { x: upright, y: value, tooltip },
  },
  pie: round(0),
  donut: round(55),
}
