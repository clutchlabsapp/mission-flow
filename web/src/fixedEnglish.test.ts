import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { english } from './i18n/en.ts'
import { parse } from '@vue/compiler-dom'

// Every word on a screen comes from the catalog, so it can be translated.
// This reads the screens' templates for words typed straight in.

const SPOKEN = new Set(['label', 'title', 'placeholder', 'alt', 'aria-label', 'aria-description', 'text', 'hint', 'message', 'data-label'])
/** Samples of code, keys on a keyboard and addresses read the same anywhere. */
const SAME = new Set(['Ctrl+', 'us-east-1', 'qty * price', 'apiName', 'amount <= 0', 'https://', 'mail.example.org', 'hello@example.org', 'github.com/owner/repository'])
const says = (text: string) => /[A-Za-z]{2}/.test(text.replace(/&\w+;/g, '')) && !SAME.has(text.trim())

interface Node {
  type: number
  tag?: string
  content?: string | { content?: string }
  props?: { type: number; name: string; value?: { content: string }; arg?: { content: string }; exp?: { content: string } }[]
  children?: Node[]
  loc: { start: { line: number } }
}

/** Words in quotes inside an expression that is shown, such as the two in
 *  `busy ? 'Saving…' : 'Save'`. Keys and codes have no capital or space. */
