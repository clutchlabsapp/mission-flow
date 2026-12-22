// The run's second language. The tests are written in English, as a person
// reading the app in English would describe it. In the `<model>:language`
// projects the same tests run with the app in one of the other languages it
// comes with, picked by the run's seed: wherever a test names something by
// its English words, the words of that language are looked for as well. The
// English stays in, because what an organization writes itself, such as its
// fields and forms, is not translated.
//
// `SECOND_LANGUAGE=fr npm test` picks the language instead.
import type { Locator, Page } from '@playwright/test'
import { shipped } from '../../web/src/i18n/catalogs.ts'
import { english } from '../../web/src/i18n/en.ts'
import { server } from '../../web/src/i18n/server.ts'
import { RUN_SEED, Rand, hash } from './random.ts'

/** What an administrator sees each language called. */
export const NAMES: Record<string, string> = { es: 'Spanish', fr: 'French', zh: 'Chinese' }

export const SECOND = process.env.SECOND_LANGUAGE ?? new Rand(hash(RUN_SEED, 'second language')).pick(Object.keys(shipped).sort())

/** The words of a language, by key. */
export const wordsOf = (code: string) => {
  if (!shipped[code]) throw new Error(`SECOND_LANGUAGE is ${code}, but the app comes with ${Object.keys(shipped).join(', ')}`)
  return shipped[code]()
}

interface Entry { from: string; to: string[] }

const HOLE = /\{\w+\}/
const escape = (text: string) => text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
const tidy = (text: string) => text.trim().replace(/\s+/g, ' ')
/** A pattern for a phrase with its `{name}`s standing for anything. */
const loose = (text: string) => tidy(text).split(/\{\w+\}/).map(escape).join('.*?').replace(/ /g, '\\s+')

let entries: Entry[] = []
const made = new WeakSet<RegExp>()
const cache = new Map<string, RegExp | string>()

/** The patterns for a filled-in phrase, such as "New Person" from
 *  "New {label}": the same phrase in the other language, with the same parts
 *  in it. `open` takes a phrase that stops partway, as "Installed Events"
 *  does for "Installed {name} {version}.". */
function filled(entry: Entry, text: string, open: boolean): string[] {
  const parts = tidy(entry.from).split(HOLE)
  if (parts.join('').replace(/[^A-Za-z]/g, '').length < (open ? 3 : 2)) return []
  const names = [...entry.from.matchAll(/\{(\w+)\}/g)].map((m) => m[1])
  // `more` is a part the text may have stopped partway through.
  const translated = (got: Map<string, string>, more?: string) => entry.to.map((to) => tidy(to).split(/(\{\w+\})/).map((piece) => {
    const name = /^\{(\w+)\}$/.exec(piece)?.[1]
    if (!name) return escape(piece).replace(/ /g, '\\s+')
    const value = got.get(name)
    if (value === undefined) return '.*?'
    const own = value.length > 2 ? alternatives(value, true) : []
    return `(?:${[escape(value), ...own].join('|')})${name === more ? '.*?' : ''}`
  }).join(''))
  // Every way the words could fall: "Installed Upcoming Events" may be a
  // name of two words, or a name and a version.
  const found: string[] = []
  for (let holes = names.length; holes > 0; holes--) {
    if (holes < names.length && !open) break
    for (const tail of [parts[holes], '']) {
      const cut = tail === '' && parts[holes] !== ''
      if (cut && (!open || parts.slice(0, holes).join('').replace(/[^A-Za-z]/g, '').length < 3)) continue
      const match = new RegExp(`^${parts.slice(0, holes).map(escape).join('(.*?)')}(.*?)${escape(tail)}$`, 'i').exec(text)
      // The last part is captured by the group before the tail.
      if (!match) continue
      found.push(...translated(new Map(names.slice(0, holes).map((name, i) => [name, match[i + 1]])), open && tail === '' ? names[holes - 1] : undefined))
      break
    }
  }
  if (found.length) return found
  // Text that starts partway through, as "with status New" does in
  // "{count} entries with status {status}".
  for (let i = 0; open && i < names.length; i++) {
    const words = parts[i].trim().split(' ')
    for (let from = 0; from < words.length; from++) {
      const lead = words.slice(from).join(' ')
      if (lead.replace(/[^A-Za-z]/g, '').length < 8) break
      if (!text.toLowerCase().startsWith(`${lead.toLowerCase()} `)) continue
      const rest = text.slice(lead.length + 1)
      const after = parts[i + 1].trim()
      return translated(new Map([[names[i], after && rest.endsWith(after) ? rest.slice(0, -after.length) : rest]]), names[i])
    }
  }
  // Or that takes a piece from the middle, as "12 rows to import" does: the
  // whole phrase, with the same numbers in it.
  if (open && parts.some((part) => part.split(' · ').some((piece) => {
    const core = piece.replace(/^\W+|\W+$/g, '')
    return core.replace(/[^A-Za-z]/g, '').length >= 8 && text.replace(/[\d.,]+/g, '#').toLowerCase().split('# ').includes(core.toLowerCase())
  }))) {
    const numbers = (text.match(/\d[\d.,]*/g) ?? []).map((n) => `(?=[^]*${escape(n)})`).join('')
    return entry.to.map((to) => numbers + loose(to))
  }
  return []
}

