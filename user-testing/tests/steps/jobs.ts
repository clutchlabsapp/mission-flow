// Scheduled jobs, and the time zone they and "today" follow.
import type { CDPSession, Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { createView } from '../../lib/admin/reports.ts'
import { Given, Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { fieldBlock, landed, open, settled } from '../../lib/ui/basics.ts'

const PAGE = '/admin/jobs'

const job = (page: Page, name: string) => page.locator('tbody tr').filter({ hasText: name }).first()
/** A job's columns after its name. */
const COLUMN = { schedule: 1, lastRun: 2, state: 3 }
const cell = (page: Page, name: string, column: keyof typeof COLUMN) => job(page, name).locator('td').nth(COLUMN[column])

Then('the jobs include every one of these, and none has failed:', async ({ page }, table: DataTable) => {
  for (const [name] of table.raw()) await expect(job(page, name)).toBeVisible()
  await expect(page.locator('tbody .badge', { hasText: 'failed' })).toHaveCount(0)
})

Then('the jobs follow a time zone', ({ page }) => expect(page.locator('#time-zone')).not.toHaveValue(''))

When('I click {string} for the job {string}', ({ page }, button: string, name: string) => job(page, name).getByRole('button', { name: button }).click())

Then('the jobs page says {string}', ({ page }, words: string) =>
  landed(page, () => expect(page.locator('.alert', { hasText: words })).toBeVisible()))

Then('the job {string} finishes, and says how long it took', async ({ page }, name: string) => {
  await expect(async () => {
    await open(page, PAGE)
    await expect(cell(page, name, 'lastRun')).toContainText('Took', { timeout: 1_000 })
  }).toPass({ timeout: 30_000 })
})

When(/^I choose every (\d+) (minutes|hours|days) starting at "([^"]+)" for the job "([^"]+)"$/, async ({ page }, count: number, unit: string, start: string, name: string) => {
  await job(page, name).getByRole('button', { name: 'Schedule' }).click()
  await page.getByLabel('How many').fill(String(count))
  await page.getByLabel('Unit').selectOption(unit)
  await page.getByLabel('starting at').fill(start)
  await settled(page)
  await page.locator('.schedule-editor').getByRole('button', { name: 'Save', exact: true }).click()
})

/** Read from the page as it is when opened again. */
Then(/^the job "([^"]+)" runs (only )?"([^"]+)"$/, async ({ page }, name: string, only: string | undefined, words: string) => {
  await open(page, PAGE)
  if (only) await expect(cell(page, name, 'schedule')).toHaveText(words)
  else await expect(cell(page, name, 'schedule')).toContainText(words)
})

Then('the job {string} is paused', async ({ page }, name: string) => {
  await open(page, PAGE)
  await expect(cell(page, name, 'state')).toHaveText('paused')
})

Then('the job {string} is not paused', async ({ page }, name: string) => {
  await open(page, PAGE)
  await expect(cell(page, name, 'state')).not.toHaveText('paused')
})

// ---------- the time zone ----------

/** The date it is now in a time zone, as yyyy-mm-dd. */
const dateIn = (zone: string) => new Intl.DateTimeFormat('en-CA', { timeZone: zone, dateStyle: 'short' }).format(new Date())

/** Too close to midnight, the date would change under the test: wait. */
Given('today has at least {int} minutes left in UTC', async ({ page }, minutes: number) => {
  const left = 86_400_000 - (Date.now() % 86_400_000)
  if (left < minutes * 60_000) await page.waitForTimeout(left + 1_000)
})

/** One side of the world or the other is always on another date. */
Given('a new time zone, {someone}, where today is {someone}', ({ notes }, place: string, date: string) => {
  const zone = new Date().getUTCHours() >= 10 ? 'Pacific/Kiritimati' : 'Pacific/Pago_Pago'
  expect(dateIn(zone)).not.toBe(dateIn('UTC'))
  notes.keep(place, zone)
  notes.keep(date, dateIn(zone))
})

Then("the organization's time zone is {string}", async ({ page, notes }, zone: string) => {
  await open(page, PAGE)
  await expect(page.locator('#time-zone')).toHaveValue(notes.text(zone))
})

When('I choose the time zone {string}', async ({ page, notes }, said: string) => {
  const zone = notes.text(said)
  await open(page, PAGE)
  await page.locator('#time-zone').selectOption(zone)
  await page.getByRole('button', { name: 'Save time zone' }).click()
  await landed(page, () => expect(page.locator('.alert-primary')).toContainText(`Dates and schedules now follow ${zone}.`))
})

/** The name keeps out loads the starting point holds for today. */
When('I create a new view {string} of the Food Donations received today with {string} in their name', async ({ page, notes }, name: string, words: string) => {
  await createView(page, {
    name: notes.text(name), object: 'foodDonation', columns: ['Load', 'Received'],
    filters: [{ field: 'Received', op: 'is today' }, { field: 'Load', op: 'contains', value: notes.text(words) }],
  })
})

/** The browser's own clock, not the organization's. Kept until the next. */
const clocks = new WeakMap<Page, CDPSession>()
When('I use a computer set to the time zone {string}', async ({ page }, timezoneId: string) => {
  const clock = clocks.get(page) ?? await page.context().newCDPSession(page)
  clocks.set(page, clock)
  await clock.send('Emulation.setTimezoneOverride', { timezoneId })
  expect(await page.evaluate(() => Intl.DateTimeFormat().resolvedOptions().timeZone)).toBe(timezoneId)
})

Then('the {string} box holds {string}, in the time zone {string}', async ({ page }, label: string, typed: string, zone: string) => {
  const field = fieldBlock(page.locator('form.record-form'), label, true).first()
  await expect(field.locator('input')).toHaveValue(typed)
  await expect(field).toContainText(zone)
})
