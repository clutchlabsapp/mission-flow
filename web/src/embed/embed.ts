// Puts Mission Flow forms on another site. The site adds this script and,
// wherever a form goes:
//
//   <div data-mission-flow-form="gala"></div>
//
// The form is drawn straight into the page, not in a frame, so it sizes
// itself like the page's own content. It comes in one of two looks:
//
// - Mission Flow's (the default): the app's own styling, inside a shadow
//   root so the page's styles and the form's stay out of each other's way.
// - The page's (data-style="page"): plain markup with Bootstrap's class
//   names and no colours or fonts of its own, so the site's styles apply.
//
// data-prefill takes the same JSON a prefill link does, and an ?entry= on
// the page's own address fills the form as it does on the form's page.
// data-theme="dark" draws Mission Flow's look in its dark colours.
//
// Pages that add forms after loading call MissionFlow.embedForms().

import 'bootstrap/dist/css/bootstrap.min.css'
import '../theme.css'
import '../styles.css'
import './look.css'
import pageCss from './page.css?inline'
import { createApp } from 'vue'
import PublicForm from '../components/PublicForm.vue'
import { apiConfig } from '../api'
import { readPrefill } from '../forms'
import { derive } from '../theme'
import type { Branding } from '../types'

// Everything is fetched from the server this script came from.
const script = document.currentScript as HTMLScriptElement | null
const origin = script?.src ? new URL(script.src).origin : location.origin
apiConfig.base = `${origin}/api`
apiConfig.credentials = 'omit'

const mounted = new WeakSet<Element>()
let count = 0
let branding: Promise<Branding | null> | null = null

function prefillFor(el: HTMLElement) {
  const fromPage = new URLSearchParams(location.search).get('entry')
  return { ...readPrefill(el.dataset.prefill), ...readPrefill(fromPage ?? undefined) }
}

/** The Mission Flow look: the app's stylesheet and the install's accent,
 *  inside a shadow root. The form shows once its stylesheet is in, so it
 *  never flashes unstyled. */
function inShadow(el: HTMLElement): HTMLElement {
  const shadow = el.shadowRoot ?? el.attachShadow({ mode: 'open' })
  const mode = el.dataset.theme === 'dark' ? 'dark' : 'light'
  const sheet = document.createElement('link')
  sheet.rel = 'stylesheet'
  sheet.href = `${origin}/embed/form.css`
  const box = document.createElement('div')
  box.className = 'mf-embed'
  box.dataset.bsTheme = mode
  box.style.visibility = 'hidden'
  sheet.onload = sheet.onerror = () => box.style.removeProperty('visibility')
  shadow.replaceChildren(sheet, box)
  branding ??= fetch(`${origin}/api/branding`).then((r) => (r.ok ? r.json() : null)).catch(() => null)
  branding.then((b) => {
    if (!b) return
    for (const [name, value] of Object.entries(derive(mode === 'dark' ? b.dark : b.light, mode))) box.style.setProperty(name, value)
  })
  return box
}

/** The page's look: the form's markup straight in the page, with only the
 *  layout it needs to work. */
function inPage(el: HTMLElement): HTMLElement {
  if (!document.getElementById('mission-flow-embed')) {
    const style = document.createElement('style')
    style.id = 'mission-flow-embed'
    style.textContent = pageCss
    document.head.prepend(style)
  }
  const box = document.createElement('div')
  box.className = 'mf-embed'
  el.replaceChildren(box)
  return box
}

function mount(el: HTMLElement) {
  const slug = el.dataset.missionFlowForm
  if (!slug || mounted.has(el)) return
  mounted.add(el)
  const box = el.dataset.style === 'page' ? inPage(el) : inShadow(el)
  const app = createApp(PublicForm, { slug, prefill: prefillFor(el) })
  // Two forms on one page must not hand out the same element ids.
  app.config.idPrefix = `mf${++count}`
  app.mount(box)
}

/** Draws every form placeholder on the page not drawn yet. */
function embedForms(root: ParentNode = document) {
  root.querySelectorAll<HTMLElement>('[data-mission-flow-form]').forEach(mount)
}

;(window as unknown as { MissionFlow: object }).MissionFlow = { embedForms }

if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', () => embedForms())
else embedForms()
