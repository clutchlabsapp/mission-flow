import { test } from 'node:test'
import assert from 'node:assert/strict'
import { scrollFor } from './scrollTarget.ts'

test('a link to another page starts at its top', () => {
  assert.deepEqual(scrollFor({ path: '/o/person/abc' }, { path: '/o/person' }, null), { left: 0, top: 0 })
  assert.deepEqual(scrollFor({ path: '/admin/objects/person' }, { path: '/admin/objects' }, null), { left: 0, top: 0 })
})

test('back and forward go back to where the person was', () => {
  assert.deepEqual(scrollFor({ path: '/o/person' }, { path: '/o/person/abc' }, { left: 0, top: 840 }), { left: 0, top: 840 })
})

test('a change on the same page keeps the scroll', () => {
  assert.equal(scrollFor({ path: '/views/1' }, { path: '/views/1' }, null), false)
})
