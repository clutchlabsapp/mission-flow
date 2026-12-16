// The mentoring program's everyday work as its people do it on screen,
// shared by the process tests, the starter data and the generator: mentors
// applying and being cleared, young people referred and enrolled, matches
// made and handed to a specialist, and monthly check-ins.
import type { Browser, Page } from '@playwright/test'
import { type Someone, someone } from '../../lib/people.ts'
import type { Rand } from '../../lib/random.ts'
import { escapeRegex, isoDate } from '../../lib/ui/basics.ts'
import { entry, moveEntry, openEntries } from '../../lib/ui/entries.ts'
import { editRecord, newRecord, sendForm } from '../../lib/ui/records.ts'
import { search } from '../../lib/ui/search.ts'
import { visitor } from '../../lib/ui/visitor.ts'
import { INTERESTS } from './spec.ts'

export const MANAGER = 'nadia@mentor.example.org'
export const DIRECTOR = 'owen@mentor.example.org'
export const RECRUITER = 'tess@mentor.example.org'
export const SPECIALISTS = [
  { name: 'Jamal Reed', email: 'jamal@mentor.example.org' },
  { name: 'Ana Souza', email: 'ana@mentor.example.org' },
] as const

const day = (offset: number, from = new Date()) => new Date(from.getTime() + offset * 86_400_000)

/** Someone with an email address, as every applicant and most guardians have. */
function reachable(rand: Rand, last?: string): Someone {
  const p = someone(rand, last)
  return { ...p, email: p.email || `${p.first}.${p.last}`.normalize('NFKD').replace(/[^A-Za-z.]/g, '').toLowerCase() + '@example.com' }
}

export interface Mentor extends Someone {
  interests: string[]
  availability: string
  references: { name: string; phone: string }[]
}

export function aMentor(rand: Rand): Mentor {
  const p = reachable(rand)
  return {
    ...p, phone: p.phone || rand.faker.phone.number({ style: 'national' }),
    interests: rand.some(INTERESTS, 1, 3),
    availability: rand.pick(['Weekday evenings', 'Saturday mornings', 'Sunday afternoons', 'Tuesday and Thursday after school']),
    references: Array.from({ length: 2 }, () => ({ name: rand.faker.person.fullName(), phone: rand.faker.phone.number({ style: 'national' }) })),
  }
}

export interface Youth {
  first: string; last: string; full: string; grade: number; school: string
  guardian: Someone; interests: string[]; reason: string
}

export function aYouth(rand: Rand, schools: readonly string[]): Youth {
  const g = reachable(rand)
  // Some guardians give only a phone number.
  const guardian = rand.chance(0.2) ? { ...g, email: '' } : g
  const y = someone(rand, g.last)
  return {
    first: y.first, last: y.last, full: `${y.first} ${y.last}`, grade: rand.int(5, 12), school: rand.pick(schools),
    guardian: { ...guardian, phone: guardian.phone || rand.faker.phone.number({ style: 'national' }) },
    interests: rand.some(INTERESTS, 1, 3),
    reason: rand.pick(['Needs a steady adult in their life', 'Struggling with attendance', 'New to the area', 'Recommended by their counselor']),
  }
}

/** A person's name and how to reach them, for the New Person screen. */
function contact(p: Someone) {
  return {
    'First Name': p.first, 'Last Name': p.last,
    ...(p.email ? { Email: p.email } : {}), ...(p.phone ? { Phone: p.phone } : {}),
    ...(p.email || p.phone ? {} : { 'Do Not Contact': true }),
  }
}

/** Adds a person unless search finds them already there. */
async function findOrAddPerson(page: Page, p: Someone, type: string) {
  const rows = await search(page, p.full, 'People')
  if (await rows.filter({ hasText: new RegExp(`^\\s*${escapeRegex(p.full)}(\\s|$)`) }).count()) return
  await newRecord(page, 'person', { ...contact(p), Type: type })
}

/** An adult applies to mentor at /f/mentor on their own device. */
export async function applyOnline(browser: Browser, baseURL: string | undefined, rand: Rand, m: Mentor) {
  const device = await visitor(browser, baseURL, rand)
  await sendForm(await device.newPage(), 'mentor', {
    'First name': m.first, 'Last name': m.last, Email: m.email, Phone: m.phone, 'When are you free?': m.availability,
    'Your interests': m.interests, References: m.references.map((r) => ({ Name: r.name, Phone: r.phone })),
    'I agree to background checks': true,
  })
  await device.close()
}

export const applicationName = (m: Someone) => `${m.full} application`

/** Recruitment turns an application entry into a Person and a Mentor
 *  Application. Returns the application's id. */
