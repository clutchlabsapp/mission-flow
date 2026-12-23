import { t } from './i18n.ts'
/** The column arrangements a home page can have. Each id is its columns'
 *  widths in percent, left to right, as the server names them. */
export const homeLayouts: { id: string; label: string }[] = [
  { id: '100', get label() { return t('home.oneColumn') } },
  { id: '50-50', get label() { return t('home.twoColumns') } },
  { id: '33-33-33', get label() { return t('home.threeColumns') } },
  { id: '25-25-25-25', get label() { return t('home.fourColumns') } },
  { id: '20-80', get label() { return t('home.narrowLeft') } },
  { id: '80-20', get label() { return t('home.narrowRight') } },
  { id: '30-70', get label() { return t('home.leftThird') } },
  { id: '70-30', get label() { return t('home.rightThird') } },
  { id: '20-60-20', get label() { return t('home.wideMiddle') } },
  { id: '25-50-25', get label() { return t('home.halfInTheMiddle') } },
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
  { id: 'view', get label() { return t('common.view') } },
  { id: 'dashboard', get label() { return t('common.dashboard') } },
  { id: 'form', get label() { return t('common.form') } },
  { id: 'newRecord', get label() { return t('home.newRecord') } },
]
