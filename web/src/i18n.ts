import { reactive } from 'vue'
import { api, languageHeader, serverWords } from './api.ts'
import { serverEnglish, shipped } from './i18n/catalogs.ts'
import { english } from './i18n/en.ts'
import type { OfferedLanguage, Words } from './types.ts'

// The app's words. English is always in hand: it is what the app is written
// in, and what shows for any word another language lacks. One other language
// at a time is laid over it: the words this build ships, then the ones an
// administrator saved. Those are kept in the browser with the stamp they came
// with, and asked for again only when the server's stamp has changed.

const CHOICE_KEY = 'mission-flow-language'
export { english }

const wordsKey = (code: string) => `mission-flow-words-${code}`

/** The language people read, and what they chose. `edition` moves when the
 *  words of the language in use change, so what is on screen is drawn again. */
export const language = reactive<{ chosen: string | null; inUse: string; edition: number }>({
  chosen: read(CHOICE_KEY),
  inUse: 'en',
  edition: 0,
})

/** The languages this install offers, which arrive with its look. */
export const offered = reactive<{ default: string; languages: OfferedLanguage[] }>({ default: '', languages: [] })

let current: Words = {}

function read(key: string): string | null {
  try { return localStorage.getItem(key) } catch { return null }
}

function keep(key: string, value: string | null) {
  try {
    if (value === null) localStorage.removeItem(key)
    else localStorage.setItem(key, value)
  } catch { /* Storage is blocked or full: asked for again next time. */ }
}

const rules = new Map<string, Intl.PluralRules>()
function pluralRules(code: string): Intl.PluralRules {
  let found = rules.get(code)
  if (!found) {
    try { found = new Intl.PluralRules(code) } catch { found = new Intl.PluralRules('en') }
    rules.set(code, found)
  }
  return found
}

/** The words for a key in the language being read, with `{name}` filled in
 *  from `args`; English where the language has none, undefined where English
 *  has none either. A key with forms for one and for several, such as
 *  `{ one: '{count} record', other: '{count} records' }`, picks by `count`. */
export function words(key: string, args: Record<string, string | number> = {}): string | undefined {
  void language.edition
  const code = language.inUse
  const pick = (from: Words, tongue: string) => from[key] ??
    (typeof args.count === 'number' ? from[`${key}.${pluralRules(tongue).select(args.count)}`] ?? from[`${key}.other`] : undefined)
  const text = (code === 'en' ? undefined : pick(current, code)) ?? pick(english, 'en')
  return text?.replace(/\{(\w+)\}/g, (whole, name: string) => (name in args ? String(args[name]) : whole))
}

/** The label for a key. A key with no words shows itself, so the gap is
 *  plain to see. */
export function t(key: string, args: Record<string, string | number> = {}): string {
  return words(key, args) ?? key
}

export const pickable = (code: string) => code === 'en' || offered.languages.some((one) => one.code === code && one.enabled)

/** The offered language nearest one a browser asks for: the same, else the
 *  same without its region, else another region's. */
function nearest(tag: string): string | undefined {
  const asked = tag.toLowerCase()
  const base = asked.split('-')[0]
  if (pickable(asked)) return asked
  if (pickable(base)) return base
  return offered.languages.find((one) => one.enabled && one.code.startsWith(`${base}-`))?.code
}

/** The language to read in: the person's choice, else the install's, else
 *  the first their browser asks for that is on offer, else English. */
export function settle(asked: readonly string[] = typeof navigator === 'undefined' ? [] : navigator.languages ?? []): string {
  if (language.chosen && pickable(language.chosen)) return language.chosen
  if (offered.default && pickable(offered.default)) return offered.default
  for (const tag of asked) {
    const found = nearest(tag)
    if (found) return found
  }
  return 'en'
}

/** What administrators saved over the app's words, from this browser when
 *  its copy is current. */
async function savedWords(code: string): Promise<Words> {
  const stamp = offered.languages.find((one) => one.code === code)?.stamp ?? 0
  if (!stamp) {
    keep(wordsKey(code), null)
    return {}
  }
  let kept: { stamp?: number; words?: Words } = {}
  try { kept = JSON.parse(read(wordsKey(code)) ?? '{}') ?? {} } catch { /* Unreadable: asked for again. */ }
  if (kept.stamp === stamp && kept.words) return kept.words
  try {
    const fresh = await api.get<Words>(`/languages/${code}/words?v=${stamp}`)
    keep(wordsKey(code), JSON.stringify({ stamp, words: fresh }))
    return fresh
  } catch {
    return kept.words ?? {}
  }
}

/** The words this build ships for a language; none for one it doesn't. */
export const shippedWords = async (code: string): Promise<Words> =>
  code === 'en' ? english : (await shipped[code]?.()) ?? {}

// What the server says is known by its English, with a {name} for each part
// that varies, so an answer can be matched to its words.
let sayings: { key: string; names: string[]; match: RegExp }[] = []
let exact = new Map<string, string>()

