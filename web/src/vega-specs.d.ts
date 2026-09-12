/** The Vega specs the Vite plugin compiles from `charts/specs.mjs`. */
declare module 'virtual:vega-specs' {
  import type { Spec } from 'vega'
  const specs: Record<'column' | 'bar' | 'line' | 'pie' | 'donut', Spec>
  export default specs
}

// The Vega runtime packages ship no type declarations of their own — only the
// umbrella `vega` package does, and that is the bundle we deliberately do not
// install. The surface used here is small and wrapped by `charts.ts`.
declare module 'vega-dataflow' {
  export const transforms: Record<string, unknown>
}
declare module 'vega-encode'
declare module 'vega-transforms'
declare module 'vega-view-transforms'
declare module 'vega-parser' {
  import type { Spec } from 'vega'
  export function parse(spec: Spec, config?: unknown): unknown
}
declare module 'vega-scale' {
  export function scheme(name: string, colors?: string[]): string[]
}
declare module 'vega-view' {
  export class View {
    signal(name: string, value: unknown): this
    constructor(runtime: unknown, options?: Record<string, unknown>)
    data(name: string, values: unknown[]): this
    tooltip(handler: unknown): this
    runAsync(): Promise<this>
    finalize(): void
  }
}
