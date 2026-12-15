import { test } from 'node:test'
import assert from 'node:assert/strict'
import type { RouteLocationNormalizedLoaded } from 'vue-router'
import { moved, pinFor, sameItem } from './nav.ts'

const route = (name: string, params: Record<string, string> = {}) => ({ name, params }) as unknown as RouteLocationNormalizedLoaded

test('pages that can be pinned, and what pins them', () => {
  assert.deepEqual(pinFor(route('record-detail', { object: 'person', id: 'abc' })), { item: { type: 'record', ref: 'person/abc' } })
  assert.deepEqual(pinFor(route('plugin-screen', { plugin: 'grants', screen: 'byFunder' })), { item: { type: 'screen', ref: 'grants/byFunder' } })
  assert.deepEqual(pinFor(route('help', { slug: 'admin/views' })), { helpSlug: 'admin/views' })
  assert.deepEqual(pinFor(route('help')), { item: { type: 'page', ref: 'help' } })
  assert.equal(pinFor(route('record-edit', { object: 'person', id: 'abc' })), null)
  assert.equal(pinFor(route('admin-users')), null)
})

test('ids match without case, and lists reorder', () => {
  assert.ok(sameItem({ type: 'view', ref: 'ab-cd' }, { type: 'view', ref: 'AB-CD' }))
  assert.ok(!sameItem({ type: 'view', ref: 'ab' }, { type: 'dashboard', ref: 'ab' }))
  assert.deepEqual(moved([1, 2, 3], 0, 2), [2, 3, 1])
  assert.deepEqual(moved([1, 2, 3], 0, 5), [1, 2, 3])
})
