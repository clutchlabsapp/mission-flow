import { test } from 'node:test'
import assert from 'node:assert/strict'
import { copyOf, sameData } from './copies.ts'

test('a copy can change without changing the original', () => {
  const original = { name: 'Ada', tags: ['a'] }
  const copy = copyOf(original)
  copy.tags.push('b')
  assert.deepEqual(original.tags, ['a'])
  assert.ok(sameData(original, { name: 'Ada', tags: ['a'] }))
  assert.ok(!sameData(original, copy))
})
