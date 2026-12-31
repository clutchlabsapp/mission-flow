// A group's address: Country is a list of every country, named in the
// reader's own language, and State / Region becomes a list of that
// country's states for the countries MissionFlow knows them for.
import type { Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'
import { box, fieldBlock, landed, open } from '../../lib/ui/basics.ts'
import { fill } from '../../lib/ui/records.ts'
import { idHere } from '../../lib/records.ts'

const form = (page: Page) => page.locator('form.record-form')

/** A country's name as the page's language says it, from its code. */
const countryName = (page: Page, code: string) => page.evaluate((code) =>
  new Intl.DisplayNames([document.documentElement.lang || 'en'], { type: 'region' }).of(code) ?? code, code)

/** Chosen by its code, as the name differs from language to language. */
async function chooseCountry(page: Page, code: string) {
  await box(form(page), 'Country').selectOption(code)
}

When('I start a new Group {string}, a {string}, in the country {string}', async ({ page, notes }, name: string, type: string, code: string) => {
  await open(page, '/o/group/new')
  await fill(page, form(page), { Name: notes.text(name), Type: type })
  await chooseCountry(page, code)
})

When('I change the country to {string}', async ({ page }, code: string) => {
  await chooseCountry(page, code)
})

Then('State \\/ Region is a list that offers {string} and not {string}', async ({ page }, offered: string, not: string) => {
  const state = box(form(page), 'State / Region')
  await expect(state).toHaveJSProperty('tagName', 'SELECT')
  await expect(state.locator('option', { hasText: new RegExp(`^${offered}$`) })).toHaveCount(1)
  await expect(state.locator('option', { hasText: new RegExp(`^${not}$`) })).toHaveCount(0)
})

Then('State \\/ Region is a box to type in', async ({ page }) => {
  await expect(box(form(page), 'State / Region')).toHaveJSProperty('tagName', 'INPUT')
})

/** Every country, sorted as the reader's language sorts their names. */
Then('the countries are listed in the order of their names', async ({ page }) => {
  const names = (await box(form(page), 'Country').locator('option').allInnerTexts()).map((one) => one.trim()).filter((one) => one && one !== '—')
  expect(names.length, 'every country').toBeGreaterThan(200)
  const lang = await page.evaluate(() => document.documentElement.lang || 'en')
  expect(names).toEqual([...names].sort((a, b) => a.localeCompare(b, lang)))
})

When('I fill in the address:', async ({ page, notes }, table: DataTable) => {
  await fill(page, form(page), notes.values(table))
})

When('I save the group', async ({ page, notes }) => {
  const name = await box(form(page), 'Name').inputValue()
  await page.locator('.page-header').getByRole('button', { name: 'Save' }).click()
  await landed(page, () => page.waitForURL(/\/o\/group\/[0-9A-Fa-f-]{36}$/))
  await expect(page.getByRole('heading', { level: 1, name })).toBeVisible()
  notes.remember('Group', name, idHere(page))
  await checkA11y(page)
})

/** Country is checked by its code's name in the reader's language. */
Then('the group shows the country {string}, and:', async ({ page, notes }, code: string, table: DataTable) => {
  await expect(fieldBlock(page, 'Country', true).first().locator('xpath=./div')).toHaveText(await countryName(page, code))
  for (const [label, value] of Object.entries(notes.values(table))) {
    await expect(fieldBlock(page, label, true).first().locator('xpath=./div')).toHaveText(value)
  }
})