/** Every way the other language says `text`, as patterns. `whole` is for
 *  text that is all of what is on screen, not a part of it. */
function alternatives(text: string, whole: boolean): string[] {
  const plain = tidy(text)
  const low = plain.toLowerCase()
  const out = new Set<string>()
  if (!/[a-z]{2}/i.test(plain)) return []
  // A word as short as "To" is in half of everything, so it is only itself.
  const itself = whole || low.length < 4
  for (const entry of entries) {
    const from = tidy(entry.from)
    if (itself ? from.toLowerCase() === low : from.toLowerCase().includes(low)) for (const to of entry.to) out.add(loose(to))
    else if (HOLE.test(from) && (whole || !itself)) for (const to of filled(entry, plain, !whole)) out.add(to)
  }
  // A list, as "3 created, 1 failed".
  const items = !whole && plain.includes(', ') ? plain.split(', ').map((one) => alternatives(one, true)) : []
  if (items.length && items.every((one) => one.length)) out.add(items.map((one) => `(?:${one.join('|')})`).join('\\s*[,，、]\\s*'))
  // Words with an amount after them, as "at least 500".
  const amount = /^(.*[a-z]) ([$\d.,]+)$/i.exec(plain)
  if (!out.size && amount) for (const to of alternatives(amount[1], true)) out.add(`${to}\\s+${escape(amount[2])}`)
  return [...out]
}

/** A pattern written in English, with what the other language says for
 *  every phrase it matches. */
function pattern(source: RegExp): string[] {
  const out = new Set<string>()
  const test = new RegExp(source.source, source.flags.replace(/[gy]/g, ''))
  const fills = ['7', 'x', ...(source.source.match(/(?<![\\{,\d])\d+/g) ?? [])]
  for (const entry of entries) {
    const samples = HOLE.test(entry.from) ? fills.map((v) => tidy(entry.from).replace(/\{\w+\}/g, v)) : [tidy(entry.from)]
    if (samples.some((one) => test.test(one))) for (const to of entry.to) out.add(loose(to))
  }
  return [...out]
}

/** What to look for on screen where a test says `text`. In English that is
 *  `text` itself. */
export function said(text: string | RegExp, whole = false): string | RegExp {
  if (!entries.length || (text instanceof RegExp && made.has(text))) return text
  const key = `${whole} ${text instanceof RegExp} ${text}`
  const known = cache.get(key)
  if (known) return known
  let found: string | RegExp = text
  if (typeof text === 'string') {
    const others = alternatives(text, whole)
    if (others.length) {
      const all = [escape(tidy(text)).replace(/ /g, '\\s+'), ...others].join('|')
      // Nor is a short one looked for inside others: "Asunto" is no "To".
      const alone = tidy(text).length < 4 ? `(?<![A-Za-zÀ-ÿ])(?:${all})(?![A-Za-zÀ-ÿ])` : all
      found = new RegExp(whole ? `^\\s*(?:${all})\\s*$` : alone, whole ? '' : 'i')
    }
  } else {
    const others = pattern(text)
    const start = text.source.startsWith('^') ? '^\\s*' : ''
    const end = text.source.endsWith('$') ? '\\s*$' : ''
    if (others.length) found = new RegExp(`${text.source}|${start}(?:${others.join('|')})${end}`, text.flags)
  }
  if (found instanceof RegExp) made.add(found)
  cache.set(key, found)
  return found
}

/** Whether text read off the screen says `text`, whatever its capitals: a
 *  heading may be shown all in them. */
export function says(shown: string, text: string): boolean {
  const want = said(text, true)
  return typeof want === 'string' ? shown.trim().toLowerCase() === want.toLowerCase() : new RegExp(want.source, 'i').test(shown)
}

/** The other language's patterns for a label, in full. */
export const labels = (text: string): string[] => alternatives(text, true)

/** Marks a pattern as holding the other language's words already. */
export function complete(source: RegExp): RegExp {
  made.add(source)
  return source
}

/** A CSS selector for an attribute that holds words, such as a phone
 *  table's column names. */
export function worded(attribute: string, text: string): string {
  const others = entries.filter((one) => one.from === text).flatMap((one) => one.to)
  return `:is(${[...new Set([text, ...others])].map((one) => `[${attribute}="${one.replace(/["\\]/g, '\\$&')}"]`).join(', ')})`
}

