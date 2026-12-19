import { test } from 'node:test'
import assert from 'node:assert/strict'
import { isDateField, needsDays, takesValue } from './dateFilters.ts'
import type { FieldDef } from './types.ts'

test('date filters are offered for dates, moments and formulas that give one', () => {
  const field = (f: Partial<FieldDef>) => ({ apiName: 'x', label: 'X', ...f }) as FieldDef
  assert.equal(isDateField(field({ type: 'date' })), true)
  assert.equal(isDateField(field({ type: 'datetime' })), true)
  assert.equal(isDateField(field({ type: 'formula', formulaReturnType: 'date' })), true)
  assert.equal(isDateField(field({ type: 'formula' })), false)
  assert.equal(isDateField(field({ type: 'text' })), false)
  assert.equal(isDateField(null), false)
})

test('only the last and next days filters take a value among the date ones', () => {
  assert.equal(needsDays('lastDays'), true)
  assert.equal(takesValue('nextDays'), true)
  assert.equal(takesValue('thisMonth'), false)
  assert.equal(takesValue('isNull'), false)
  assert.equal(takesValue('gte'), true)
})
