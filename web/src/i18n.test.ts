import { test } from 'node:test'
import assert from 'node:assert/strict'
import { catalog as english } from './i18n/en.ts'
import { api } from './api.ts'
import { applyLanguage, claimed, complete, language, lookup, offered, paths, pickable, progress, setLanguage, sync, t, words } from './i18n.ts'

test('the app speaks its own labels in English', () => {
  assert.equal(t('nav.page.home'), 'Home')
  assert.equal(t('nav.group.analyze'), 'Analyze')
  assert.equal(t('shell.role.admin'), 'Administrator')
})

test('a key nobody has written shows itself, not a blank', () => {
  assert.equal(t('entries.status.new'), 'entries.status.new')
  assert.equal(t('nav.page'), 'nav.page')
  // ...and says so, so a caller with its own words can use them instead.
  assert.equal(words('entries.status.new'), undefined)
})

test('a label fills in the words around a person or a count', () => {
  assert.equal(t('nav.unpin', { title: 'Winter term' }), 'Unpin Winter term')
  // A placeholder with no argument stays put, so the gap is visible.
  assert.equal(t('nav.unpin'), 'Unpin {title}')
})

test('English is complete, and measures the others', () => {
  assert.ok(complete('en'))
  // Spanish and French have words, but not all of them, so neither is whole.
  assert.equal(complete('es'), false)
  assert.equal(complete('fr'), false)
  // A language with no catalog here is not whole either.
  assert.equal(complete('de'), false)
})

test('a language the app has no catalog for leaves it in English', () => {
  setLanguage('de')
  assert.equal(language.inUse, 'en')
  assert.equal(t('nav.page.home'), 'Home')
  assert.equal(claimed(), 'en')
  setLanguage(null)
  assert.equal(language.inUse, 'en')
  assert.equal(claimed(), 'en')
})

test('a partly translated language fills its gaps from English', () => {
  // Spanish has words for most of the app and none of the first-run screen yet.
  setLanguage('es')
  assert.equal(t('nav.page.home'), 'Inicio')
  assert.equal(t('welcome.name'), 'Your name')
  // The page shows Spanish words, but does not claim the whole page is Spanish.
  assert.equal(claimed(), 'en')
  setLanguage(null)
  assert.equal(language.inUse, 'en')
})

test('an administrator decides which languages this install offers', () => {
  // The list arrives from the server; until it does, the person's own setting
  // is trusted. Once it is, a language that is not on it is not used.
  offered.languages = [{ code: 'en', label: 'English', enabled: true }]
  setLanguage('es')
  assert.equal(language.inUse, 'en')
  offered.languages = [
    { code: 'en', label: 'English', enabled: true },
    { code: 'es', label: 'Spanish', enabled: true },
  ]
  setLanguage('es')
  assert.equal(language.inUse, 'es')
  // Someone who has not chosen follows the install's default.
  setLanguage(null)
  offered.default = 'es'
  applyLanguage()
  assert.equal(language.inUse, 'es')
  // A language still being translated is listed, so its progress shows, and
  // left unpickable, so nobody is landed on it: not even someone who picked
  // it before an administrator withdrew it.
  setLanguage('es')
  offered.languages = [
    { code: 'en', label: 'English', enabled: true },
    { code: 'es', label: 'Spanish', enabled: false },
  ]
  offered.default = ''
  applyLanguage()
  assert.ok(offered.languages.some((one) => one.code === 'es'))
  assert.ok(!pickable('es'))
  assert.equal(language.inUse, 'en')
  offered.languages = []
  offered.default = ''
})

test('an administrator\'s saved words lay over the ones this build ships', async () => {
  // The words people are reading are asked for, and come back with the list.
  const realGet = api.get
  const soFar = progress('es')
  api.get = async () => ({
    default: 'es',
    offered: [
      { code: 'en', label: 'English', enabled: true },
      { code: 'es', label: 'Spanish', enabled: true },
    ],
    words: { 'nav.page.home': 'Start screen', 'welcome.name': 'Name to write' },
  }) as unknown as typeof api.get
  setLanguage('es')
  await sync()
  // A saved word wins over the one this build ships, and a word the shipped
  // catalog never had is no longer missing.
  assert.equal(t('nav.page.home'), 'Start screen')
  assert.equal(t('welcome.name'), 'Name to write')
  assert.equal(progress('es').done, soFar.done + 1)
  // A word nobody saved keeps the one this build ships in that language.
  assert.equal(t('nav.group.analyze'), 'Analizar')
  // English is the source: another language's edits never dress it up.
  setLanguage('en')
  assert.equal(t('nav.page.home'), 'Home')
  api.get = realGet
  setLanguage(null)
  offered.languages = []
  offered.default = ''
})

test('every English label is a word, and no key is written twice', () => {
  const keys = paths(english)
  assert.ok(keys.length > 20)
  assert.equal(new Set(keys).size, keys.length)
  for (const key of keys) assert.ok(lookup(english, key) !== undefined && lookup(english, key) !== '')
})
