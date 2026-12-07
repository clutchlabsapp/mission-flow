import { test } from 'node:test'
import assert from 'node:assert/strict'
import { inApp, renderHelp } from './help.ts'

test('published documentation links open the page in the app', () => {
  const base = 'https://github.com/clutchlabsapp/mission-flow/blob/main/docs/'
  assert.equal(inApp(`${base}admin/fields.md#encrypted-fields`), '/help/admin/fields#encrypted-fields')
  assert.equal(inApp(`${base}guide/README.md`), '/help/guide')
  assert.equal(inApp(`${base}README.md`), '/help/index')
  assert.equal(inApp('https://example.org/a.md'), 'https://example.org/a.md')
  assert.equal(inApp(`${base}images/x.png`), `${base}images/x.png`)
})

test('help text keeps its links, in a new tab, and nothing else', () => {
  assert.equal(
    renderHelp('See [Fields](/help/admin/fields) and **this** <b>x</b>'),
    'See <a href="/help/admin/fields" target="_blank" rel="noopener noreferrer">Fields</a> and <strong>this</strong> &lt;b&gt;x&lt;/b&gt;',
  )
  assert.equal(renderHelp('[x](javascript:alert(1))'), '[x](javascript:alert(1))')
})
