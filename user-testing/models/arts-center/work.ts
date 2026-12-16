// The arts center's everyday pieces of work, each done through the screens
// by whoever does it there. The generator plans who does what each week
// and records what should come of it in its ledger; these do the clicking.
import type { Page } from '@playwright/test'
import type { Ledger } from '../../lib/generate.ts'
import type { Someone } from '../../lib/people.ts'
import type { Rand } from '../../lib/random.ts'
import { isoDate } from '../../lib/ui/basics.ts'
import { entry, moveEntry, openEntries } from '../../lib/ui/entries.ts'
import { editRecord, newRecord, sendForm } from '../../lib/ui/records.ts'
import { PLANS } from './starter.ts'

export type Plan = (typeof PLANS)[number]

export const monthsAfter = (d: Date, n: number) => new Date(d.getFullYear(), d.getMonth() + n, d.getDate())

/** Dues as the Join form works them out: families pay per person. */
export const dues = (plan: string, household: number) =>
  plan === 'Patron' ? 250 : plan === 'Family' ? 120 + 15 * household : 60

/** Swaps two letters, as a hurried typist does. */
function typo(word: string): string {
  if (word.length < 4) return word + word.at(-1)
  const i = Math.floor(word.length / 2)
  return word.slice(0, i - 1) + word[i] + word[i - 1] + word.slice(i + 1)
}

/** Adds a person and returns their name as Mission Flow shows it. With
 *  `slip`, the last name is mistyped, saved, then fixed. */
export async function addPerson(page: Page, p: Someone, type: string, extra: Record<string, unknown> = {}, slip = false): Promise<string> {
  const values = {
    'First Name': p.first, 'Last Name': slip ? typo(p.last) : p.last,
    ...(p.email ? { Email: p.email } : {}), ...(p.phone ? { Phone: p.phone } : {}), Type: type, ...extra,
  }
  const id = await newRecord(page, 'person', values as never)
  if (slip) await editRecord(page, 'person', id, { 'Last Name': p.last })
  return page.getByRole('heading', { level: 1 }).innerText()
}

/** A family or single adult who joins, at the desk or online. */
export interface Joiner {
  adult: Someone
  kids: (Someone & { age: number })[]
  plan: Plan
  start: Date
  status: 'Active' | 'Lapsed'
  autoRenew: boolean
  method: string
  slip: boolean
}

export const memberName = (j: Joiner) => (j.plan.name === 'Family' ? `${j.adult.last} family` : j.adult.full)

/** What a joiner adds to the reports. */
export function countJoiner(ledger: Ledger, j: Joiner) {
  ledger.add('members')
  ledger.add(`members:${j.plan.name}:${j.status}`)
  ledger.add('revenue:Dues', dues(j.plan.name, j.kids.length))
  ledger.add('revenue:Dues:count')
}

/** A visitor joins online at /f/join. */
export async function joinOnline(page: Page, j: Joiner) {
  await sendForm(page, 'join', {
    'First name': j.adult.first, 'Last name': j.adult.last, Email: j.adult.email, Phone: j.adult.phone,
    Plan: j.plan.name, ...(j.kids.length ? { 'Household members': j.kids.map((k) => ({ Name: k.full, Age: k.age })) } : {}),
    'Renew automatically each year': j.autoRenew,
  })
}

/** Front desk adds the household, its people, the membership and its dues.
 *  `online` also moves their Join entry along. */
export async function signUpMember(page: Page, j: Joiner, online: boolean) {
  if (online) {
    await openEntries(page, 'Join or renew')
    await entry(page, j.adult.first, j.adult.last).first().getByRole('button', { name: 'View' }).click()
  }
  let household: Record<string, unknown> = {}
  if (j.plan.name === 'Family') {
    const name = `${j.adult.last} household`
    await newRecord(page, 'group', { Name: name, Type: 'Family' })
    household = { 'Primary Group': { find: name } }
  }
  const adult = await addPerson(page, j.adult, 'Supporter', household, j.slip)
  for (const kid of j.kids) await addPerson(page, { ...kid, email: '' }, 'Program Participant', household)
  const end = monthsAfter(j.start, j.plan.months)
  await newRecord(page, 'member', {
    'Member name': memberName(j), Person: { find: j.adult.last, pick: adult }, Plan: { find: j.plan.name },
    'Start date': isoDate(j.start), 'End date': isoDate(end), Status: j.status, 'Auto-renew': j.autoRenew,
  })
  await newRecord(page, 'transaction', {
    Direction: 'Incoming', Amount: dues(j.plan.name, j.kids.length), Stage: 'Received', Date: isoDate(j.start),
    Method: j.method, Person: { find: j.adult.last, pick: adult }, 'Revenue source': 'Dues',
  })
  if (online) {
    await openEntries(page, 'Join or renew')
    await moveEntry(entry(page, j.adult.first, j.adult.last).first(), 'Member created')
  }
}

/** Someone who signs up for a class online. */
export interface Registration {
  student: Someone & { age: number }
  course: string
  fee: number
  member: boolean
  /** Decided when the week is planned, from the places left. */
  status: 'Enrolled' | 'Waitlist'
  /** Sent the form twice; the front desk closes the second one. */
  twice: boolean
  date: Date
}

