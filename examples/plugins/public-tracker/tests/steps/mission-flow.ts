// Sentences about MissionFlow itself. They suit any plugin, so copy this file
// as it is and put your plugin's own sentences in a file beside it.
import { type Locator, type Page, expect } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { codeFor } from '../harness/authenticator.ts'
import { Given, Then, When } from '../harness/fixtures.ts'
import { ADMIN, PLUGIN } from '../harness/plugin.ts'

const DAY = 86_400_000

/** A table's cell. "in 5 days" and "3 days ago" become dates, as a date box
 *  takes them and a plugin's screen shows them: 2027-03-24. */
export function valueOf(cell: string): string {
  const said = /^(?:in (\d+) days|(\d+) days ago)$/.exec(cell)
  if (!said) return cell
  return new Date(Date.now() + (said[1] ? Number(said[1]) : -Number(said[2])) * DAY).toISOString().slice(0, 10)
}

async function open(page: Page, address: string) {
  await page.goto(address)
  await page.waitForLoadState('networkidle')
}

/** The row of a table with a cell that reads exactly `name`. */
export const row = (page: Page, name: string) => page.locator('tbody tr', { has: page.getByRole('cell', { name, exact: true }) })

const pluginRow = (page: Page) => page.locator('tbody tr', { hasText: PLUGIN.name }).first()

// ---------- getting started ----------

/** Dates would change under a scenario that runs across midnight, so wait. */
Given('today has at least {int} minutes left in UTC', async ({}, minutes: number) => {
  const left = DAY - (Date.now() % DAY)
  if (left > minutes * 60_000) return
  await new Promise((done) => setTimeout(done, left + 1_000))
})

/** A new MissionFlow has its administrator set up two-step sign-in first. */
Given('I am logged in as the administrator', async ({ page }) => {
  await page.goto('/login')
  await page.getByLabel('Email').fill(ADMIN.email)
  await page.locator('input[type=password]').fill(ADMIN.password)
  await page.locator('form').getByRole('button', { name: 'Sign in' }).click()
  const key = await page.getByLabel('Your setup key').innerText()
  await page.getByLabel(/Type the 6-digit code/).fill(codeFor(key))
  await page.getByRole('button', { name: 'Turn on' }).click()
  await page.getByLabel('I have saved my recovery codes').check()
  await page.getByRole('button', { name: 'Done' }).click()
  await page.waitForURL((url) => url.pathname === '/')
})

Given('the plugin is turned on', async ({ page }) => {
  await open(page, '/admin/plugins')
  await pluginRow(page).getByRole('button', { name: 'Turn on' }).click()
  await expect(pluginRow(page).locator('.badge')).toHaveText('On')
})

// ---------- records ----------

/** Fills in a record form by the labels on screen. */
async function fill(form: Locator, values: Record<string, string>) {
  for (const [label, cell] of Object.entries(values)) {
    if (cell === '') continue
    const value = valueOf(cell)
    const field = form.locator('.field', { has: form.page().locator('label', { hasText: new RegExp(`^\\s*${label}(\\s*[*?])*\\s*$`) }) })
    if (await field.locator('.lookup').count()) {
      await field.locator('input').first().pressSequentially(value)
      await field.locator('.lookup-results > div', { hasText: value }).first().click()
    } else if (await field.locator('select').count()) {
      await field.locator('select').selectOption({ label: value })
    } else {
      await field.locator('input, textarea').first().fill(value)
    }
  }
}

/** Fills in and saves a new record, as staff do. SiteVisit is <id>__siteVisit. */
async function saveNew(page: Page, object: string, values: Record<string, string>) {
  await open(page, `/o/${PLUGIN.id}__${object[0].toLowerCase()}${object.slice(1)}/new`)
  await fill(page.locator('form.record-form'), values)
  await page.locator('.page-header').getByRole('button', { name: 'Save' }).click()
}

const saved = (page: Page) => expect(page).toHaveURL(/\/o\/\w+\/[0-9a-f-]{36}$/i)

When('I create a new {word}:', async ({ page }, object: string, table: DataTable) => {
  await saveNew(page, object, table.rowsHash())
  await saved(page)
})

When('I create a new {word} for every one of these:', async ({ page }, object: string, table: DataTable) => {
  for (const values of table.hashes()) {
    await saveNew(page, object, values)
    await saved(page)
  }
})

Then('MissionFlow refuses a new {word}, saying {string}:', async ({ page }, object: string, why: string, table: DataTable) => {
  await saveNew(page, object, table.rowsHash())
  await expect(page.getByText(why).first()).toBeVisible()
  await expect(page).toHaveURL(/\/new$/)
})

// ---------- the plugin's screens ----------

When('I open the plugin\'s screen {string}', ({ page }, screen: string) => open(page, `/p/${PLUGIN.id}/${screen}`))

When('I choose {string} from {string}', async ({ page }, option: string, label: string) => {
  await page.getByLabel(label, { exact: true }).selectOption({ label: option })
})

When('I type {string} in {string}', ({ page }, text: string, label: string) => page.getByLabel(label, { exact: true }).fill(text))

When('I click {string}', ({ page }, name: string) => page.getByRole('main').getByRole('button', { name, exact: true }).click())

Then('I see the heading {string}', ({ page }, text: string) => expect(page.getByRole('heading', { name: text })).toBeVisible())

Then('I see {string}', ({ page }, text: string) => expect(page.getByRole('main').getByText(text)).toBeVisible())

Then('the figure {string} is {string}', async ({ page }, label: string, value: string) => {
  const figure = page.locator('.screen-stats .tile', { hasText: label }).locator('.tile-metric')
  await expect(figure).toHaveText(valueOf(value))
})

/** The whole table: these rows and no others, in this order. */
Then('the screen lists:', async ({ page }, table: DataTable) => {
  const [headings, ...rows] = table.raw()
  await expect(page.locator('.plugin-screen thead th')).toHaveText(headings)
  const shown = page.locator('.plugin-screen tbody tr')
  await expect(shown).toHaveCount(rows.length)
  for (const [i, cells] of rows.entries()) {
    await expect(shown.nth(i).locator('td')).toHaveText(cells.map(valueOf))
  }
})

// ---------- scheduled work and the log ----------

When('I run the plugin\'s scheduled job {string} now', async ({ page }, job: string) => {
  await open(page, '/admin/jobs')
  const line = page.locator('tbody tr', { hasText: PLUGIN.name }).filter({ hasText: job })
  await line.getByRole('button', { name: 'Run now' }).click()
  await expect(async () => {
    await open(page, '/admin/jobs')
    await expect(line).toContainText('Took', { timeout: 1_000 })
  }).toPass({ timeout: 30_000 })
})

const openLog = async (page: Page) => {
  await open(page, '/admin/plugins')
  await pluginRow(page).getByRole('button', { name: 'Log' }).click()
}

Then('the plugin\'s log says {string}', async ({ page }, line: string) => {
  await openLog(page)
  await expect(page.locator('table.log')).toContainText(line.replace(/\{(.+?)\}/g, (_, day: string) => valueOf(day)))
})

Then('the plugin\'s log doesn\'t mention {string}', async ({ page }, text: string) => {
  await openLog(page)
  await expect(page.locator('table.log')).toBeVisible()
  await expect(page.locator('table.log')).not.toContainText(text)
})