function quoted(expression: string): string[] {
  const bare = expression.replace(/\bt\(\s*(['"`]).*?\1/g, 't(')
  return [...bare.matchAll(/'([^']*)'|`([^`]*)`/g)].map((m) => (m[1] ?? m[2]).replace(/\$\{[^}]*\}/g, ''))
    .filter((one) => says(one) && (/^[A-Z][a-z]/.test(one) || /[a-z] [a-z]/i.test(one)))
}

export function fixedEnglish(source: string): { line: number; text: string }[] {
  const template = /<template>[\s\S]*<\/template>/.exec(source)
  if (!template) return []
  const before = source.slice(0, template.index).split('\n').length - 1
  const found: { line: number; text: string }[] = []
  const walk = (node: Node) => {
    const line = before + node.loc.start.line
    if (node.tag === 'code' || node.tag === 'pre') return
    if (node.type === 2 && says(node.content as string)) found.push({ line, text: (node.content as string).trim().replace(/\s+/g, ' ') })
    if (node.type === 5) for (const text of quoted((node.content as { content?: string }).content ?? '')) found.push({ line, text })
    for (const prop of node.props ?? []) {
      if (prop.type === 6 && SPOKEN.has(prop.name) && prop.value && says(prop.value.content)) found.push({ line, text: prop.value.content })
      if (prop.type === 7 && prop.name === 'bind' && SPOKEN.has(prop.arg?.content ?? '')) for (const text of quoted(prop.exp?.content ?? '')) found.push({ line, text })
    }
    node.children?.forEach(walk)
  }
  walk(parse(template[0]) as unknown as Node)
  return found
}

/** The words in quotes in a script that read as English: a capitalized word,
 *  or several words. A line that needs some for another reason says why with
 *  `not words:`. */
function scripted(source: string, vue: boolean): string[] {
  const code = vue ? [...source.matchAll(/<script[\s\S]*?<\/script>/g)].map((m) => m[0]).join('\n') : source
  const found: string[] = []
  for (const line of code.replace(/\/\*[\s\S]*?\*\//g, '').split('\n')) {
    if (/^\s*(\/\/|import )|not words:/.test(line)) continue
    for (const m of line.replace(/\s\/\/ .*$/, '').matchAll(/'((?:[^'\\]|\\.)*)'|`([^`]*)`|"([^"]*)"/g)) {
      const text = (m[1] ?? m[2] ?? m[3]).replace(/\$\{[^}]*\}/g, '').replace(/\\n/g, ' ').trim()
      if (CODE.test(text)) continue
      if (/^[A-Z][a-z]+$/.test(text) || /[A-Za-z]{2,} [a-z]{2,}/.test(text)) found.push(text)
    }
  }
  return found
}
/** Keyboard keys, class names, selectors, markup and headers. */
const CODE = /^(Enter|Escape|Tab|Backspace|Delete|Home|End|Content-|[a-z]+(-[a-z]+)+( |$)|\.|<|xMidYMid)/
/** Lists of codes the app tells things apart by, whose words come from the catalog. */
const CODES = new Set(['adminTypes.ts', 'navigator/destinations.ts'])
const NAMES = new Set(['ScreenNode', 'PowerPoint', 'MissionFlow'])

test('no script has words typed straight into it', () => {
  const root = new URL('.', import.meta.url).pathname
  const left: string[] = []
  for (const file of readdirSync(root, { recursive: true }) as string[]) {
    if (!/\.(vue|ts)$/.test(file) || /\.test\.ts$|^i18n\//.test(file) || CODES.has(file)) continue
    for (const text of scripted(readFileSync(join(root, file), 'utf8'), file.endsWith('.vue'))) if (!NAMES.has(text)) left.push(`${file} ${text}`)
  }
  assert.deepEqual(left, [])
})

test('every key a screen asks for has words', () => {
  const root = new URL('.', import.meta.url).pathname
  const missing: string[] = []
  for (const file of readdirSync(root, { recursive: true }) as string[]) {
    if (!/\.(vue|ts)$/.test(file) || /\.test\.ts$|^i18n/.test(file)) continue
    for (const m of readFileSync(join(root, file), 'utf8').matchAll(/\b(?:t|say|words)\('([\w.]+)'|<T k="([\w.]+)"/g)) {
      const key = m[1] ?? m[2]
      if (!(key in english) && !(`${key}.other` in english)) missing.push(`${file} ${key}`)
    }
  }
  assert.deepEqual(missing, [])
})

/** Keys whose English is the same but which mean different things, so another
 *  language may need a word for each. */
const MEANS_ANOTHER: [string[], string][] = [
  [['common.name', 'common.personName'], "a thing's name, a person's"],
  [['common.view', 'common.viewIt'], 'a saved view, to look at'],
  [['common.entriesOf', 'common.entryCount.other'], "a form's entries by its name, how many"],
  [['common.isOpen', 'homeBlockCard.open'], 'a form taking entries, to open'],
  [['common.fromSender', 'recordHistory.from', 'auditLog.from'], "an email's sender, the old value, where someone signed in"],
  [['common.toRecipient', 'recordHistory.to'], "an email's recipient, the new value"],
  [['common.new', 'formBuilder.new', 'plugins.new'], 'to make one, an entry nobody has read, an object being added'],
  [['common.done', 'formBuilder.done'], 'a button that closes, an entry dealt with'],
  [['email.change2', 'pluginAccess.write'], 'a button that changes an account, leave to change records'],
  [['common.created', 'recordHistory.created'], 'when, that it was'],
  [['recycleBin.deleted', 'recordHistory.deleted'], 'when, that it was'],
  [['email.sent', 'formEntries.sent'], 'that it was, when'],
  [['common.layout', 'viewBuilder.layout'], "a record page's arrangement, how a view draws its records"],
  [['fieldType.email', 'nav.admin.email'], 'an address, the page that sets up sending'],
  [['formEntries.all', 'profiles.all'], 'entries, permission types'],
  [['import.import', 'nav.admin.import'], 'the button, the page'],
  [['languages.rows', 'nav.admin.languages'], 'the ones offered, the page'],
  [['nav.admin.update', 'pluginUpdate.update'], 'there is one, to install it'],
  [['pluginCatalog.installed', 'plugins.installed'], 'one plugin, the list of them'],
]

test('the same words have one key, unless they mean something else', () => {
  const allowed = new Set(MEANS_ANOTHER.map(([keys]) => [...keys].sort().join(' ')))
  const byText = new Map<string, string[]>()
  for (const [key, text] of Object.entries(english)) {
    // What goes in a phrase may be called something else on each screen.
    const same = text.replace(/\{\w+\}/g, '{}')
    byText.set(same, [...(byText.get(same) ?? []), key])
  }
  const repeated = [...byText.values()].filter((keys) => keys.length > 1).map((keys) => keys.sort().join(' '))
  assert.deepEqual(repeated.filter((keys) => !allowed.has(keys)), [], 'share a common. key, or say in MEANS_ANOTHER how they differ')
  assert.deepEqual([...allowed].filter((keys) => !repeated.includes(keys)), [], 'no longer the same words')
})

test('no screen has words typed straight into it', () => {
  const root = new URL('.', import.meta.url).pathname
  const left: string[] = []
  for (const file of readdirSync(root, { recursive: true }) as string[]) {
    if (!file.endsWith('.vue')) continue
    for (const one of fixedEnglish(readFileSync(join(root, file), 'utf8'))) left.push(`${file}:${one.line} ${one.text}`)
  }
  assert.deepEqual(left, [])
})
