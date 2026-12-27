import { test } from 'node:test'
import assert from 'node:assert/strict'
import { scrollFor, whenReachable } from './scrollTarget.ts'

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

test('going back waits for the rows that make the page tall enough', async () => {
  let clock = 0
  let room = 0
  const later = (f: () => void, ms: number) => { clock += ms; if (clock >= 200) room = 900; f() }
  await whenReachable(840, () => room, { now: () => clock, later })
  assert.equal(room, 900)
  assert.equal(clock, 200)
})

test('a page that never grows is scrolled as far as it goes, after the limit', async () => {
  let clock = 0
  await whenReachable(840, () => 0, { limit: 500, now: () => clock, later: (f, ms) => { clock += ms; f() } })
  assert.equal(clock, 500)
})
