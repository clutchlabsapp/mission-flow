import assert from 'node:assert/strict'
import { afterEach, test } from 'node:test'
import { addDays, daysShown, place, rangeOf, step } from './calendar.ts'
import type { RecordDTO } from './types.ts'
import { setZone } from './zone.ts'

afterEach(() => setZone('UTC'))

const record = (id: string, data: Record<string, unknown>): RecordDTO =>
  ({ id, objectApiName: 'shift', data, references: {}, canEdit: true, canDelete: true }) as RecordDTO

test('day, week and month show the days around a day', () => {
  assert.deepEqual(daysShown('day', '2026-12-30'), ['2026-12-30'])
  const week = daysShown('week', '2026-12-30') // a Wednesday
  assert.deepEqual([week[0], week[6], week.length], ['2026-12-28', '2027-01-03', 7])
  const month = daysShown('month', '2027-02-14') // February 2027 starts on a Monday
  assert.deepEqual([month[0], month[month.length - 1], month.length], ['2027-02-01', '2027-02-28', 28])
  const december = daysShown('month', '2026-12-01')
  assert.deepEqual([december[0], december[december.length - 1], december.length % 7], ['2026-11-30', '2027-01-03', 0])
})

test('the arrows move a day, a week or a month', () => {
  assert.equal(step('day', '2026-12-31', 1), '2027-01-01')
  assert.equal(step('week', '2026-12-30', -1), '2026-12-23')
  assert.equal(step('month', '2027-01-31', 1), '2027-02-01')
  assert.equal(step('month', '2027-01-15', -1), '2026-12-01')
  assert.equal(addDays('2027-03-14', 1), '2027-03-15')
})

test('the range asked for starts and ends at midnight in the organization\'s zone', () => {
  setZone('America/Chicago')
  // The clocks go forward on 14 March 2027, so the week is an hour short.
  assert.deepEqual(rangeOf(daysShown('week', '2027-03-10'), true), { from: '2027-03-08T06:00:00Z', to: '2027-03-15T05:00:00Z' })
  assert.deepEqual(rangeOf(['2027-03-10'], false), { from: '2027-03-10', to: '2027-03-11' })
})

test('timed records sit at their hours, side by side when they overlap', () => {
  setZone('America/Chicago')
  const day = '2027-05-04'
  const placed = place([
    record('a', { starts: '2027-05-04T14:00:00Z', ends: '2027-05-04T16:00:00Z' }), // 9 to 11
    record('b', { starts: '2027-05-04T15:00:00Z', ends: '2027-05-04T17:00:00Z' }), // 10 to 12
    record('c', { starts: '2027-05-04T16:30:00Z' }), // 11:30, an hour
    record('d', { starts: '2027-05-04T20:00:00Z', ends: '2027-05-04T21:00:00Z' }), // 3 pm, alone
    record('e', { starts: '2027-05-05T14:00:00Z' }), // the next day
  ], [day], 'starts', 'ends', true).get(day)!
  const at = Object.fromEntries(placed.map((p) => [p.record.id, [p.start, p.end, p.lane, p.lanes]]))
  assert.deepEqual(at, {
    a: [540, 660, 0, 2],
    b: [600, 720, 1, 2],
    c: [690, 750, 0, 2],
    d: [900, 960, 0, 1],
  })
})

test('a record through midnight shows on both days it touches', () => {
  setZone('America/Chicago')
  const days = ['2027-05-04', '2027-05-05', '2027-05-06']
  const placed = place([record('night', { starts: '2027-05-05T03:00:00Z', ends: '2027-05-05T11:00:00Z' })], days, 'starts', 'ends', true)
  const first = placed.get('2027-05-04')![0]
  const second = placed.get('2027-05-05')![0]
  assert.deepEqual([first.start, first.end, first.continued, first.continues], [22 * 60, 24 * 60, false, true])
  assert.deepEqual([second.start, second.end, second.continued, second.continues], [0, 6 * 60, true, false])
  assert.equal(placed.get('2027-05-06')!.length, 0)
})

test('a day the clocks change still puts records at their clock times', () => {
  setZone('America/Chicago')
  // 2 am does not happen on 14 March 2027: 1:30 am is CST, 3:30 am CDT.
  const day = '2027-03-14'
  const placed = place([
    record('early', { starts: '2027-03-14T07:30:00Z' }),
    record('later', { starts: '2027-03-14T08:30:00Z' }),
  ], [day], 'starts', undefined, true).get(day)!
  assert.deepEqual(placed.map((p) => [p.record.id, p.start]), [['early', 90], ['later', 210]])
})

test('dates are all day, and run to their end date', () => {
  const days = daysShown('week', '2027-05-05')
  const placed = place([
    record('trip', { day: '2027-05-04', until: '2027-05-06' }),
    record('one', { day: '2027-05-05' }),
    record('backwards', { day: '2027-05-07', until: '2027-05-01' }),
  ], days, 'day', 'until', false)
  const on = (day: string) => placed.get(day)!.map((p) => p.record.id).sort()
  assert.deepEqual([on('2027-05-03'), on('2027-05-04'), on('2027-05-05'), on('2027-05-06'), on('2027-05-07')], [[], ['trip'], ['one', 'trip'], ['trip'], ['backwards']])
  assert.ok(placed.get('2027-05-05')!.every((p) => p.allDay))
})
