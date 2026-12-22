// Pieces of work only the mentoring program does, from
// models/youth-mentoring/work.ts.
import type { DataTable } from 'playwright-bdd'
import { Given, When } from '../../lib/bdd.ts'
import type { Notes } from '../../lib/notes.ts'
import { openRecord } from '../../lib/records.ts'
import { logInAs } from '../../lib/session.ts'
import { SCHOOLS, addMentors, addSchools, addYouthAndMatches, handOverMatches } from '../../models/youth-mentoring/starter.ts'
import { type CheckIn, type Youth, applicationName, checkIn, clearMentor, enrollYouth, handOver, makeMatch, matchName } from '../../models/youth-mentoring/work.ts'

const daysFromNow = (n: number) => new Date(Date.now() + n * 86_400_000)

// ---------- the first day ----------

Given('I enter the partner schools', ({ page }) => addSchools(page))

Given('I enter the mentors cleared before MissionFlow', async ({ page }) => { await addMentors(page) })

Given('I enter the waiting youth and the two matches already running', async ({ page, notes }) => {
  notes.keep('matches', (await addYouthAndMatches(page)).join(' '))
})

Given('I hand the running matches to their specialists', ({ page, notes }) => handOverMatches(page, notes.text('{matches}').split(' ')))

// ---------- people a scenario starts with ----------

/** The young person with a guardian, a school and a grade. */
const asYouth = (notes: Notes, name: string, interests: string[]): Youth => ({
  ...notes.person(name), guardian: notes.newPerson(`${name}Guardian`, { last: notes.person(name).last }),
  grade: notes.rand.int(5, 12), school: notes.rand.pick(SCHOOLS), interests, reason: '',
})

Given('a new youth who likes {string}, {someone}, waiting for {int} days', async ({ page, notes }, interests: string, name: string, days: number) => {
  const youth = asYouth(notes, name, interests.split(', '))
  notes.remember('Youth Profile', youth.full, await enrollYouth(page, youth, daysFromNow(-days), false))
})

/** Applied, checked, trained and approved, by the recruitment coordinator. */
Given('a new mentor, {someone}, cleared for {int} more days', async ({ page, notes, model }, name: string, days: number) => {
  await logInAs({ page, notes, model }, 'the recruitment coordinator')
  const mentor = { ...notes.person(name), interests: ['Music'], availability: 'Weekday evenings', references: [] }
  notes.remember('Mentor Application', applicationName(mentor), await clearMentor(page, mentor, daysFromNow(days - 720), daysFromNow(days)))
})

/** Enrolled and matched by the program manager, and handed to the
 *  specialist by the admin. The scenario calls the match {match}. */
Given(/^a new match of \{(\w+)\} with "([^"]+)", run by (\w+ \w+) for (\d+) days$/, async ({ page, notes, model }, name: string, said: string, specialist: string, days: string) => {
  const started = daysFromNow(-Number(days))
  const mentor = { ...notes.person(name), full: notes.text(said) }
  await logInAs({ page, notes, model }, 'the program manager')
  const youth = asYouth(notes, name, ['Reading'])
  const match = matchName(mentor, youth)
  const id = await makeMatch(page, youth, await enrollYouth(page, youth, started, false), mentor, started)
  await logInAs({ page, notes, model }, 'the admin')
  await handOver(page, id, match, specialist, daysFromNow(7))
  notes.keep('match', match)
  notes.remember('Match', match, id)
})

Given('I note that match as {someone}', ({ notes }, name: string) => notes.keep(name, notes.text('{match}')))

// ---------- check-ins ----------

/** The call, and its date on the match. A safety concern is what was said. */
When('I add a check-in to the match {string}:', async ({ page, notes, model }, said: string, table: DataTable) => {
  const match = notes.text(said)
  const call = notes.values(table)
  await checkIn(page, await openRecord({ page, notes, model }, 'Match', match), match, {
    date: new Date(call.Date), spokeWith: call['Spoke with'] as CheckIn['spokeWith'], meetings: Number(call['Meetings this month']),
    hours: Number(call.Hours), concern: call['Safety concern'],
  })
})
