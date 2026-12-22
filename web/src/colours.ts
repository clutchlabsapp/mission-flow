// Enough colour maths to keep text readable on whatever colours an admin picks.
import type { Palette } from './types'

function parseHex(hex: string): [number, number, number] {
  const digits = hex.replace('#', '')
  const full = digits.length === 3 ? digits.split('').map((c) => c + c).join('') : digits
  const value = parseInt(full, 16)
  return [(value >> 16) & 255, (value >> 8) & 255, value & 255]
}

/** Perceived brightness, 0 (black) to 1 (white), on the sRGB curve. */
function luminance(hex: string): number {
  const channel = (c: number) => {
    const v = c / 255
    return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4
  }
  const [r, g, b] = parseHex(hex)
  return 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b)
}

/** How far apart two colours are, 1 to 21, as WCAG counts it. */
export function contrast(a: string, b: string): number {
  const [low, high] = [luminance(a), luminance(b)].sort((x, y) => x - y)
  return (high + 0.05) / (low + 0.05)
}

/** Whether dark text reads better on this colour than white. */
export const isLight = (hex: string) => contrast(hex, '#000000') > contrast(hex, '#ffffff')

/** Text for a coloured background: white, or a near-black, or plain black
 *  on the mid-tones where only that reaches WCAG's 4.5. */
function inkOn(hex: string): string {
  if (!isLight(hex)) return '#ffffff'
  return contrast(hex, '#10201c') >= 4.5 ? '#10201c' : '#000000'
}

function mix(hex: string, towards: [number, number, number], amount: number): string {
  const rgb = parseHex(hex)
  const blended = rgb.map((c, i) => Math.round(c + (towards[i] - c) * amount))
  return '#' + blended.map((c) => c.toString(16).padStart(2, '0')).join('')
}

/** `#1b7f6b` → `27, 127, 107`, the form Bootstrap's `-rgb` variables take. */
const rgbList = (hex: string) => parseHex(hex).join(', ')

const BLACK: [number, number, number] = [0, 0, 0]
const WHITE: [number, number, number] = [255, 255, 255]

/** The colours that follow from the two an admin picked. */
export function derive(palette: Palette, mode: 'light' | 'dark') {
  const sidebarIsLight = isLight(palette.sidebar)
  // Hover has to move away from the page, which is light in one theme and
  // dark in the other.
  const strong = mix(palette.accent, mode === 'dark' ? WHITE : BLACK, 0.22)
  return {
    '--brand': palette.accent,
    '--brand-rgb': rgbList(palette.accent),
    '--brand-strong': strong,
    '--brand-strong-rgb': rgbList(strong),
    '--on-brand': inkOn(palette.accent),
    '--on-brand-strong': inkOn(strong),
    '--sidebar-bg': palette.sidebar,
    '--sidebar-text': sidebarIsLight ? 'rgba(0, 0, 0, 0.72)' : 'rgba(255, 255, 255, 0.82)',
    '--sidebar-strong': sidebarIsLight ? '#000000' : '#ffffff',
    '--sidebar-muted': sidebarIsLight ? 'rgba(0, 0, 0, 0.5)' : 'rgba(255, 255, 255, 0.5)',
    '--sidebar-hover': sidebarIsLight ? 'rgba(0, 0, 0, 0.06)' : 'rgba(255, 255, 255, 0.08)',
    '--sidebar-active': sidebarIsLight ? 'rgba(0, 0, 0, 0.11)' : 'rgba(255, 255, 255, 0.14)',
  }
}
