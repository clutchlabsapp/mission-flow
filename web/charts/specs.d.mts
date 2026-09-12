/** The chart shapes, authored in Vega-Lite; the app and the export share them. */
export declare const CHART_KINDS: string[]
export declare const specs: Record<string, Record<string, unknown>>
export declare function chartSpec(
  kind: string,
  options?: {
    names?: { dataset: string; category: string; value: string }
    colors?: Record<string, unknown>
    data?: unknown
    title?: string
    datasets?: Record<string, unknown[]>
  },
): Record<string, unknown>
