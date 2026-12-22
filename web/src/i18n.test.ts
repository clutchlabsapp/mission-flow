import { test } from 'node:test'
import assert from 'node:assert/strict'
import { api, languageHeader } from './api.ts'
import { shipped } from './i18n/catalogs.ts'
import { applyLanguage, claimed, english, language, offer, placeholderSlips, setLanguage, settle, t, words, wordsToWrite } from './i18n.ts'

// A browser's storage, which node has none of.
const kept = new Map<string, string>()
Object.assign(globalThis, {
  localStorage: {
    getItem: (key: string) => kept.get(key) ?? null,
    setItem: (key: string, value: string) => void kept.set(key, value),
    removeItem: (key: string) => void kept.delete(key),
  },
})

const on = (code: string, stamp?: number) => ({ code, label: code, enabled: true, stamp })
let asked: string[] = []
let answer: Record<string, string> | Error = {}
api.get = (async (path: string) => {
  asked.push(path)
  if (answer instanceof Error) throw answer
  return answer
}) as typeof api.get

test('a label is its words, with what goes in them filled in', () => {
  assert.equal(t('nav.page.home'), 'Home')
  assert.equal(t('nav.unpin', { title: 'Winter term' }), 'Unpin Winter term')
  assert.equal(t('nav.unpin'), 'Unpin {title}')
  assert.equal(t('nobody.wrote.this'), 'nobody.wrote.this')
  assert.equal(words('nobody.wrote.this'), undefined)
})

test('with English alone, nothing is asked for whatever the browser speaks', async () => {
  asked = []
  offer({ default: '', offered: [on('en')] })
  assert.equal(settle(['es-MX', 'fr']), 'en')
  await setLanguage('es')
  assert.equal(language.inUse, 'en')
  assert.equal(languageHeader.code, '')
  assert.deepEqual(asked, [])
  await setLanguage(null)
})

test('the choice wins, then the install, then the browser', async () => {
  offer({ default: '', offered: [on('en'), on('es'), on('pt-br'), { ...on('fr'), enabled: false }] })
  assert.equal(settle(['fr', 'ES-mx']), 'es')
  assert.equal(settle(['pt']), 'pt-br')
  assert.equal(settle(['de', 'en-GB', 'es']), 'en')
  offer({ default: 'es', offered: [on('en'), on('es')] })
  assert.equal(settle(['en']), 'es')
  await setLanguage('en')
  assert.equal(settle(['es']), 'en')
  await setLanguage(null)
})

test('saved words lie over the shipped ones, and are asked for once a stamp', async () => {
  asked = []
  answer = { 'nav.page.home': 'Portada' }
  offer({ default: 'es', offered: [on('en'), on('es', 4)] })
  await applyLanguage()
  await applyLanguage()
  assert.deepEqual(asked, ['/languages/es/words?v=4'])
  assert.equal(t('nav.page.home'), 'Portada')
  assert.equal(t('nav.group.analyze'), 'Analizar')
  assert.equal(languageHeader.code, 'es')
  answer = { 'nav.page.home': 'Inicio nuevo' }
  offer({ default: 'es', offered: [on('en'), on('es', 5)] })
  await applyLanguage()
  assert.equal(asked.length, 2)
  assert.equal(t('nav.page.home'), 'Inicio nuevo')
  // When they can't be read, the last ones known will do.
  answer = new Error('offline')
  offer({ default: 'es', offered: [on('en'), on('es', 6)] })
  await applyLanguage()
  assert.equal(t('nav.page.home'), 'Inicio nuevo')
})

test('a language the app never came with works from its saved words', async () => {
  answer = { 'nav.page.home': 'Start', 'translations.imported.one': '{count} Wort', 'translations.imported.other': '{count} Wörter' }
  offer({ default: 'de', offered: [on('en'), on('de', 1)] })
  await applyLanguage()
  assert.equal(language.inUse, 'de')
  assert.equal(t('nav.page.home'), 'Start')
  assert.equal(t('nav.page.views'), 'Views')
  assert.equal(t('translations.imported', { count: 1 }), '1 Wort')
  assert.equal(t('translations.imported', { count: 7 }), '7 Wörter')
  // Mostly English still, so a screen reader is told English.
  assert.equal(claimed(), 'en')
  offer({ default: '', offered: [on('en')] })
  await applyLanguage()
})

test('each language is asked for the plural forms it counts in', () => {
  const forms = (code: string) => Object.keys(wordsToWrite(code)).filter((key) => key.startsWith('translations.imported.')).map((key) => key.split('.')[2]).sort()
  assert.deepEqual(forms('es'), ['one', 'other'])
  assert.deepEqual(forms('zh'), ['other'])
  assert.deepEqual(forms('pl'), ['few', 'many', 'one', 'other'])
})

test('a translation that loses or makes up a placeholder is caught', () => {
  assert.deepEqual(placeholderSlips('Unpin {title}', 'Quitar {title}'), [])
  assert.deepEqual(placeholderSlips('Unpin {title}', 'Quitar {titulo}'), ['{title}', '{titulo}'])
})

test('the languages the app comes with only translate words it has', async () => {
  for (const [code, load] of Object.entries(shipped)) {
    const needed = wordsToWrite(code)
    for (const [key, text] of Object.entries(await load())) {
      assert.ok(key in needed, `${code}: ${key} is not a word the app has`)
      assert.ok(text.trim(), `${code}: ${key} is blank`)
      assert.deepEqual(placeholderSlips(needed[key], text), [], `${code}: ${key}`)
    }
  }
  assert.ok(Object.values(english).every((text) => text.trim()))
})
