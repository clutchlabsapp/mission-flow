import type { RecordDTO } from './types.ts'
import { fromBox, nowIn, orgZone } from './zone.ts'

// A calendar of records, in the organization's time zone: which days each
// view shows, the range to ask the server for, and where each record sits.

export type CalendarMode = 'day' | 'week' | 'month'

const MINUTES_IN_DAY = 24 * 60
/** How long a record with a time and no end lasts. */
const DEFAULT_MINUTES = 60

/** A day, YYYY-MM-DD, moved by whole days. Days are counted as dates, so a
 *  change of the clocks makes no difference. */
export function addDays(day: string, days: number): string {
  const at = new Date(`${day}T00:00:00Z`)
  at.setUTCDate(at.getUTCDate() + days)
  return at.toISOString().slice(0, 10)
}

/** Monday is 0, Sunday 6. */
const weekday = (day: string) => (new Date(`${day}T00:00:00Z`).getUTCDay() + 6) % 7

/** Today in the organization's time zone. */
export const today = (now = new Date()) => nowIn(orgZone.value, now).slice(0, 10)

/** The days a view shows around a day: the day itself, its week from
 *  Monday, or every week its month touches. */
export function daysShown(mode: CalendarMode, day: string): string[] {
  let first = day
  let count = 1
  if (mode === 'week') {
    first = addDays(day, -weekday(day))
    count = 7
  } else if (mode === 'month') {
    const start = `${day.slice(0, 8)}01`
    const end = addDays(`${addDays(start, 31).slice(0, 8)}01`, -1)
    first = addDays(start, -weekday(start))
    count = Math.round((Date.parse(addDays(end, 6 - weekday(end))) - Date.parse(first)) / 86_400_000) + 1
  }
  return Array.from({ length: count }, (_, i) => addDays(first, i))
}

/** The day a view moves to with its arrows: a day, a week or a month on. */
export function step(mode: CalendarMode, day: string, by: number): string {
  if (mode === 'day') return addDays(day, by)
  if (mode === 'week') return addDays(day, 7 * by)
  const at = new Date(`${day.slice(0, 8)}01T00:00:00Z`)
  at.setUTCMonth(at.getUTCMonth() + by)
  return at.toISOString().slice(0, 10)
}

/** The moment a day starts in the organization's zone, as the server
 *  stores moments. */
export const dayStarts = (day: string) => fromBox(`${day}T00:00`)

/** What to ask the server for: from the first day shown to the day after
 *  the last, as days for a date field or moments for a date and time. */
export function rangeOf(days: string[], timed: boolean): { from: string; to: string } {
  const after = addDays(days[days.length - 1], 1)
  return timed ? { from: dayStarts(days[0]), to: dayStarts(after) } : { from: days[0], to: after }
}

/** A record on one day: across the top when it has no time, or between two
 *  times of the day, in minutes after midnight on the clock. Lane and lanes
 *  place records at the same time side by side. */
export interface Placed {
  record: RecordDTO
  allDay: boolean
  start: number
  end: number
  /** Whether it began on an earlier day, or goes on to a later one. */
  continued: boolean
  continues: boolean
  lane: number
  lanes: number
}

/** The minutes after midnight on the organization's clock at a moment. */
function clock(at: number): number {
  const local = nowIn(orgZone.value, new Date(at))
  return Number(local.slice(11, 13)) * 60 + Number(local.slice(14, 16))
}

/**
 * Where each record sits on each day shown. A date field gives all-day
 * records, lasting to their end date if there is one. A date and time
 * gives a piece on each day it touches, ending at its end, or an hour on,
 * or midnight. Records at overlapping times on a day share it side by side.
 */
export function place(records: RecordDTO[], days: string[], field: string, endField: string | undefined, timed: boolean): Map<string, Placed[]> {
  const byDay = new Map<string, Placed[]>(days.map((d) => [d, []]))
  for (const record of records) {
    const begin = record.data[field]
    if (typeof begin !== 'string' || !begin) continue
    const finish = endField ? record.data[endField] : undefined
    if (!timed) {
      const first = begin.slice(0, 10)
      const last = typeof finish === 'string' && finish.slice(0, 10) >= first ? finish.slice(0, 10) : first
      for (const day of days) {
        if (day >= first && day <= last) {
          byDay.get(day)!.push({ record, allDay: true, start: 0, end: MINUTES_IN_DAY, continued: day > first, continues: day < last, lane: 0, lanes: 1 })
        }
      }
      continue
    }
    const startsAt = Date.parse(begin)
    if (Number.isNaN(startsAt)) continue
    let endsAt = typeof finish === 'string' ? Date.parse(finish) : NaN
    if (Number.isNaN(endsAt) || endsAt <= startsAt) endsAt = startsAt + DEFAULT_MINUTES * 60_000
    for (const day of days) {
      const dayStart = Date.parse(dayStarts(day))
      const dayEnd = Date.parse(dayStarts(addDays(day, 1)))
      if (endsAt <= dayStart || startsAt >= dayEnd) continue
      const continued = startsAt < dayStart
      const continues = endsAt > dayEnd
      const start = continued ? 0 : clock(startsAt)
      const end = continues || endsAt === dayEnd ? MINUTES_IN_DAY : Math.max(clock(endsAt), start + 15)
      byDay.get(day)!.push({ record, allDay: false, start, end, continued, continues, lane: 0, lanes: 1 })
    }
  }
  for (const pieces of byDay.values()) sideBySide(pieces.filter((p) => !p.allDay))
  for (const [day, pieces] of byDay) byDay.set(day, pieces.sort((a, b) => Number(b.allDay) - Number(a.allDay) || a.start - b.start || a.end - b.end))
  return byDay
}

/** Gives overlapping pieces lanes: each takes the first lane free when it
 *  starts, and every piece in a run of overlaps shares its width equally. */
export function sideBySide(pieces: Placed[]) {
  const sorted = [...pieces].sort((a, b) => a.start - b.start || b.end - a.end)
  let run: Placed[] = []
  let runEnd = -1
  const close = () => {
    const lanes = Math.max(1, ...run.map((p) => p.lane + 1))
    for (const p of run) p.lanes = lanes
    run = []
  }
  for (const piece of sorted) {
    if (piece.start >= runEnd) {
      close()
      runEnd = -1
    }
    const taken = new Set(run.filter((p) => p.end > piece.start).map((p) => p.lane))
    let lane = 0
    while (taken.has(lane)) lane++
    piece.lane = lane
    run.push(piece)
    runEnd = Math.max(runEnd, piece.end)
  }
  close()
}
