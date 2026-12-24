import { computed, ref } from 'vue'

// Moments are stored in UTC, and typed and shown in the organization's time
// zone wherever the reader is, so 6 pm is 6 pm to everyone.

/** The organization's time zone, which arrives with the install's look. */
export const orgZone = ref('UTC')

/** Takes up a zone, unless this browser doesn't know it. */
export function setZone(name?: string) {
  if (!name) return
  try {
    new Intl.DateTimeFormat('en-US', { timeZone: name })
    orgZone.value = name
  } catch { /* The zone before stays. */ }
}

/** Whether the reader's own clock is in another zone. */
export const elsewhere = computed(() => Intl.DateTimeFormat().resolvedOptions().timeZone !== orgZone.value)

const day = { year: 'numeric', month: 'numeric', day: 'numeric' } as const
const time = { hour: 'numeric', minute: 'numeric', second: 'numeric' } as const
// Kept, as a long table shows thousands and each is slow to make.
const moments = computed(() => new Intl.DateTimeFormat(undefined, { ...day, ...time, timeZone: orgZone.value }))
const days = computed(() => new Intl.DateTimeFormat(undefined, { ...day, timeZone: orgZone.value }))

function shown(format: Intl.DateTimeFormat, value: string | number | Date): string {
  const at = new Date(value)
  return Number.isNaN(at.getTime()) ? String(value) : format.format(at)
}

/** A moment as people read it: its date and time. */
export const showMoment = (value: string | number | Date) => shown(moments.value, value)

/** The day a moment falls on, as people read it. */
export const showDay = (value: string | number | Date) => shown(days.value, value)

/** Whether text is a moment as the server stores one. */
export const isMoment = (text: string) => /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z$/.test(text)

/** The date and time a moment is in a zone, as a date-and-time box takes it. */
export function nowIn(zone: string, now = new Date()): string {
  const parts = Object.fromEntries(new Intl.DateTimeFormat('en-US', {
    timeZone: zone, year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
  }).formatToParts(now).map((p) => [p.type, p.value]))
  return `${parts.year.padStart(4, '0')}-${parts.month}-${parts.day}T${parts.hour}:${parts.minute}`
}

/** What a date-and-time box shows for a value: a stored moment in the
 *  organization's zone, or a date and time with no zone, which is in it. */
export function toBox(value: unknown): string {
  const text = String(value ?? '')
  if (!/T.*(Z|[+-]\d{2}:\d{2})$/.test(text)) return text.replace(' ', 'T').slice(0, 16)
  const at = new Date(text)
  return Number.isNaN(at.getTime()) ? '' : nowIn(orgZone.value, at)
}

/** The moment a date-and-time box means, as the server stores it. A time the
 *  clocks skip in spring is the one an hour later. */
export function fromBox(typed: string): string {
  const wanted = Date.parse(`${typed.slice(0, 16)}Z`)
  if (Number.isNaN(wanted)) return typed
  const wall = (at: number) => Date.parse(`${nowIn(orgZone.value, new Date(at))}Z`)
  // The zone's distance from UTC at a guess, then at the answer that gave,
  // which may be across a clock change.
  const first = wanted - (wall(wanted) - wanted)
  const second = wanted - (wall(first) - first)
  const at = wall(second) === wanted ? second : Math.max(first, second)
  return `${new Date(at).toISOString().slice(0, 19)}Z`
}

/** A date and time from elsewhere, such as a prefill link, as the server
 *  stores it: with no zone it is in the organization's. */
export function asMoment(text: string): string {
  const box = toBox(text.trim())
  if (!box) return text
  if (/^\d{4}-\d{2}-\d{2}$/.test(box)) return fromBox(`${box}T00:00`)
  if (!/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(box)) return text
  return /T.*(Z|[+-]\d{2}:\d{2})$/.test(text.trim()) ? `${new Date(text.trim()).toISOString().slice(0, 19)}Z` : fromBox(box)
}

/** A stored moment as a spreadsheet's cell: in the organization's zone, as it
 *  is shown, and as a file brought back in is read. */
export const momentCell = (value: unknown) =>
  (typeof value === 'string' && isMoment(value) ? `${toBox(value).replace('T', ' ')}:${value.slice(17, 19)}` : value)
