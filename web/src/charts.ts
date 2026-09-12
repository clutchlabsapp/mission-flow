import {
  ArcElement, BarController, BarElement, CategoryScale, Chart, DoughnutController, Legend,
  LineController, LineElement, LinearScale, PieController, PointElement, Tooltip,
} from 'chart.js'

Chart.register(
  ArcElement, BarController, BarElement, CategoryScale, DoughnutController, Legend,
  LineController, LineElement, LinearScale, PieController, PointElement, Tooltip,
)

/**
 * Categorical slots in a fixed order, stepped once for each surface. The order
 * is the colour-blind-safety mechanism, not decoration: it was validated for
 * adjacent-pair separation in both modes, so slots are assigned in order and
 * never cycled or generated.
 *
 * Branding is deliberately not used here. An accent walked around the colour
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

/** Reads a CSS custom property, so charts follow the branding and the theme. */
function token(name: string, fallback: string): string {
  const value = getComputedStyle(document.documentElement).getPropertyValue(name).trim()
  return value || fallback
}

export function categorical(count: number, mode: 'light' | 'dark'): string[] {
  const slots = CATEGORICAL[mode]
  return Array.from({ length: Math.min(count, slots.length) }, (_, index) => slots[index])
}

export const chartColors = () => ({
  text: token('--text', '#16325c'),
  muted: token('--muted', '#54698d'),
  grid: token('--border', '#d8dde6'),
  accent: token('--brand', '#1b7f6b'),
  surface: token('--surface', '#ffffff'),
})

export { Chart }
