import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { english } from './i18n/en.ts'
import { parse } from '@vue/compiler-dom'

// Every word on a screen comes from the catalog, so it can be translated.
// This reads the screens' templates for words typed straight in.

const SPOKEN = new Set(['label', 'title', 'placeholder', 'alt', 'aria-label', 'aria-description', 'text', 'hint', 'message'])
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

test('no screen has words typed straight into it', () => {
  const root = new URL('.', import.meta.url).pathname
  const left: string[] = []
  for (const file of readdirSync(root, { recursive: true }) as string[]) {
    if (!file.endsWith('.vue')) continue
    for (const one of fixedEnglish(readFileSync(join(root, file), 'utf8'))) left.push(`${file}:${one.line} ${one.text}`)
  }
  assert.deepEqual(left, [])
})