/** Gets ready to recognize what the server says. The longest go first, as
 *  the most exact. */
export function learnServer(server: Words) {
  exact = new Map()
  sayings = []
  for (const [key, text] of Object.entries(server)) {
    const names = [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1])
    if (!names.length) exact.set(text, key)
    else sayings.push({ key, names, match: new RegExp(`^${text.split(/\{\w+\}/).map((part) => part.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('([\\s\\S]*?)')}$`) })
  }
  sayings.sort((a, b) => b.match.source.length - a.match.source.length)
}

/** Something the server said, in the language being read; as it was when it
 *  has no words for it. A part that says why is itself a saying. */
export function heard(text: string): string {
  void language.edition
  if (language.inUse === 'en' || !text) return text
  const known = exact.get(text)
  if (known) return current[known] ?? text
  for (const one of sayings) {
    const found = one.match.exec(text)
    if (!found) continue
    const words = current[one.key]
    if (!words) return text
    const args = Object.fromEntries(one.names.map((name, i) => [name, /^(err\w*|why|verb|incomparable|message)\d*$/.test(name) ? heard(found[i + 1]) : found[i + 1]]))
    return words.replace(/\{(\w+)\}/g, (whole, name: string) => args[name] ?? whole)
  }
  return text
}
serverWords.say = heard

/** What carries the language for a screen reader: the page, or for a form on
 *  someone else's page only the form's own box. */
export const spoken: { mark: (code: string) => void } = {
  mark: (code) => { if (typeof document !== 'undefined') document.documentElement.lang = code },
}

let turn = 0

/** Puts the app in the language it should be read in. English needs nothing
 *  fetched. Whoever asks last wins. */
export async function applyLanguage() {
  const mine = ++turn
  const code = settle()
  let next: Words = {}
  if (code !== 'en') {
    const [ours, theirs, server] = await Promise.all([shippedWords(code).catch(() => ({})), savedWords(code), serverEnglish().catch(() => ({}))])
    if (mine !== turn) return
    next = { ...ours, ...theirs }
    learnServer(server)
  }
  current = next
  language.inUse = code
  language.edition++
  languageHeader.code = code === 'en' ? '' : code
  spoken.mark(claimed())
}

/** The language the page tells a screen reader it is in. One with less than
 *  half its words still shows mostly English, which its voice would garble. */
export function claimed(): string {
  const all = Object.keys(english)
  return all.filter((key) => current[key]).length * 2 >= all.length ? language.inUse : 'en'
}

/** Takes the install's languages, as the server sent them. */
export function offer(list?: { default: string; offered: OfferedLanguage[] }) {
  if (!list) return
  offered.default = list.default
  offered.languages = list.offered
}

/** Reads the languages again and draws the app in them: after an
 *  administrator changes the list or the words. */
export async function refreshLanguages() {
  offer((await api.get<{ languages?: { default: string; offered: OfferedLanguage[] } }>('/branding')).languages)
  await applyLanguage()
}

/** Keeps the person's choice, or with null follows the install and their
 *  browser, and draws the app in it. */
export async function setLanguage(code: string | null) {
  language.chosen = code
  keep(CHOICE_KEY, code)
  await applyLanguage()
}

/** The words a language needs, in English: the app's and the server's, with the plural
 *  forms that language counts in instead of English's two. */
export async function wordsToWrite(code: string): Promise<Words> {
  // The forms whole numbers people meet really use. `other` stands in for
  // any that is missing.
  const forms = new Set<string>(['other'])
  for (let n = 0; n <= 200; n++) forms.add(pluralRules(code).select(n))
  const out: Words = { ...(await serverEnglish()) }
  for (const [key, text] of Object.entries(english)) {
    const base = /^(.*)\.(one|other)$/.exec(key)?.[1]
    if (!base || !(`${base}.one` in english && `${base}.other` in english)) out[key] = text
    else if (key.endsWith('.other')) for (const form of forms) out[`${base}.${form}`] = form === 'one' ? english[`${base}.one`] : text
  }
  return out
}

/** A language's name in the language being read, such as Spanish. */
export function nameOf(code: string): string {
  try {
    return new Intl.DisplayNames([language.inUse], { type: 'language' }).of(code) ?? code
  } catch {
    return code
  }
}

/** The `{names}` a translation has lost or made up, against its English. */
export function placeholderSlips(source: string, text: string): string[] {
  const names = (from: string) => new Set(from.match(/\{\w+\}/g) ?? [])
  const wanted = names(source)
  const got = names(text)
  return [...wanted].filter((one) => !got.has(one)).concat([...got].filter((one) => !wanted.has(one)))
}

/** Forgets the words kept in this browser, when someone signs out. */
export function forgetWords() {
  try {
    for (const key of Object.keys(localStorage)) if (key.startsWith(wordsKey(''))) localStorage.removeItem(key)
  } catch { /* Storage blocked: nothing was kept. */ }
}
