import { test } from 'node:test'
import assert from 'node:assert/strict'
import { FOCUSABLE, focusFirst } from './focusFirst.ts'

test('nothing to focus is no error', () => {
  assert.equal(focusFirst(null), false)
  assert.equal(focusFirst({ querySelector: () => null } as unknown as ParentNode), false)
})

test('the first match gets the cursor', () => {
  let focused = false
  let asked = ''
  const root = { querySelector: (s: string) => { asked = s; return { focus: () => { focused = true } } } }
  assert.equal(focusFirst(root as unknown as ParentNode), true)
  assert.ok(focused)
  assert.equal(asked, FOCUSABLE)
})

test('hidden, disabled and read-only boxes are skipped', () => {
  assert.match(FOCUSABLE, /\[type="hidden"\]/)
  assert.match(FOCUSABLE, /select:not\(:disabled\)/)
  assert.match(FOCUSABLE, /\[readonly\]/)
})
