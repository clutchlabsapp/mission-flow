/**
 * The desktop app. MissionFlow can run as an application on one computer,
 * in a window of its own instead of a browser. The window has no downloads
 * and no tabs, so here, links that would download a file ask where to save
 * it instead, and links to other sites open in the person's browser.
 */
import { reactive } from 'vue'
import { api } from './api'
import type { Router } from 'vue-router'
import { t } from './i18n.ts'

export const desktop = reactive({
  /** Running in the desktop app's window. */
  on: false,
  /** Nobody has an account yet: the window shows the first-run screen. */
  firstRun: false,
  /** Why a backup that was just restored couldn't be used. */
  restoreError: '',
  /** A newer version an administrator can install. */
  update: '',
})

interface Status { desktop: boolean; firstRun: boolean; window: boolean; restoreError?: string }

/** Asks the server whether this is the desktop app's window. On a server,
 *  the address doesn't exist and nothing changes. */
export async function loadDesktop() {
  try {
    const res = await fetch('/api/desktop', { credentials: 'include' })
    if (!res.ok) return
    const status = (await res.json()) as Status
    desktop.on = status.desktop && status.window
    desktop.firstRun = desktop.on && status.firstRun
    desktop.restoreError = status.restoreError ?? ''
  } catch {
    // Not the desktop app.
  }
}

/** Looks for a newer version, for an administrator's notice. */
export async function checkForUpdate() {
  try {
    const status = await api.get<{ available: boolean; latest: { version: string } | null }>('/desktop/update')
    desktop.update = status.available && status.latest ? status.latest.version : ''
  } catch {
    desktop.update = ''
  }
}

/** Saves bytes where the person chooses. Returns where, or '' if they
 *  cancelled. */
export async function saveFile(name: string, content: Blob): Promise<string> {
  const res = await fetch(`/api/desktop/save?name=${encodeURIComponent(name)}`, {
    method: 'POST', credentials: 'include', body: content,
  })
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(body.reason ?? t('desktop.theFileCouldNot'))
  return body.saved ?? ''
}

/** Opens an address in the person's browser. */
export function openInBrowser(url: string) {
  return api.post('/desktop/open', { url })
}

function complain(e: unknown) {
  window.alert((e as Error).message || t('desktop.thatDidNotWork'))
}

/** Handles a link the window can't follow itself. Returns whether it did. */
function follow(link: HTMLAnchorElement, router: Router): boolean {
  if (!link.getAttribute('href')) return false
  const url = new URL(link.href, location.href)
  if (link.hasAttribute('download')) {
    const name = link.download || url.pathname.split('/').pop() || 'download'
    if (url.protocol === 'blob:' || url.protocol === 'data:') {
      // Fetched at once: pages free the address as soon as they've clicked.
      fetch(url.href).then((r) => r.blob()).then((blob) => saveFile(name, blob)).catch(complain)
    } else if (url.origin === location.origin) {
      api.post('/desktop/save-url', { path: url.pathname + url.search, name }).catch(complain)
    } else {
      openInBrowser(url.href).catch(complain)
    }
    return true
  }
  if (url.origin !== location.origin) {
    if (['http:', 'https:', 'mailto:'].includes(url.protocol)) openInBrowser(url.href).catch(complain)
    return true
  }
  if (link.target === '_blank') {
    // The window has no tabs: the page opens in place.
    router.push(url.pathname + url.search + url.hash)
    return true
  }
  return false
}

/** Takes over the links the window can't follow: clicked ones, and those
 *  pages click for themselves to start a download. */
export function handleLinks(router: Router) {
  const click = HTMLAnchorElement.prototype.click
  HTMLAnchorElement.prototype.click = function (this: HTMLAnchorElement) {
    if (!follow(this, router)) click.call(this)
  }
  // After the page's own handlers, which may open a file in the app instead.
  document.addEventListener('click', (event) => {
    if (event.defaultPrevented || event.button !== 0) return
    const link = (event.target as Element | null)?.closest?.('a')
    if (link instanceof HTMLAnchorElement && follow(link, router)) event.preventDefault()
  })
}
