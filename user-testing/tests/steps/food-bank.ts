// Pieces of work only the food bank does, from models/food-bank/work.ts.
import type { DataTable } from 'playwright-bdd'
import { Given, Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { create } from '../../lib/records.ts'
import { isoDate } from '../../lib/ui/basics.ts'
import { shown } from '../../lib/ui/records.ts'
import { openFromSearch } from '../../lib/ui/search.ts'
import { figure } from '../../lib/ui/views.ts'
import { addShifts, addSites } from '../../models/food-bank/starter.ts'
import { signUp, takeSignupEntry, volunteerOnline } from '../../models/food-bank/work.ts'

Given('I enter the partner agencies and the sites', ({ page }) => addSites(page))

Given('I enter the next two weeks of shifts', ({ page }) => addShifts(page))

/** Finds the household by name for each visit, as a volunteer does when
 *  someone comes in, then records what they took home. */
When('I give the {string} food on every one of these visits:', async ({ page, notes, model }, said: string, table: DataTable) => {
  const household = notes.text(said)
  for (const { Visit, Date: date, ...rest } of notes.rows(table)) {
    await openFromSearch(page, household, 'Households', household)
    await create({ page, notes, model }, 'Distribution', { Visit: `${household}, ${Visit}`, 'Visit date': date, Household: household, ...rest })
    notes.keep('visitDates', `${notes.has('visitDates') ? notes.text('{visitDates}') : ''} ${date}`)
  }
})

/** Early in the year some of the visits fall in last year. */
Then("the household's {string} counts the visits I recorded for this year", async ({ page, notes }, field: string) => {
  const year = isoDate(new Date()).slice(0, 4)
  const visits = notes.text('{visitDates}').trim().split(' ').filter((date) => date.startsWith(year)).length
  expect(figure(await shown(page, field))).toBe(visits)
})

When('I fill in the "Volunteer sign-up" form as every one of these visitors:', async ({ browser, baseURL, rand, notes }, table: DataTable) => {
  const people = notes.peopleIn(table, 'Volunteer')
  for (const [i, row] of notes.rows(table).entries()) {
    await volunteerOnline(browser, baseURL, rand, people[i], { name: row.Shift, hours: 0 }, row['First time'] === 'yes')
  }
})

/** From their entry: the person, if they are new, and their place on the
 *  shift, unless its page shows they have one. */
When('I take every one of these sign-ups from their entry:', async ({ page, notes }, table: DataTable) => {
  const people = notes.peopleIn(table, 'Volunteer')
  for (const [i, { Shift: name, Result }] of notes.rows(table).entries()) {
    const id = await takeSignupEntry(page, people[i], { name, hours: 0 })
    expect(id ? 'added' : 'already on it', `${people[i].full}, ${name}`).toBe(Result)
    if (id) notes.remember('Shift Signup', `${people[i].full} – ${name}`, id)
  }
})

When('I add {someone} to the shift {string}', async ({ page, notes }, who: string, said: string) => {
  const name = notes.text(said)
  const id = await signUp(page, notes.person(who), { name, hours: 0 })
  expect(id, 'they were not on it yet').toBeTruthy()
  notes.remember('Shift Signup', `${notes.person(who).full} – ${name}`, id!)
})
