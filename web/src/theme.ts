import { reactive } from 'vue'
import { api } from './api'
import { derive, isLight } from './colours'
import type { Branding, Palette, ThemeMode } from './types'
import { setZone } from './zone'
import { base } from './base.ts'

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
  return dark ? `${base}logo-dark.svg` : `${base}logo.svg`
}

/** The browser tab's icon: the logo fitted into a square. */
export const iconUrl = () => (branding.hasLogo ? `/api/branding/icon?v=${branding.logoVersion}` : `${base}logo.svg`)

/** Every browser can show the PNG. An SVG logo is offered beside it, for the
 *  browsers that can show one, since it is sharper. */
function applyIcon() {
  const png = branding.hasLogo ? `/api/branding/icon.png?v=${branding.logoVersion}` : `${base}logo.png`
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
}

/** Previews a palette without saving it, for the branding editor. */
export function previewTheme(light: Palette, dark: Palette) {
  Object.assign(branding, { light, dark })
  applyTheme()
}

export function applyBranding(next: Branding) {
  Object.assign(branding, next)
  setZone(next.timeZone)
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
