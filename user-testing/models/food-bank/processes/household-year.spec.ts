// Food bank process 4: a household's year at the pantry. They pre-register
// online; intake registers them and keeps the PDF of their pre-registration
// in the household's files as eligibility paperwork. Volunteers record
// their visits, one twice by mistake, which the admin deletes. The
// household's own numbers (visits and pounds this year, last visit) are
// roll-ups, so they must follow every visit and the deletion, and leave out
// last year's visit.
//
// Varies each run: the household, how many visits this year and their
// pounds, and which visit is entered twice.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { isoDate, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { entry, openEntries } from '../../../lib/ui/entries.ts'
import { entryPdf, hasFile, openEntry, recordFiles, savePdfTo } from '../../../lib/ui/pdf.ts'
import { related, shown } from '../../../lib/ui/records.ts'
import { cell, figure, openView } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { INTAKE, VOLUNTEER, aHousehold, giveFood, poundsFor, preRegister, registerHousehold } from '../work.ts'

const DAY = 86_400_000

test('a household’s year at the pantry', async ({ page, browser, baseURL, rand }) => {
  test.setTimeout(10 * 60_000)
  const h = aHousehold(rand)
  const today = new Date()
  const jan1 = new Date(Date.UTC(today.getUTCFullYear(), 0, 1))
  const daysIn = Math.floor((today.getTime() - jan1.getTime()) / DAY)
  // Visits this year, oldest first, each on a day of its own: a second row
  // for a day is how the visit entered twice is told.
  const days = rand.some(Array.from({ length: daysIn + 1 }, (_, i) => i), Math.min(2, daysIn + 1), 4)
  const thisYear = days.map((day) => new Date(jan1.getTime() + day * DAY))
    .sort((a, b) => a.getTime() - b.getTime())
    .map((date) => ({ date, pounds: poundsFor(rand, h) }))
  const lastYear = { date: new Date(Date.UTC(today.getUTCFullYear() - 1, 11, rand.int(1, 28))), pounds: poundsFor(rand, h) }
  const twice = rand.int(0, thisYear.length - 1)
  test.info().annotations.push({ type: 'varies', description: `${thisYear.length} visits this year; visit ${twice + 1} entered twice` })

  async function householdShows(id: string, visits: { date: Date; pounds: number }[]) {
    const last = [...visits, lastYear].map((v) => isoDate(v.date)).sort().at(-1)
    await expect(async () => {
      await open(page, `/o/household/${id}`)
      expect(figure(await shown(page, 'Visits this year')), 'Visits this year').toBe(visits.length)
      expect(figure(await shown(page, 'Pounds this year')), 'Pounds this year').toBe(visits.reduce((s, v) => s + v.pounds, 0))
      expect(await shown(page, 'Last visit'), 'Last visit').toBe(last)
    }).toPass({ timeout: 15_000 })
  }

  await test.step('they pre-register at /f/register', () => preRegister(browser, baseURL, rand, h))

  let id = ''
  await test.step('intake registers them and files their pre-registration PDF', async () => {
    await signIn(page, INTAKE, PASSWORD)
    id = await registerHousehold(page, h, new Date(today.getTime() - 400 * DAY), true)
    await openEntries(page, 'Household pre-registration')
    await openEntry(entry(page, h.first, h.last).first())
    const pdf = await entryPdf(page)
    expect(pdf.filename).toMatch(/^register-[0-9a-f]{8}\.pdf$/i)
    expect(pdf.pages).toBe(1)
    await savePdfTo(page, 'household', h.full, h.name)
    await open(page, `/o/household/${id}`)
    // The record's file list fills in a moment after its page opens.
    await expect.poll(async () => hasFile(await recordFiles(page), pdf.filename), { message: `${pdf.filename} is in the household's files` }).toBe(true)
    await signOut(page)
  })

  await test.step('volunteers record last December’s visit and this year’s', async () => {
    await signIn(page, VOLUNTEER, PASSWORD)
    await giveFood(page, h, 'Main pantry', lastYear.date, lastYear.pounds, rand.int(8, 20))
    for (const [i, v] of thisYear.entries()) {
      await giveFood(page, h, 'Main pantry', v.date, v.pounds, rand.int(8, 20))
      if (i === twice) await giveFood(page, h, 'Main pantry', v.date, v.pounds, rand.int(8, 20))
    }
    await signOut(page)
  })

  await test.step('intake spots the visit entered twice', async () => {
    await signIn(page, INTAKE, PASSWORD)
    await householdShows(id, [...thisYear, thisYear[twice]])
    await signOut(page)
  })

  await test.step('the admin deletes the extra visit', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, `/o/household/${id}`)
    const rows = (await related(page, 'Distributions')).filter({ hasText: isoDate(thisYear[twice].date) })
    await expect(rows).toHaveCount(2)
    await rows.first().getByRole('link', { name: 'View' }).click()
    await page.waitForURL(/\/o\/distribution\//)
    page.once('dialog', (d) => d.accept())
    await page.getByRole('button', { name: 'Delete', exact: true }).click()
    await page.waitForURL((u) => !u.pathname.startsWith('/o/distribution/'))
    await signOut(page)
  })

  await test.step('intake sees the household’s year add up', async () => {
    await signIn(page, INTAKE, PASSWORD)
    await householdShows(id, thisYear)
    await openView(page, 'Households served this year')
    expect(figure(await cell(page, h.name, 'Visits this year'))).toBe(thisYear.length)
    expect(figure(await cell(page, h.name, 'Pounds this year'))).toBe(thisYear.reduce((s, v) => s + v.pounds, 0))
  })
})