type Args = unknown[]
type Class = Record<string, (...args: Args) => unknown>

/** Has every locator and text check in this worker go through `said`. The
 *  checks reach the browser through Playwright's own `_expect`, which is
 *  not public: a new Playwright version that moves it fails loudly here. */
function listen(page: Page) {
  const locator = page.locator('html')
  const classes = [page, locator, page.frameLocator('iframe')].map((one) => Object.getPrototypeOf(one) as Class)
  const wrap = (on: Class, name: string, change: (args: Args) => Args) => {
    const real = on[name]
    if (real) on[name] = function (this: unknown, ...args: Args) { return real.apply(this, change(args)) }
  }
  const byText = ([text, options]: Args) => [said(text as string, !!(options as { exact?: boolean })?.exact), options]
  const withText = (options: unknown) => {
    const o = options as { hasText?: string | RegExp; hasNotText?: string | RegExp } | undefined
    return o && { ...o, ...(o.hasText && { hasText: said(o.hasText) }), ...(o.hasNotText && { hasNotText: said(o.hasNotText) }) }
  }
  for (const one of classes) {
    for (const name of ['getByText', 'getByLabel', 'getByPlaceholder', 'getByTitle', 'getByAltText']) wrap(one, name, byText)
    wrap(one, 'getByRole', ([role, options]) => {
      const o = options as { name?: string | RegExp; exact?: boolean } | undefined
      return [role, o?.name ? { ...o, name: said(o.name, !!o.exact) } : options]
    })
    wrap(one, 'locator', ([selector, options]) => [selector, withText(options)])
    wrap(one, 'filter', ([options]) => [withText(options)])
  }

  const own = classes[1]
  if (typeof own._expect !== 'function') throw new Error('Playwright’s Locator._expect has moved: see lib/language.ts')
  wrap(own, '_expect', ([kind, options]) => {
    const o = options as { expectedText?: { string?: string; regexSource?: string; regexFlags?: string; matchSubstring?: boolean }[] }
    if (!/^to\.(have|contain)\.text/.test(kind as string) || !o.expectedText) return [kind, options]
    return [kind, {
      ...o,
      expectedText: o.expectedText.map((one) => {
        const text = one.string ?? new RegExp(one.regexSource!, one.regexFlags)
        const found = text === '' ? text : said(text, !one.matchSubstring)
        return found instanceof RegExp ? { ...one, string: undefined, regexSource: found.source, regexFlags: found.flags } : one
      }),
    }]
  })

  // A choice is picked by the words it shows, so find which one that is.
  const select = own.selectOption
  own.selectOption = async function (this: unknown, ...args: Args) {
    const [choice, ...rest] = args
    const label = typeof choice === 'string' ? choice : (choice as { label?: string } | null)?.label
    if (!label) return select.apply(this, args)
    const want = said(label, true)
    const options = (this as Locator).locator('option')
    for (const until = Date.now() + 10_000; ; await new Promise((r) => setTimeout(r, 100))) {
      const all = await options.evaluateAll((list) => (list as HTMLOptionElement[]).map((o) => ({ label: o.label, value: o.value })))
      if (all.some((o) => o.label.trim() === label || (typeof choice === 'string' && o.value === choice))) return select.apply(this, args)
      const found = want instanceof RegExp && all.find((o) => want.test(o.label))
      if (found) return select.apply(this, [{ label: found.label }, ...rest])
      if (Date.now() > until) return select.apply(this, args)
    }
  }
}

let listening = false

/** Reads the app in `code` from here on in this worker. */
export async function readIn(page: Page, code: string) {
  const words = await wordsOf(code)
  const all: Record<string, string> = { ...english, ...server }
  const byKey = new Map<string, Entry>()
  for (const [key, from] of Object.entries(all)) {
    const base = /^(.*)\.(one|other)$/.exec(key)?.[1]
    const to = base ? Object.keys(words).filter((k) => k.startsWith(`${base}.`) && !k.slice(base.length + 1).includes('.')).map((k) => words[k]) : [words[key]]
    byKey.set(key, { from, to: to.filter((one) => one && one !== from) })
  }
  entries = [...byKey.values()].filter((one) => one.to.length)
  cache.clear()
  if (!listening) listen(page)
  listening = true
}

/** Looks for English alone again. */
export function readInEnglish() {
  entries = []
  cache.clear()
}
