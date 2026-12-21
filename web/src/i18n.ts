import { reactive } from 'vue'
import { api, languageHeader } from './api'
import { catalog as english } from './i18n/en.ts'
import { catalog as spanish } from './i18n/es.ts'
import { catalog as french } from './i18n/fr.ts'
import { catalog as chinese } from './i18n/zh.ts'
import type { Catalog, OfferedLanguage } from './types.ts'

const STORAGE_KEY = 'mission-flow-language'

// A language joins the app by its catalog. English is always there: it is the
// source, and the fallback for any word no other language has. The others are
// keyed by the tag a browser reports and Intl names: Chinese is zh, because
// a browser says zh-CN and Intl.DisplayNames knows zh, not cn.
const catalogs: Record<string, Catalog> = { en: english, es: spanish, fr: french, zh: chinese }

// The words an administrator has rewritten for one language, read from the
// server with the offered list. They are held for the language they were
// fetched for, so a language this browser later settles on without a fresh
// read falls back to the shipped words rather than another language's edits.
let edits: Record<string, string> = {}
let editsFor = ''

/** What the person chose for themselves, which beats the browser's setting. */
export const language = reactive<{ chosen: string | null; inUse: string }>({
  chosen: readStoredLanguage(),
  inUse: 'en',
})

function readStoredLanguage(): string | null {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    return stored && /^[a-z]{2,3}(-[a-z0-9]+)*$/i.test(stored) ? stored : null
  } catch {
    return null
  }
}

export function lookup(catalog: Catalog | undefined, key: string): string | undefined {
  let found: string | Catalog | undefined = catalog
  for (const part of key.split('.')) {
    if (!found || typeof found === 'string') return undefined
    found = found[part]
  }
  return typeof found === 'string' ? found : undefined
}

/** Every key a catalog holds, as `nav.page.home`. */
export const paths = (catalog: Catalog, prefix = ''): string[] =>
  Object.entries(catalog).flatMap(([name, value]) =>
    typeof value === 'string' ? [`${prefix}${name}`] : paths(value, `${prefix}${name}.`))

/** How far a language has come: the English labels it has words for, out of
 *  all of them. Words an administrator saved for this install count with the
 *  ones this build ships, since a person reading that language really does
 *  see them. The administrator's language screen draws this as a bar, so
 *  the work left in a language is visible while it is being written. */
export function progress(code: string): { done: number; total: number } {
  const catalog = catalogs[code]
  const all = paths(english)
  if (!catalog) return { done: 0, total: all.length }
  const saved = editsFor === code ? edits : {}
  return {
    done: all.filter((key) => lookup(catalog, key) !== undefined || saved[key] !== undefined).length,
    total: all.length,
  }
}

/** The languages this build has words for. An administrator can only put
 *  these on offer: a language with no catalog in this app has nothing to show
 *  people, so it is not something they can turn on. */
export const speakable = () => Object.keys(catalogs)

/** True when a catalog has a translation for every English label. A catalog
 *  that has started but not finished is not counted: it is not yet a language
 *  the app can speak. English counts, since it is the source. */
export function complete(code: string): boolean {
  const catalog = catalogs[code]
  if (!catalog || Object.keys(catalog).length === 0) return false
  const soFar = progress(code)
  return soFar.done === soFar.total
}

/** The language the page may claim in <html lang>. A screen reader told the
 *  page is Spanish would mispronounce the English it is actually showing, so a
 *  partial catalog keeps the claim English. */
export const claimed = () => (complete(language.inUse) ? language.inUse : 'en')

/** The words a key has, in the language the person reads, with `{name}`
 *  filled in from `args`. An administrator's saved edit for a word wins over
 *  the words this build ships: it is a deliberate choice made for this install
 *  and may fill a hole the shipped catalog has not reached. Undefined when no
 *  catalog and no edit has the key: the caller then has its own words to show,
 *  as a title the server sent does. */
export function words(key: string, args: Record<string, string | number> = {}): string | undefined {
  const value = (editsFor === language.inUse ? edits[key] : undefined) ??
    lookup(catalogs[language.inUse], key) ?? lookup(english, key)
  return value === undefined ? undefined : value.replace(/\{(\w+)\}/g, (whole, name: string) =>
    name in args ? String(args[name]) : whole)
}

/** The label for a key. A key no catalog has yet is shown as itself, which
 *  says plainly what is missing while a screen is still being converted. */
export function t(key: string, args: Record<string, string | number> = {}): string {
  return words(key, args) ?? key
}

/** What this install offers, read from the server where an administrator
 *  keeps the list: the languages people may choose, and the one for anyone
 *  who has not chosen. Nothing is on offer until it is read, which leaves
 *  only the language the app is written in. */
export const offered = reactive<{ default: string; languages: OfferedLanguage[] }>({
  default: '',
  languages: [],
})

/** Is a language something this person may pick? That is the administrator's
 *  call, not ours: a catalog that exists in the app is not yet a language
 *  on offer here. */
export const pickable = (code: string) =>
  offered.languages.some((one) => one.code === code && one.enabled)

/** Reads the administrator's list, then settles the language for this page.
 *  Called at start-up, and after signing in, when the person's own choice
 *  arrives with it. The same read carries back the words an administrator
 *  rewrote for the language this browser asked in, so one call gives the app
 *  both what it may offer and how far that language has been written. */
export async function sync() {
  try {
    const listed = await api.get<{
      default: string
      offered: OfferedLanguage[]
      words?: Record<string, string>
    }>('/languages')
    offered.default = listed.default ?? ''
    offered.languages = listed.offered ?? []
    // Held with the language they were asked for: a language this page later
    // settles on without reading again falls back to the words this build
    // ships, rather than wearing another language's edits.
    edits = listed.words ?? {}
    editsFor = languageHeader.code
  } catch {
    // No list read: English alone is safe, which is what it was before.
    edits = {}
    editsFor = ''
  }
  applyLanguage()
}

// The browser's own language, until the person chooses one. Only the base
// tag is looked up: someone on es-AR and someone on es-MX read the same words.
const browserLanguage = () => {
  const tag = typeof navigator === 'undefined' ? '' : navigator.language
  const base = tag.split('-')[0].toLowerCase()
  return base in catalogs ? base : 'en'
}

/** Sets the language for this browser, or clears the choice to follow it. */
export function setLanguage(code: string | null) {
  language.chosen = code
  try {
    if (code) localStorage.setItem(STORAGE_KEY, code)
    else localStorage.removeItem(STORAGE_KEY)
  } catch {
    // A browser with storage blocked still gets the language for this page.
  }
  applyLanguage()
}

export function applyLanguage() {
  // Whoever decides, in order: what the person chose, what the install
  // defaults to, what the browser asks for. Once the install's list is known,
  // it decides: a language an administrator has withdrawn is not used, even
  // one this browser still has saved. Before it is known, the app trusts the
  // person's own setting, and the language it is written in is always there
  // to fall back on.
  const listed = offered.languages.length > 0
  const wanted = [language.chosen, offered.default, browserLanguage()]
  language.inUse =
    wanted.find((code) => code && code in catalogs && (!listed || pickable(code))) ?? 'en'
  if (typeof document !== 'undefined') document.documentElement.lang = claimed()
  // The server is told which language the app settled on, so the words it
  // sends — a navigation title, a plugin's label, a validation message — are
  // in the language the person is reading. English is left off: it is what
  // the server answers with anyway, and a form embedded on another site would
  // otherwise pay for a cross-origin preflight it does not need.
  languageHeader.code = language.inUse === 'en' ? '' : language.inUse
}
