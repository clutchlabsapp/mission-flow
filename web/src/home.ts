/** The column arrangements a home page can have. Each id is its columns'
 *  widths in percent, left to right, as the server names them. */
export const homeLayouts: { id: string; label: string }[] = [
  { id: '100', label: 'One column' },
  { id: '50-50', label: 'Two columns' },
  { id: '33-33-33', label: 'Three columns' },
  { id: '25-25-25-25', label: 'Four columns' },
  { id: '20-80', label: 'Narrow left' },
  { id: '80-20', label: 'Narrow right' },
  { id: '30-70', label: 'Left third' },
  { id: '70-30', label: 'Right third' },
  { id: '20-60-20', label: 'Wide middle' },
  { id: '25-50-25', label: 'Half in the middle' },
]

/** A layout's column widths, in percent. */
export const layoutWidths = (layout: string) => layout.split('-').map(Number)

/** The CSS grid columns for a layout. */
export const layoutColumns = (layout: string) => layoutWidths(layout).map((w) => `minmax(0, ${w}fr)`).join(' ')

/** Regions fitted to a layout's columns: missing ones are empty, and the
 *  items of any beyond the last move into it, as the server does. */
export function fitRegions<T>(regions: T[][], layout: string): T[][] {
  const n = layoutWidths(layout).length
  const out: T[][] = Array.from({ length: n }, () => [])
  regions.forEach((region, i) => out[Math.min(i, n - 1)].push(...region))
  return out
}

export const homeItemTypes: { id: 'view' | 'dashboard' | 'form' | 'newRecord'; label: string }[] = [
  { id: 'view', label: 'View' },
  { id: 'dashboard', label: 'Dashboard' },
  { id: 'form', label: 'Form' },
  { id: 'newRecord', label: 'New record' },
]
