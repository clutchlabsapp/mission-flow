import { test } from 'node:test'
import assert from 'node:assert/strict'
import { fitRegions, homeLayouts, layoutColumns, layoutWidths } from './home.ts'

test('every layout adds up to a whole', () => {
  for (const l of homeLayouts) {
    const total = layoutWidths(l.id).reduce((a, b) => a + b, 0)
    assert.ok(total >= 99 && total <= 100, l.id)
  }
  assert.equal(layoutColumns('20-80'), 'minmax(0, 20fr) minmax(0, 80fr)')
})

test('regions follow the layout without losing items', () => {
  assert.deepEqual(fitRegions([[1], [2], [3]], '50-50'), [[1], [2, 3]])
  assert.deepEqual(fitRegions([[1]], '20-60-20'), [[1], [], []])
})
