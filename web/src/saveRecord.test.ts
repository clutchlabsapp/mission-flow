import assert from 'node:assert/strict'
import { test } from 'node:test'
import { SaveConflict, clashes, saveChanges } from './saveRecord.ts'
import type { RecordDTO } from './types.ts'

const record = (data: Record<string, unknown>, updatedAt: string) => ({ id: 'R', objectApiName: 'person', data, references: {}, updatedAt, canEdit: true, canDelete: true }) as unknown as RecordDTO

/** A server holding one record, that refuses a save from an older version. */
function server(start: RecordDTO) {
  let now = start
  const saves: unknown[] = []
  return {
    saves,
    set: (next: RecordDTO) => { now = next },
    get: async <T>() => now as T,
    patch: async <T>(_path: string, body: unknown) => {
      const { data, updatedAt } = body as { data: Record<string, unknown>; updatedAt: string }
      saves.push(body)
      if (updatedAt !== now.updatedAt) throw Object.assign(new Error('changed'), { status: 409 })
      now = record({ ...now.data, ...data }, updatedAt + '+')
      return now as T
    },
  }
}

test('only fields both people changed clash', () => {
  assert.deepEqual(clashes({ a: 1, b: 2 }, { a: 1, b: 3 }, ['a']), [])
  assert.deepEqual(clashes({ a: 1, b: 2 }, { a: 5, b: 3 }, ['a']), ['a'])
  assert.deepEqual(clashes({ a: null }, {}, ['a']), [])
})

test('a save after someone changed other fields goes through, keeping theirs', async () => {
  const opened = record({ phone: '1', email: 'x' }, 't1')
  const api = server(opened)
  api.set(record({ phone: '2', email: 'x' }, 't2'))
  const saved = await saveChanges(api, '/records/person/R', opened, { email: 'y' })
  assert.deepEqual(saved.data, { phone: '2', email: 'y' })
  assert.equal(api.saves.length, 2)
})

test('a save after someone changed the same field is stopped, with their version', async () => {
  const opened = record({ phone: '1' }, 't1')
  const api = server(opened)
  api.set(record({ phone: '2' }, 't2'))
  await assert.rejects(saveChanges(api, '/records/person/R', opened, { phone: '3' }), (e: unknown) =>
    e instanceof SaveConflict && e.fields.join() === 'phone' && e.theirs.data.phone === '2')
})

test('other refusals are not retried', async () => {
  const api = { get: async <T>() => ({}) as T, patch: async () => { throw Object.assign(new Error('no'), { status: 403 }) } }
  await assert.rejects(saveChanges(api, '/p', record({}, 't'), { a: 1 }), /no/)
})
