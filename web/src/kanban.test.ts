import assert from 'node:assert/strict'
import { test } from 'node:test'
import { kanbanColumns, moveCard } from './kanban.ts'
import type { FieldDef, RecordDTO } from './types.ts'

const stage: FieldDef = {
  apiName: 'stage', label: 'Stage', type: 'picklist',
  picklistValues: [
    { value: 'new', label: 'New', active: true },
    { value: 'old', label: 'Old', active: false },
    { value: 'won', label: 'Won', active: true },
  ],
} as FieldDef

const record = (id: string, stage?: string | null): RecordDTO =>
  ({ id, objectApiName: 'deal', data: { stage }, references: {}, canEdit: true, canDelete: true })

test('columns follow the picklist, then strays, then none', () => {
  const columns = kanbanColumns(stage, [record('a', 'won'), record('b'), record('c', 'new'), record('d', 'old'), record('e', 'gone'), record('f', 'won'), record('g', '')], 'None')
  assert.deepEqual(columns.map((c) => [c.label, c.records.map((r) => r.id)]), [
    ['New', ['c']],
    ['Won', ['a', 'f']],
    ['Old', ['d']],
    ['gone', ['e']],
    ['None', ['b', 'g']],
  ])
})

test('an empty board still has a column per choice and one for none', () => {
  assert.deepEqual(kanbanColumns(stage, [], 'None').map((c) => c.value), ['new', 'won', null])
})

test('a moved card goes to the top of its new column with the new value', () => {
  const before = kanbanColumns(stage, [record('a', 'new'), record('b', 'won')], 'None')
  const after = moveCard(before, 'stage', 'a', 'won')
  assert.deepEqual(after.map((c) => c.records.map((r) => r.id)), [[], ['a', 'b'], []])
  assert.equal(after[1].records[0].data.stage, 'won')
  assert.equal(before[0].records[0].data.stage, 'new', 'the board before is left as it was')
  assert.deepEqual(moveCard(after, 'stage', 'a', null).map((c) => c.records.map((r) => r.id)), [[], ['b'], ['a']])
  assert.equal(moveCard(before, 'stage', 'nobody', 'won'), before)
})