export const paidFor = (r: Registration) => Math.round(r.fee * (r.member ? 90 : 100)) / 100

export function countRegistration(ledger: Ledger, r: Registration) {
  ledger.add(`${r.status === 'Enrolled' ? 'enrolled' : 'waitlist'}:${r.course}`)
  if (r.status === 'Enrolled') {
    ledger.add('revenue:Class fees', paidFor(r))
    ledger.add('revenue:Class fees:count')
  }
}

export async function registerOnline(page: Page, r: Registration) {
  await sendForm(page, 'classes', {
    "Student's first name": r.student.first, "Student's last name": r.student.last, "Student's age": r.student.age,
    'Email for updates': r.student.email, Class: { find: r.course.slice(0, 8), pick: r.course }, 'I am a member': r.member,
  })
}

/** Front desk turns a class registration into a person, an enrollment and
 *  (when there is a place) a payment. Returns the enrollment's id. */
export async function enroll(page: Page, r: Registration): Promise<string> {
  await openEntries(page, 'Class registration')
  const rows = entry(page, r.student.first, r.student.last)
  await rows.first().getByRole('button', { name: 'View' }).click()
  const student = await addPerson(page, r.student, 'Program Participant')
  const enrolled = r.status === 'Enrolled'
  const id = await newRecord(page, 'enrollment', {
    Enrollment: `${student} – ${r.course}`, Course: { find: r.course.slice(0, 8), pick: r.course },
    Student: { find: r.student.last, pick: student }, Status: r.status,
    ...(enrolled ? { 'Discount applied': r.member ? 10 : 0, 'Paid amount': paidFor(r) } : {}),
  })
  if (enrolled) {
    await newRecord(page, 'transaction', {
      Direction: 'Incoming', Amount: paidFor(r), Stage: 'Received', Date: isoDate(r.date), Method: 'Card',
      Person: { find: r.student.last, pick: student }, 'Revenue source': 'Class fees',
    })
  }
  await openEntries(page, 'Class registration')
  await moveEntry(rows.first(), enrolled ? 'Enrolled' : 'Waitlisted')
  if (r.twice) await moveEntry(rows.first(), 'Done')
  return id
}

/** Every transaction needs a person or group, so tickets sold to people
 *  who give no name go under one group. */
export const DOOR = 'Door sales'

export async function addDoorSales(page: Page) {
  await newRecord(page, 'group', { Name: DOOR, Type: 'Other', Notes: 'Tickets sold at the door to people who give no name.' })
}

/** Tickets sold at the door for an exhibition opening or performance. */
export async function sellTickets(page: Page, amount: number, date: Date, method: string) {
  await newRecord(page, 'transaction', {
    Direction: 'Incoming', Amount: amount, Stage: 'Received', Date: isoDate(date), Method: method,
    Group: { find: DOOR }, 'Revenue source': 'Tickets',
  })
}

/** A gift from a donor, entered by development. */
export async function addGift(page: Page, donor: Someone, amount: number, date: Date, method: string) {
  const name = await addPerson(page, donor, 'Supporter')
  await newRecord(page, 'transaction', {
    Direction: 'Incoming', Amount: amount, Stage: 'Received', Date: isoDate(date), Method: method,
    Person: { find: donor.last, pick: name }, 'Revenue source': 'Gifts',
  })
}

/** A call logged against someone already in Mission Flow. */
export async function logCall(page: Page, who: string, find: string, subject: string, date: Date) {
  await newRecord(page, 'interaction', { Subject: subject, Type: 'Call', Date: isoDate(date), Person: { find, pick: who } })
}

export interface GrantPlan {
  name: string
  funder: string
  asked: number
  stages: ('Applied' | 'Awarded' | 'Declined')[]
  awarded: number
  reportIn: number
}

/** Development adds a funder and a grant, then moves it through its stages. */
export async function trackGrant(page: Page, g: GrantPlan, rand: Rand) {
  await newRecord(page, 'group', { Name: g.funder, Type: 'Foundation' })
  const id = await newRecord(page, 'grant', {
    'Grant name': g.name, Funder: { find: g.funder }, Stage: 'Prospect', 'Amount asked': g.asked,
    'Application deadline': isoDate(new Date(Date.now() + rand.int(5, 60) * 86_400_000)),
  })
  for (const stage of g.stages) {
    await editRecord(page, 'grant', id, {
      Stage: stage,
      ...(stage === 'Awarded'
        ? { 'Amount awarded': g.awarded, 'Report due': isoDate(new Date(Date.now() + g.reportIn * 86_400_000)) }
        : {}),
    })
  }
  if (g.stages.at(-1) === 'Awarded') {
    await newRecord(page, 'transaction', {
      Direction: 'Incoming', Amount: g.awarded, Stage: 'Received', Date: isoDate(new Date()), Method: 'Bank Transfer',
      Group: { find: g.funder }, 'Revenue source': 'Grants',
    })
  }
}

export function countGrant(ledger: Ledger, g: GrantPlan) {
  const stage = g.stages.at(-1) ?? 'Prospect'
  ledger.add(`grants:${stage}`)
  if (stage === 'Awarded') {
    ledger.add('revenue:Grants', g.awarded)
    ledger.add('revenue:Grants:count')
  }
}