export async function takeApplication(page: Page, m: Mentor, applied: Date, fromEntry: boolean): Promise<string> {
  await findOrAddPerson(page, m, 'Volunteer')
  const id = await newRecord(page, 'mentorApplication', {
    Application: applicationName(m), Mentor: { find: m.full, pick: m.full }, Applied: isoDate(applied), Stage: 'Applied',
    Interests: m.interests, Availability: m.availability,
  })
  if (fromEntry) {
    await openEntries(page, 'Mentor application', 'New')
    await moveEntry(entry(page, m.first, m.last).first(), 'Applied')
  }
  return id
}

export type CheckResult = 'Clear' | 'Failed'
export const CHECKS = ['Criminal', 'Driving', 'References'] as const

/** Recruitment logs the interview and asks for the three checks. Returns
 *  the checks' ids, in the order of CHECKS. */
export async function interviewAndRequestChecks(page: Page, appId: string, m: Someone, on: Date): Promise<string[]> {
  await editRecord(page, 'mentorApplication', appId, { Stage: 'Interviewed', 'Interviewed on': isoDate(on) })
  const ids: string[] = []
  for (const type of CHECKS) {
    ids.push(await newRecord(page, 'backgroundCheck', {
      Check: `${type} check – ${m.full}`, Application: { find: m.full, pick: applicationName(m) }, 'Check type': type,
      Requested: isoDate(on), Result: 'Pending',
    }))
  }
  await editRecord(page, 'mentorApplication', appId, { Stage: 'Background check' })
  return ids
}

/** Records a check's result; a clear check lasts two years. */
export async function recordCheck(page: Page, checkId: string, result: CheckResult, on: Date, expires = day(730, on)) {
  await editRecord(page, 'backgroundCheck', checkId, result === 'Clear'
    ? { Result: 'Clear', 'Cleared on': isoDate(on), Expires: isoDate(expires) }
    : { Result: 'Failed' })
}

export async function decline(page: Page, appId: string) {
  await editRecord(page, 'mentorApplication', appId, { Stage: 'Declined' })
}

/** After training, recruitment approves the mentor, cleared until their
 *  first check expires. */
export async function approve(page: Page, appId: string, trained: Date, clearedUntil: Date) {
  await editRecord(page, 'mentorApplication', appId, { Stage: 'Trained', 'Trained on': isoDate(trained) })
  await editRecord(page, 'mentorApplication', appId, { Stage: 'Approved', 'Cleared until': isoDate(clearedUntil) })
}

/** A mentor applies, is interviewed, checked, trained and approved, all on
 *  `start` and the days after. Returns the application's id. */
export async function clearMentor(page: Page, m: Mentor, start: Date, clearedUntil = day(700, start)): Promise<string> {
  const appId = await takeApplication(page, m, start, false)
  const checks = await interviewAndRequestChecks(page, appId, m, day(3, start))
  for (const id of checks) await recordCheck(page, id, 'Clear', day(10, start), clearedUntil)
  await approve(page, appId, day(14, start), clearedUntil)
  return appId
}

/** A parent or counselor refers a young person at /f/refer. */
export async function referOnline(browser: Browser, baseURL: string | undefined, rand: Rand, y: Youth) {
  const device = await visitor(browser, baseURL, rand)
  await sendForm(await device.newPage(), 'refer', {
    "Young person's first name": y.first, "Young person's last name": y.last, Grade: y.grade,
    School: { find: y.school.slice(0, 6), pick: y.school },
    "Guardian's first name": y.guardian.first, "Guardian's last name": y.guardian.last,
    ...(y.guardian.email ? { "Guardian's email": y.guardian.email } : {}), "Guardian's phone": y.guardian.phone,
    'Why are you referring them?': y.reason,
  })
  await device.close()
}

/** The program manager enrolls a referred young person: the youth and the
 *  guardian as People, and a Youth Profile waiting for a match. */
export async function enrollYouth(page: Page, y: Youth, enrolled: Date, fromEntry: boolean): Promise<string> {
  await findOrAddPerson(page, y.guardian, 'Other')
  await findOrAddPerson(page, { first: y.first, last: y.last, full: y.full, email: '', phone: y.guardian.phone }, 'Program Participant')
  const id = await newRecord(page, 'youthProfile', {
    'Youth name': y.full, 'Young person': { find: y.full, pick: y.full }, Guardian: { find: y.guardian.full, pick: y.guardian.full },
    School: { find: y.school, pick: y.school }, Grade: y.grade, 'Referred by': fromEntry ? 'School counselor' : 'Parent',
    Interests: y.interests, Enrolled: isoDate(enrolled), Status: 'Waiting',
  })
  if (fromEntry) {
    await openEntries(page, 'Youth referral', 'New')
    await moveEntry(entry(page, y.first, y.last).first(), 'Enrolled')
  }
  return id
}

