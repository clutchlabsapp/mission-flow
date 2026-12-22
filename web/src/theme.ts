import { reactive } from 'vue'
import { api } from './api'
import type { Branding, Palette, ThemeMode } from './types'

const STORAGE_KEY = 'mission-flow-theme'

export const branding = reactive<Branding>({
  appName: 'MissionFlow',
  defaultMode: 'system',
  light: { accent: '#1b7f6b', sidebar: '#08312a' },
  dark: { accent: '#3dbb9e', sidebar: '#101c1a' },
  hasLogo: false,
  logoIsSvg: false,
  logoVersion: null,
})

/// What the person chose for themselves, which beats the install's default.
export const preference = reactive<{ mode: ThemeMode | null; resolved: 'light' | 'dark' }>({
  mode: readStoredMode(),
  resolved: 'light',
})

/** The logo to show on the navigation bar or on the page itself: the one
 *  uploaded, or MissionFlow's own in the version that suits what is behind it. */
export function logoUrl(on: 'sidebar' | 'page'): string {
  if (branding.hasLogo) return `/api/branding/logo?v=${branding.logoVersion}`
  const dark = on === 'page' ? preference.resolved === 'dark' : !isLight(branding[preference.resolved].sidebar)
  return dark ? '/logo-dark.svg' : '/logo.svg'
}

/** The browser tab's icon: the logo fitted into a square. */
export const iconUrl = () => (branding.hasLogo ? `/api/branding/icon?v=${branding.logoVersion}` : '/logo.svg')

/** Every browser can show the PNG. An SVG logo is offered beside it, for the
 *  browsers that can show one, since it is sharper. */
function applyIcon() {
  const png = branding.hasLogo ? `/api/branding/icon.png?v=${branding.logoVersion}` : '/logo.png'
  setIcon('image/png', png)
  setIcon('image/svg+xml', !branding.hasLogo || branding.logoIsSvg ? iconUrl() : null)
}

function setIcon(type: string, href: string | null) {
  let link = document.querySelector<HTMLLinkElement>(`link[rel="icon"][type="${type}"]`)
  if (!href) return link?.remove()
  if (!link) {
    link = document.createElement('link')
    link.rel = 'icon'
    link.type = type
    link.href = href
    document.head.append(link)
  } else if (link.getAttribute('href') !== href) {
    link.setAttribute('href', href)
  }
}

function readStoredMode(): ThemeMode | null {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    return stored === 'light' || stored === 'dark' || stored === 'system' ? stored : null
  } catch {
    return null
  }
}

/** Sets the theme for this browser, or clears the choice to follow the install. */
export function setMode(mode: ThemeMode | null) {
  preference.mode = mode
  try {
    if (mode) localStorage.setItem(STORAGE_KEY, mode)
    else localStorage.removeItem(STORAGE_KEY)
  } catch {
    // A browser with storage blocked still gets the theme for this page.
  }
  applyTheme()
}

const systemDark = () => window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false

/** Turns the chosen mode into the one of two themes actually in use. */
export function resolveMode(): 'light' | 'dark' {
  const mode = preference.mode ?? branding.defaultMode
  if (mode === 'system') return systemDark() ? 'dark' : 'light'
  return mode
}

// --- colour maths ---------------------------------------------------------
// Enough to keep text readable on whatever accent an admin picks.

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

const isLight = (hex: string) => luminance(hex) > 0.42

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
  const accentIsLight = isLight(palette.accent)
  const sidebarIsLight = isLight(palette.sidebar)
  // Hover has to move away from the page, which is light in one theme and
  // dark in the other.
  const strong = mix(palette.accent, mode === 'dark' ? WHITE : BLACK, 0.22)
  return {
    '--brand': palette.accent,
    '--brand-rgb': rgbList(palette.accent),
    '--brand-strong': strong,
    '--brand-strong-rgb': rgbList(strong),
    '--on-brand': accentIsLight ? '#10201c' : '#ffffff',
    '--sidebar-bg': palette.sidebar,
    '--sidebar-text': sidebarIsLight ? 'rgba(0, 0, 0, 0.72)' : 'rgba(255, 255, 255, 0.82)',
    '--sidebar-strong': sidebarIsLight ? '#000000' : '#ffffff',
    '--sidebar-muted': sidebarIsLight ? 'rgba(0, 0, 0, 0.5)' : 'rgba(255, 255, 255, 0.5)',
    '--sidebar-hover': sidebarIsLight ? 'rgba(0, 0, 0, 0.06)' : 'rgba(255, 255, 255, 0.08)',
    '--sidebar-active': sidebarIsLight ? 'rgba(0, 0, 0, 0.11)' : 'rgba(255, 255, 255, 0.14)',
  }
}

/** Writes the current theme onto the document. */
export function applyTheme() {
  const mode = resolveMode()
  preference.resolved = mode
  const root = document.documentElement
  root.dataset.theme = mode
  // Bootstrap's own light/dark switch.
  root.dataset.bsTheme = mode
  const palette = mode === 'dark' ? branding.dark : branding.light
  for (const [name, value] of Object.entries(derive(palette, mode))) {
    root.style.setProperty(name, value)
  }
  document.title = branding.appName
}

/** Previews a palette without saving it, for the branding editor. */
export function previewTheme(light: Palette, dark: Palette) {
  Object.assign(branding, { light, dark })
  applyTheme()
}

export function applyBranding(next: Branding) {
  Object.assign(branding, next)
  applyTheme()
  applyIcon()
}

export async function loadBranding() {
  try {
    applyBranding(await api.get<Branding>('/branding'))
  } catch {
    // An unreachable server still gets a usable screen: the defaults above.
    applyTheme()
  }
  // Someone on "system" who changes their OS setting should see it here too.
  window.matchMedia?.('(prefers-color-scheme: dark)').addEventListener('change', () => {
    if ((preference.mode ?? branding.defaultMode) === 'system') applyTheme()
  })
}
