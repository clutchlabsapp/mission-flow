import { test } from 'node:test'
import assert from 'node:assert/strict'
import { groupLabel } from './groups.ts'

test('a group by owner is headed by the owner’s name', () => {
  assert.equal(groupLabel(['u1'], ['ownerId'], null, { u1: 'Ada' }), 'Ada')
  assert.equal(groupLabel(['u2'], ['ownerId'], null, {}), 'u2')
  assert.equal(groupLabel([null], ['ownerId'], null, {}), '(blank)')
})