export const matchName = (m: Someone, y: Pick<Youth, 'first' | 'last'>) => `${m.full} & ${y.first} ${y.last[0]}.`

/** The program manager pairs a youth with an approved mentor and marks the
 *  youth matched. Returns the match's id. */
export async function makeMatch(page: Page, y: Youth, youthId: string, m: Someone, start: Date): Promise<string> {
  const id = await newRecord(page, 'match', {
    Match: matchName(m, y), Youth: { find: y.full, pick: y.full }, 'Mentor application': { find: m.full, pick: applicationName(m) },
    Mentor: { find: m.full, pick: m.full }, 'Start date': isoDate(start), Status: 'Active',
  })
  await editRecord(page, 'youthProfile', youthId, { Status: 'Matched' })
  return id
}

/** Only an admin can give a record a new owner, so the program's admin
 *  hands the match to its specialist and sets them a task for the first
 *  check-in (Mission Flow has no other way to assign either). */
export async function handOver(page: Page, matchId: string, match: string, specialist: string, due: Date) {
  await editRecord(page, 'match', matchId, { Owner: specialist })
  await newRecord(page, 'task', {
    Owner: specialist, Subject: `First check-in: ${match}`, Status: 'Open', 'Due Date': isoDate(due),
  })
}

export interface CheckIn { date: Date; spokeWith: 'Mentor' | 'Youth' | 'Guardian'; meetings: number; hours: number; concern?: string }

/** A specialist logs a call with a match and notes the date on the match. */
export async function checkIn(page: Page, matchId: string, match: string, c: CheckIn): Promise<string> {
  const id = await newRecord(page, 'matchCheckIn', {
    'Check-in': `${match} ${isoDate(c.date)}`, Match: { find: match.slice(0, 12), pick: match }, Date: isoDate(c.date),
    'Spoke with': c.spokeWith, 'Meetings this month': c.meetings, Hours: c.hours,
    ...(c.concern ? { 'Safety concern': true, Notes: c.concern } : {}),
  })
  await editRecord(page, 'match', matchId, { 'Last check-in': isoDate(c.date) })
  return id
}

/** A mentor sends their monthly report at /f/mentor-report. */
export async function reportOnline(browser: Browser, baseURL: string | undefined, rand: Rand, match: string, c: CheckIn) {
  const device = await visitor(browser, baseURL, rand)
  await sendForm(await device.newPage(), 'mentor-report', {
    'Your match': { find: match.slice(0, 8), pick: match }, 'Meetings this month': c.meetings, 'Hours together': c.hours,
    'Any concerns?': c.concern ? 'Yes' : 'No', ...(c.concern ? { 'Tell us about it': c.concern } : {}),
  })
  await device.close()
}

export type Timepoint = 'Start' | '6 months' | '12 months'
export interface Scores { selfEsteem: number; school: number; trustedAdult: number }

/** A specialist enters a youth's outcome survey, scored 1 to 5. */
export async function recordSurvey(page: Page, match: string, timepoint: Timepoint, s: Scores) {
  await newRecord(page, 'outcomeSurvey', {
    Survey: `${match} – ${timepoint}`, Match: { find: match.slice(0, 12), pick: match }, Timepoint: timepoint,
    'Self-esteem': s.selfEsteem, 'School engagement': s.school, 'Trusted adult': s.trustedAdult,
  })
}

export const CLOSE_REASONS = ['Moved away', 'Lost contact', 'Mentor withdrew', 'Youth withdrew', 'Completed'] as const

/** The program manager closes a match, with a reason, and the youth's
 *  profile with it. */
export async function closeMatch(page: Page, matchId: string, youthId: string, reason: string) {
  await editRecord(page, 'match', matchId, { Status: 'Closed', 'Close reason': reason })
  await editRecord(page, 'youthProfile', youthId, { Status: 'Closed' })
}

/** After a safety concern, the program manager puts the match on hold and
 *  sets herself a follow-up task. */
export async function holdForConcern(page: Page, matchId: string, match: string, concern: string, on: Date) {
  await editRecord(page, 'match', matchId, { Status: 'On hold' })
  await newRecord(page, 'task', {
    Subject: `Safety follow-up: ${match}`, Status: 'Open', Priority: 'High', 'Due Date': isoDate(day(2, on)), Notes: concern,
  })
}
