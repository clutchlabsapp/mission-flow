import assert from 'node:assert/strict'
import { afterEach, test } from 'node:test'
import { asMoment, fromBox, momentCell, orgZone, setZone, showDay, showMoment, toBox } from './zone.ts'

afterEach(() => setZone('UTC'))

test('a time typed is the organization\'s, kept in UTC and shown as typed', () => {
  for (const [zone, typed, kept] of [
    ['UTC', '2027-05-01T18:00', '2027-05-01T18:00:00Z'],
    ['America/Chicago', '2027-05-01T18:00', '2027-05-01T23:00:00Z'],
    ['America/Chicago', '2027-01-01T18:00', '2027-01-02T00:00:00Z'],
    ['Asia/Kolkata', '2027-05-01T00:15', '2027-04-30T18:45:00Z'],
    ['Pacific/Kiritimati', '2027-05-01T00:00', '2027-04-30T10:00:00Z'],
    // The hours beside a change of the clocks, either side of UTC.
    ['America/Chicago', '2027-03-14T01:59', '2027-03-14T07:59:00Z'],
    ['America/Chicago', '2027-03-14T03:00', '2027-03-14T08:00:00Z'],
    ['Europe/Berlin', '2027-03-28T01:59', '2027-03-28T00:59:00Z'],
    ['Europe/Berlin', '2027-03-28T03:00', '2027-03-28T01:00:00Z'],
    ['America/Chicago', '2026-11-01T00:59', '2026-11-01T05:59:00Z'],
    ['America/Chicago', '2026-11-01T02:00', '2026-11-01T08:00:00Z'],
  ]) {
    setZone(zone)
    assert.equal(fromBox(typed), kept, `${zone} ${typed}`)
    assert.equal(toBox(kept), typed, `${zone} ${kept}`)
  }
})

test('every hour of a year goes there and back, but the one clocks repeat', () => {
  setZone('America/Chicago')
  let wrong = 0
  for (let at = Date.UTC(2026, 0, 1); at < Date.UTC(2027, 0, 1); at += 3_600_000) {
    const kept = `${new Date(at).toISOString().slice(0, 19)}Z`
    if (fromBox(toBox(kept)) !== kept) wrong++
  }
  assert.equal(wrong, 1)
})

test('a time the clocks skip is the one an hour later', () => {
  setZone('America/Chicago')
  assert.equal(toBox(fromBox('2027-03-14T02:30')), '2027-03-14T03:30')
  setZone('Europe/Berlin')
  assert.equal(toBox(fromBox('2027-03-28T02:30')), '2027-03-28T03:30')
})

test('a box takes what else may reach it', () => {
  setZone('America/Chicago')
  assert.equal(toBox(null), '')
  assert.equal(toBox('soon-ish T Z'), '')
  // From a prefill link, with no zone: already the organization's.
  assert.equal(toBox('2027-05-01T18:00'), '2027-05-01T18:00')
  assert.equal(toBox('2027-05-01 18:00:00'), '2027-05-01T18:00')
  assert.equal(toBox('2027-05-01T18:00:00+02:00'), '2027-05-01T11:00')
  assert.equal(fromBox(''), '')
})

test('a value from elsewhere becomes the moment the server would keep', () => {
  setZone('America/Chicago')
  assert.equal(asMoment('2027-05-01T18:00'), '2027-05-01T23:00:00Z')
  assert.equal(asMoment('2027-05-01'), '2027-05-01T05:00:00Z')
  assert.equal(asMoment('2027-05-01T18:00:20Z'), '2027-05-01T18:00:20Z')
  assert.equal(asMoment('2027-05-01T18:00:00+02:00'), '2027-05-01T16:00:00Z')
  assert.equal(asMoment('soon'), 'soon')
})

test('moments read, and leave for a spreadsheet, in the organization\'s zone', () => {
  const kept = '2027-05-02T03:30:20Z'
  assert.equal(showMoment(kept), new Date(kept).toLocaleString(undefined, { timeZone: 'UTC' }))
  setZone('America/Chicago')
  assert.equal(showMoment(kept), new Date(kept).toLocaleString(undefined, { timeZone: 'America/Chicago' }))
  assert.equal(showDay(kept), new Date(kept).toLocaleDateString(undefined, { timeZone: 'America/Chicago' }))
  assert.equal(showMoment('soon'), 'soon')
  assert.equal(momentCell(kept), '2027-05-01 22:30:20')
  assert.equal(momentCell('2027-05-02T03:30:20.123Z'), '2027-05-01 22:30:20')
  assert.equal(momentCell(null), null)
})

test('a zone the browser doesn\'t know, or none, changes nothing', () => {
  setZone('America/Chicago')
  setZone('Mars/Olympus')
  setZone(undefined)
  assert.equal(orgZone.value, 'America/Chicago')
})
