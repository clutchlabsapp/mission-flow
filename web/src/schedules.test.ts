import assert from 'node:assert/strict'
import { test } from 'node:test'
import { asRepeat, weekdayOf } from './schedules.ts'
import { nowIn } from './zone.ts'

const NOW = '2026-12-24T10:05' // a Thursday

test('now is the time in the organization\'s zone', () => {
  const at = new Date('2026-12-24T05:30:00Z')
  assert.equal(nowIn('America/Chicago', at), '2026-12-23T23:30')
  assert.equal(nowIn('UTC', new Date('2026-12-24T00:07:59Z')), '2026-12-24T00:07')
})

test('every kind of schedule opens in the one control', () => {
  assert.deepEqual(asRepeat({ kind: 'interval', seconds: 30 }, NOW), { count: 1, unit: 'minutes', start: NOW })
  assert.deepEqual(asRepeat({ kind: 'interval', seconds: 5400 }, NOW), { count: 90, unit: 'minutes', start: NOW })
  assert.deepEqual(asRepeat({ kind: 'interval', seconds: 7200 }, NOW), { count: 2, unit: 'hours', start: NOW })
  assert.deepEqual(asRepeat({ kind: 'daily', at: '02:00' }, NOW), { count: 1, unit: 'days', start: '2026-12-24T02:00' })
  assert.deepEqual(asRepeat({ kind: 'weekly', at: '09:00', weekday: 1 }, NOW), { count: 7, unit: 'days', start: '2026-12-28T09:00' })
  assert.equal(weekdayOf('2026-12-28T09:00'), 1)
  const mine = { count: 3, unit: 'days' as const, start: '2026-01-01T00:00' }
  assert.deepEqual(asRepeat({ kind: 'repeat', ...mine }, NOW), mine)
})
