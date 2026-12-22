// Pieces of work only the arts center does, from models/arts-center/work.ts.
import type { DataTable } from 'playwright-bdd'
import { Given, Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import type { Notes } from '../../lib/notes.ts'
import { create } from '../../lib/records.ts'
import { contact } from '../../lib/people.ts'
import { PLANS, addPlans, addTerm } from '../../models/arts-center/starter.ts'
import { type Registration, enroll, monthsAfter, registerOnline, signUpMember } from '../../models/arts-center/work.ts'

Given('I enter the membership plans', ({ page }) => addPlans(page))

Given('I enter the spring term, its teaching artists and its courses', ({ page }) => addTerm(page))

/** Each person, and a membership that runs for a year from today. */
When('I create a new Member for every one of these people:', async ({ page, notes, model }, table: DataTable) => {
  const desk = { page, notes, model }
  const people = notes.peopleIn(table, 'Person')
  for (const [i, { Plan }] of notes.rows(table).entries()) {
    const p = people[i]
    await create(desk, 'Person', { ...contact(p), Type: 'Supporter' })
    await create(desk, 'Member', {
      'Member name': p.full, Person: p.full, Plan, Status: 'Active',
      'Start date': notes.value('today'), 'End date': notes.value('in 12 months'),
    })
  }
})

/** Each student, added first when they are new, and their enrollment. */
When('I add every one of these students to the Course {string}:', async ({ page, notes, model }, course: string, table: DataTable) => {
  const desk = { page, notes, model }
  const title = notes.text(course)
  const people = notes.peopleIn(table, 'Student')
  for (const [i, { Student, ...rest }] of notes.rows(table).entries()) {
    if (!notes.idOf('Person', Student)) await create(desk, 'Person', { ...contact(people[i]), Type: 'Program Participant' })
    await create(desk, 'Enrollment', { Enrollment: `${Student} – ${title}`, Course: title, Student, ...rest })
  }
})

const registrations = (table: DataTable, notes: Notes): Registration[] => {
  const people = notes.peopleIn(table, 'Student')
  return notes.rows(table).map((row, i) => ({
    student: { ...people[i], age: Number(row.Age) }, course: row.Class, fee: Number(row.Fee), member: row.Member === 'yes',
    status: row.Status === 'Waitlist' ? 'Waitlist' : 'Enrolled', twice: false, date: new Date(),
  }))
}

When('I fill in the "Class registration" form as every one of these visitors:', async ({ asVisitor, notes }, table: DataTable) => {
  for (const r of registrations(table, notes)) await asVisitor((tab) => registerOnline(tab, r))
})

/** From their entry: the person, the enrollment, the fee if they have a
 *  place, and the entry's new status. */
When('I enroll every one of these students from their entry:', async ({ page, notes }, table: DataTable) => {
  for (const r of registrations(table, notes)) notes.remember('Enrollment', `${r.student.full} – ${r.course}`, await enroll(page, r))
})

When('I create a new Family membership from the "Join or renew" entry from {someone}, with {someone} and {someone}', async ({ page, notes }, parent: string, ...kids: string[]) => {
  await signUpMember(page, {
    adult: notes.person(parent), kids: kids.map((kid) => ({ ...notes.person(kid), age: 10 })), plan: PLANS.find((p) => p.name === 'Family')!,
    start: monthsAfter(new Date(), 0), status: 'Active', autoRenew: true, method: 'Card', slip: false,
  }, true)
})

/** The front desk's home page has a form that sells a membership. */
Then('the home page says {string}', async ({ page, notes }, text: string) => {
  await expect(page.getByRole('status').filter({ hasText: notes.text(text) })).toBeVisible()
})
