import { test } from 'node:test'
import assert from 'node:assert/strict'
import { filterChoices } from './filterChoices.ts'
import type { FieldDef } from './types'

const status = { apiName: 'status', label: 'Status', type: 'picklist', picklistValues: [
  { value: 'open', label: 'Open', active: true },
  { value: 'gone', label: 'Gone', active: false },
] } as FieldDef

test('a picklist offers its active choices for whole-value operators', () => {
  assert.deepEqual(filterChoices(status, 'eq'), [{ value: 'open', label: 'Open' }])
  assert.deepEqual(filterChoices(status, 'ne'), [{ value: 'open', label: 'Open' }])
  assert.equal(filterChoices(status, 'contains'), undefined)
})

test('a checkbox offers yes and no', () => {
  const box = { apiName: 'done', label: 'Done', type: 'checkbox' } as FieldDef
  assert.deepEqual(filterChoices(box, 'eq')?.map((c) => c.value), ['true', 'false'])
})

test('a multi-select offers its choices for includes', () => {
  const tags = { ...status, type: 'multipicklist' } as FieldDef
  assert.equal(filterChoices(tags, 'includes')?.length, 1)
})

test('text and unknown fields are typed', () => {
  assert.equal(filterChoices({ apiName: 'name', label: 'Name', type: 'text' } as FieldDef, 'eq'), undefined)
  assert.equal(filterChoices(undefined, 'eq'), undefined)
})
