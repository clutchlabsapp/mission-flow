// What the mentoring program's staff enter on their first day, after the
// admin's setup: partner schools, mentors already cleared, young people
// waiting, and two matches already running, one for each specialist. It is
// the same every run, so every process test starts from it.
import type { Page } from '@playwright/test'
import { newRecord } from '../../lib/ui/records.ts'
import { type Mentor, SPECIALISTS, type Youth, clearMentor, enrollYouth, handOver, makeMatch, matchName } from './work.ts'

const day = (offset: number) => new Date(Date.now() + offset * 86_400_000)
const person = (first: string, last: string, email: string, phone = '555-0100') => ({ first, last, full: `${first} ${last}`, email, phone })

export const SCHOOLS = ['Lincoln Middle School', 'Roosevelt High School', 'Garfield Elementary', 'Eastside Academy'] as const

/** Cleared mentors. Kai's checks ran out last month, after approval. */
export const MENTORS: (Mentor & { clearedUntil: number })[] = [
  { ...person('Rosa', 'Delgado', 'rosa.delgado@example.net'), interests: ['Art', 'Cooking'], availability: 'Saturday mornings', references: [], clearedUntil: 600 },
  { ...person('Ben', 'Okafor', 'ben.okafor@example.net'), interests: ['Sports', 'Science'], availability: 'Weekday evenings', references: [], clearedUntil: 500 },
  { ...person('Hannah', "O'Brien", 'hannah.obrien@example.net'), interests: ['Reading', 'Music'], availability: 'Sunday afternoons', references: [], clearedUntil: 650 },
  { ...person('Wei', 'Zhang', 'wei.zhang@example.net'), interests: ['Gaming', 'Science'], availability: 'Weekday evenings', references: [], clearedUntil: 400 },
  { ...person('Kai', 'Nakamura', 'kai.nakamura@example.net'), interests: ['Outdoors', 'Sports'], availability: 'Saturday mornings', references: [], clearedUntil: -30 },
]

/** Young people enrolled; the last two are already matched. */
export const YOUTH: (Youth & { enrolledDaysAgo: number })[] = [
  { ...person('Malik', 'Johnson', ''), grade: 7, school: SCHOOLS[0], guardian: person('Denise', 'Johnson', 'denise.j@example.com'), interests: ['Sports', 'Gaming'], reason: 'Needs a steady adult in their life', enrolledDaysAgo: 140 },
  { ...person('Sofía', 'Ramírez', ''), grade: 9, school: SCHOOLS[1], guardian: person('Lucía', 'Ramírez', ''), interests: ['Art', 'Music'], reason: 'New to the area', enrolledDaysAgo: 110 },
  { ...person('Tyler', 'Nguyen', ''), grade: 6, school: SCHOOLS[2], guardian: person('Mai', 'Nguyen', 'mai.nguyen@example.com'), interests: ['Science', 'Reading'], reason: 'Recommended by their counselor', enrolledDaysAgo: 90 },
  { ...person('Aaliyah', 'Brooks-Hall', ''), grade: 10, school: SCHOOLS[3], guardian: person('Monique', 'Brooks-Hall', 'monique.bh@example.com'), interests: ['Cooking', 'Art'], reason: 'Struggling with attendance', enrolledDaysAgo: 60 },
  { ...person('Diego', 'Morales', ''), grade: 8, school: SCHOOLS[0], guardian: person('Carmen', 'Morales', 'carmen.m@example.com'), interests: ['Outdoors', 'Sports'], reason: 'Needs a steady adult in their life', enrolledDaysAgo: 45 },
  { ...person('Grace', 'Liu', ''), grade: 11, school: SCHOOLS[1], guardian: person('Henry', 'Liu', 'henry.liu@example.com'), interests: ['Music', 'Reading'], reason: 'New to the area', enrolledDaysAgo: 230 },
]

/** The two matches already running: Grace with Hannah (Jamal's), Diego with
 *  Ben (Ana's). */
export const MATCHES = [
  { youth: 5, mentor: 2, startedDaysAgo: 200, specialist: SPECIALISTS[0].name },
  { youth: 4, mentor: 1, startedDaysAgo: 25, specialist: SPECIALISTS[1].name },
] as const

export async function addSchools(page: Page) {
  for (const name of SCHOOLS) await newRecord(page, 'group', { Name: name, Type: 'School' })
}

/** The recruitment coordinator enters the mentors cleared before Mission
 *  Flow, from the paper files. Returns their applications' ids. */
export async function addMentors(page: Page): Promise<string[]> {
  const ids: string[] = []
  for (const m of MENTORS) ids.push(await clearMentor(page, m, day(-720 + m.clearedUntil), day(m.clearedUntil)))
  return ids
}

/** The program manager enrolls the waiting youth and makes the running
 *  matches. Returns the matches' ids. */
export async function addYouthAndMatches(page: Page): Promise<string[]> {
  const youthIds: string[] = []
  for (const y of YOUTH) youthIds.push(await enrollYouth(page, y, day(-y.enrolledDaysAgo), false))
  const ids: string[] = []
  for (const m of MATCHES) ids.push(await makeMatch(page, YOUTH[m.youth], youthIds[m.youth], MENTORS[m.mentor], day(-m.startedDaysAgo)))
  return ids
}

/** The admin hands each running match to its specialist. */
export async function handOverMatches(page: Page, ids: string[]) {
  for (const [i, m] of MATCHES.entries()) {
    await handOver(page, ids[i], matchName(MENTORS[m.mentor], YOUTH[m.youth]), m.specialist, day(7))
  }
}
