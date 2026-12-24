import type { JobSchedule, RepeatUnit } from './types'

/** What the schedule control holds: every so many units, from a start. */
export interface Repeat { count: number; unit: RepeatUnit; start: string }

/** The date and time it is now in a zone, as a date-and-time box takes it. */
export function nowIn(zone: string, now = new Date()): string {
  const parts = Object.fromEntries(new Intl.DateTimeFormat('en-US', {
    timeZone: zone, year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
  }).formatToParts(now).map((p) => [p.type, p.value]))
  return `${parts.year}-${parts.month}-${parts.day}T${parts.hour}:${parts.minute}`
}

/** The day of the week of a start: 0 for Sunday through 6 for Saturday. */
export const weekdayOf = (start: string) => new Date(`${start.slice(0, 10)}T00:00Z`).getUTCDay()

/** Any schedule as the control shows it. One that isn't tied to a time
 *  starts now. */
export function asRepeat(s: JobSchedule, now: string): Repeat {
  if (s.kind === 'repeat') return { count: s.count!, unit: s.unit!, start: s.start! }
  if (s.kind === 'interval') {
    const minutes = Math.max(1, Math.round((s.seconds ?? 0) / 60))
    if (minutes % 1440 === 0) return { count: minutes / 1440, unit: 'days', start: now }
    return minutes % 60 === 0 ? { count: minutes / 60, unit: 'hours', start: now } : { count: minutes, unit: 'minutes', start: now }
  }
  const day = new Date(`${now.slice(0, 10)}T00:00Z`)
  if (s.kind === 'weekly') day.setUTCDate(day.getUTCDate() + (((s.weekday ?? 0) - day.getUTCDay() + 7) % 7))
  return { count: s.kind === 'weekly' ? 7 : 1, unit: 'days', start: `${day.toISOString().slice(0, 10)}T${s.at}` }
}
