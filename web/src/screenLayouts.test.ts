import assert from 'node:assert/strict'
import { test } from 'node:test'
import { asView } from './screenLayouts.ts'

test('a kanban\'s lanes are the choices of its field, which moves only with a handler', () => {
  const node = {
    type: 'kanban' as const, name: 'board', field: 'stage', onMove: 'move',
    lanes: [{ value: 'draft', label: 'Draft' }, { value: 'sent', label: 'Sent' }],
    columns: [{ key: 'name', label: 'Grant' }],
    rows: [{ id: 'a', name: 'Arts', stage: 'sent' }],
  }
  const { result, schema } = asView(node)
  const stage = schema.schema.fields.find((f) => f.apiName === 'stage')!
  assert.deepEqual(stage.picklistValues?.map((p) => p.label), ['Draft', 'Sent'])
  assert.equal(schema.fieldAccess.stage, 'edit')
  assert.equal(result.definition.layoutField, 'stage')
  assert.equal(result.page.records[0].id, 'a')
  assert.equal(asView({ ...node, onMove: undefined }).schema.fieldAccess.stage, 'read')
})

test('a calendar with times is timed, and one of days is not', () => {
  const base = { type: 'calendar' as const, field: 'due', columns: [{ key: 'name', label: 'Grant' }] }
  const timed = asView({ ...base, rows: [{ id: 'a', due: '2027-03-01T15:00:00Z' }] })
  const days = asView({ ...base, rows: [{ id: 'a', due: '2027-03-01' }] })
  assert.equal(timed.schema.schema.fields.find((f) => f.apiName === 'due')!.type, 'datetime')
  assert.equal(days.schema.schema.fields.find((f) => f.apiName === 'due')!.type, 'date')
})

test('a grid edits only the columns marked edit, and only with a save handler', () => {
  const node = {
    type: 'grid' as const, name: 'rows', onSave: 'save',
    columns: [
      { key: 'name', label: 'Grant' },
      { key: 'amount', label: 'Amount', edit: true, inputType: 'number' },
      { key: 'stage', label: 'Stage', edit: true, options: [{ value: 'draft', label: 'Draft' }] },
    ],
    rows: [{ id: 'a', name: 'Arts', amount: 5, stage: 'draft' }],
  }
  const { result, schema } = asView(node)
  assert.deepEqual(schema.fieldAccess, { name: 'read', amount: 'edit', stage: 'edit' })
  assert.deepEqual(result.columns.map((c) => c.type), ['text', 'number', 'picklist'])
  assert.equal(asView({ ...node, onSave: undefined }).schema.fieldAccess.amount, 'read')
})
