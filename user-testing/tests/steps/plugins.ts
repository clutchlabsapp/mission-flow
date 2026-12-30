// Plugins: turned on and off, their screens, and the catalog of them.
import type { Page } from '@playwright/test'
import { setAccess } from '../../lib/admin/people.ts'
import { createBdd } from 'playwright-bdd'
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect, releasesTest } from '../../lib/fixtures.ts'
import type { Notes } from '../../lib/notes.ts'
import { card, escapeRegex, landed, open, settled } from '../../lib/ui/basics.ts'

const row = (page: Page, name: string) => page.locator('tbody tr', { hasText: name }).first()

Then('the plugin {string} is {string}', ({ page }, name: string, state: string) =>
  landed(page, () => expect(row(page, name).locator('.badge')).toHaveText(state)))

When('I click {string} for the plugin {string}', ({ page }, button: string, name: string) =>
  row(page, name).getByRole('button', { name: button }).click())

When('I search for plugin releases at {string}', async ({ page }, address: string) => {
  await page.locator('#plugin-repository-address').fill(address)
  await page.getByRole('button', { name: 'Find releases' }).click()
})

When('I choose {string} to see the screen of the plugin {string}', async ({ page }, profile: string, plugin: string) => {
  await row(page, plugin).getByRole('button', { name: 'Screens', exact: true }).click()
  const screens = page.locator('.opened.screens')
  await screens.getByLabel(profile, { exact: true }).check()
  await settled(page)
  const saving = page.waitForResponse((r) => r.request().method() === 'PUT' || r.request().method() === 'PATCH')
  await screens.getByRole('button', { name: 'Save' }).click()
  expect((await saving).ok()).toBe(true)
})

/** A plugin's screen shows people only the records they may see. */
When('I edit the profile {string} to read and see all {string} and {string}', async ({ page }, profile: string, ...objects: string[]) => {
  await open(page, '/admin/profiles')
  await page.locator('tr', { has: page.getByRole('cell', { name: profile, exact: true }) }).getByRole('button', { name: 'Edit permissions' }).click()
  await expect(page.locator('#profile-editor h1')).toHaveText(profile)
  await setAccess(page, { name: profile, objects: Object.fromEntries(objects.map((o) => [o, 'rV'])) })
})

const stat = (page: Page, label: string) => page.locator('.screen-stats .tile', { hasText: label }).locator('.tile-metric')

Then("the plugin's screen counts {string} Grants and {string} Awarded", async ({ page }, grants: string, awarded: string) => {
  await expect(stat(page, 'Grants')).toHaveText(grants)
  await expect(stat(page, 'Awarded')).toHaveText(awarded)
})

When("I choose the funder {string} on the plugin's screen", async ({ page, notes }, funder: string) => {
  await page.getByLabel('Funder', { exact: true }).selectOption({ label: notes.text(funder) })
})

Then("the plugin's screen lists {int} grants", async ({ page }, count: number) => {
  await expect(page.locator('tbody tr')).toHaveCount(count)
  await settled(page)
})

// ---------- a new release ----------

createBdd(releasesTest).Given('a new release of the plugin Grant Tracking, {string}, whose grants also have:', ({ releases }, tag: string, table: DataTable) =>
  releases.publish(tag, table.hashes().map((f) => ({ apiName: f['API name'], label: f.Label, type: f.Type }))))

Then('the preview names the plugin {string}', async ({ page }, name: string) => {
  await landed(page, () => expect(page.locator('.preview h2')).toContainText(name))
  await settled(page)
})

/** The Release column: the release in use, and a newer one that is out. */
Then('the plugin {string} is at {string}', async ({ page }, name: string, release: string) => {
  await landed(page, () => expect(row(page, name).locator('td').nth(1)).toContainText(release))
  await settled(page)
})

const inTheWay = (page: Page) => page.locator('.update-problem')

Then("it can't be updated yet: {string}", async ({ page }, why: string) => {
  await expect(inTheWay(page)).toContainText(why)
  await expect(page.getByRole('button', { name: 'Update', exact: true })).toHaveCount(0)
})

Then('nothing is in the way of the update', async ({ page }) => {
  await landed(page, () => expect(page.locator('.alert-success')).toBeVisible())
  await expect(inTheWay(page)).toHaveCount(0)
  await settled(page)
})

Then('the update says what it changes:', async ({ page }, table: DataTable) => {
  for (const [change] of table.raw()) await expect(page.locator('.plain-list')).toContainText(change)
  await settled(page)
})

// ---------- the catalog, on the internet ----------

/** Room for a download from the plugin's repository. */
const DOWNLOAD = { timeout: 60_000 }

