import assert from 'node:assert/strict'
import { test } from 'node:test'
import { type Draft, changes, isChanged, saveRows } from './grid.ts'

test('only the fields that changed are saved', () => {
  const draft: Draft = { before: { name: 'A', count: 2, tags: ['x'] }, now: { name: 'A', count: 3, tags: ['x'] } }
  assert.deepEqual(changes(draft), { count: 3 })
  assert.equal(isChanged(draft), true)
  assert.equal(isChanged({ before: { note: null }, now: { note: undefined } }), false)
  assert.equal(isChanged(undefined), false)
})

test('a row refused leaves the others saved, and says which fields were wrong', async () => {
  const drafts = new Map<string, Draft>([
    ['one', { before: { n: 1 }, now: { n: 2 } }],
    ['two', { before: { n: 1 }, now: { n: -1 } }],
    ['same', { before: { n: 1 }, now: { n: 1 } }],
    ['three', { before: { n: 1 }, now: { n: 4 } }],
  ])
  const sent: string[] = []
  const outcomes = await saveRows(drafts, async (id, data) => {
    sent.push(id)
    if ((data.n as number) < 0) throw Object.assign(new Error('Too small'), { fieldErrors: [{ field: 'n', message: 'Must be 0 or more' }] })
    return { n: data.n, saved: true }
  })
  assert.deepEqual(sent, ['one', 'two', 'three'])
  assert.deepEqual(outcomes.get('one'), { ok: true, data: { n: 2, saved: true } })
  assert.deepEqual(outcomes.get('two'), { ok: false, message: 'Too small', fields: { n: 'Must be 0 or more' } })
  assert.equal(outcomes.has('same'), false)
  assert.equal(outcomes.get('three')?.ok, true)
})
