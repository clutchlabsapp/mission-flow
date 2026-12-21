import { test } from 'node:test'
import assert from 'node:assert/strict'
import { catalog as english } from './i18n/en.ts'
import { claimed, complete, language, lookup, paths, setLanguage, t, words } from './i18n.ts'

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
  // Spanish has not started, and French has no catalog at all.
  assert.equal(complete('es'), false)
  assert.equal(complete('fr'), false)
})

test('a language the app cannot speak yet leaves it in English', () => {
  setLanguage('es')
  assert.equal(language.inUse, 'es')
  assert.equal(t('nav.page.home'), 'Home')
  // ...and the page does not claim a language it is not showing.
  assert.equal(claimed(), 'en')
  setLanguage(null)
  assert.equal(language.inUse, 'en')
  assert.equal(claimed(), 'en')
})

test('every English label is a word, and no key is written twice', () => {
  const keys = paths(english)
  assert.ok(keys.length > 20)
  assert.equal(new Set(keys).size, keys.length)
  for (const key of keys) assert.ok(lookup(english, key) !== undefined && lookup(english, key) !== '')
})