const catalog = (page: Page) => card(page, 'Browse plugins')
const install = (page: Page) => card(page, 'Install a plugin from its address')
const chosen = (notes: Notes) => ({ name: notes.text('{plugin}'), version: notes.text('{pluginVersion}') })
const offer = (page: Page, name: string) => catalog(page).locator('.entry', { has: page.locator('strong', { hasText: new RegExp(`^${escapeRegex(name)}$`) }) })
const installed = (page: Page, name: string) => card(page, /^\s*Installed\s*$/).locator('tbody tr', { hasText: name }).first()

When('I open the plugin catalog', async ({ page }) => {
  await open(page, '/admin/plugins')
  await expect(catalog(page).getByText(/^\s*Downloaded /)).toBeVisible(DOWNLOAD)
  await expect(catalog(page).locator('.alert')).toHaveCount(0)
  await settled(page)
})

/** The choice shows only when there is more than one category. */
Then('a category shows only its own plugins, and all of them come back after', async ({ page, rand }) => {
  const entries = catalog(page).locator('.entry')
  const all = await entries.count()
  const category = catalog(page).getByLabel('Category')
  if (!(await category.count())) return
  const pick = rand.pick((await category.locator('option').allInnerTexts()).slice(1))
  await category.selectOption({ label: pick })
  const shown = await entries.count()
  expect(shown).toBeGreaterThan(0)
  expect(shown).toBeLessThan(all)
  await expect(entries.filter({ hasText: pick })).toHaveCount(shown)
  await category.selectOption({ label: 'All categories' })
  await expect(entries).toHaveCount(all)
})

Then('searching for a plugin by name shows it, and clearing the search shows them all', async ({ page, rand }) => {
  const entries = catalog(page).locator('.entry')
  const all = await entries.count()
  const name = rand.pick(await entries.locator('strong').allInnerTexts()).trim()
  const search = catalog(page).getByLabel('Search plugins')
  await search.fill(name.toUpperCase())
  await expect(entries.filter({ hasText: name }).first()).toBeVisible()
  const shown = await entries.count()
  await expect(entries.filter({ hasText: new RegExp(escapeRegex(name), 'i') })).toHaveCount(shown)
  await search.fill(`${name} no-plugin-says-this`)
  await expect(entries).toHaveCount(0)
  await expect(catalog(page).getByText('No plugins match.')).toBeVisible()
  await search.fill('')
  await expect(entries).toHaveCount(all)
})

When('I choose a plugin from the catalog and check what it adds', async ({ page, notes, rand }) => {
  const offered = catalog(page).locator('.entry', { has: page.getByRole('button', { name: /^Check what / }) })
  expect(await offered.count(), 'plugins this MissionFlow can install').toBeGreaterThan(0)
  const one = offered.nth(rand.int(0, (await offered.count()) - 1))
  const name = (await one.locator('strong').innerText()).trim()
  notes.keep('plugin', name)
  notes.keep('pluginVersion', (await one.locator('.muted').first().innerText()).trim())
  await one.getByRole('button', { name: `Check what ${name} adds` }).click()
})

Then('the preview names that plugin, and warns to trust who made it', async ({ page, notes }) => {
  await landed(page, () => expect(install(page).locator('.preview h2')).toBeVisible(DOWNLOAD))
  await expect(install(page).locator('.preview h2')).toContainText(chosen(notes).name)
  await expect(install(page).locator('.preview')).toContainText('Install plugins only from people you trust')
  await settled(page)
})

// The catalog leaves out what is installed: the list above it shows it.
Then('the plugin is installed and on, and the catalog no longer offers it', async ({ page, notes }) => {
  const { name, version } = chosen(notes)
  await landed(page, () => expect(page.locator('.alert-success')).toContainText(`Installed ${name}`, DOWNLOAD))
  await expect(installed(page, name).locator('td').nth(1)).toContainText(version)
  await expect(installed(page, name).locator('.badge')).toHaveText('On')
  await expect(offer(page, name)).toHaveCount(0)
  await settled(page)
})

Then('the installed plugin is {string}', async ({ page, notes }, state: string) => {
  await expect(installed(page, chosen(notes).name).locator('.badge')).toHaveText(state)
})

When('I remove the installed plugin', async ({ page, notes }) => {
  const { name } = chosen(notes)
  await installed(page, name).getByRole('button', { name: 'Remove' }).click()
  await page.getByRole('button', { name: 'Hide it' }).click()
  await landed(page, () => expect(page.locator('.alert-success')).toContainText(`Removed ${name}`))
})

Then('the catalog offers it again', async ({ page, notes }) => {
  const { name } = chosen(notes)
  await expect(offer(page, name).getByRole('button', { name: `Check what ${name} adds` })).toBeVisible(DOWNLOAD)
})
