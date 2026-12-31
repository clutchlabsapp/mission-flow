// Setup's front page, and Setup › Support's block of details to paste when
// asking for help.
import type { Page } from '@playwright/test'
import { createBdd } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect, mailTest } from '../../lib/fixtures.ts'
import { ADMIN } from '../../lib/server.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'
import { open } from '../../lib/ui/basics.ts'
import { figure } from '../../lib/ui/views.ts'

const tile = (page: Page, label: string) => page.locator('.overview-tile', { has: page.locator('.overview-tile-label', { hasText: new RegExp(`^${label}$`) }) })
const counted = async (page: Page, label: string) => figure(await tile(page, label).locator('strong').innerText())

async function openSetup(page: Page) {
  await open(page, '/admin')
  await expect(tile(page, 'Records')).toBeVisible()
  await checkA11y(page)
}

When("I note how many records Setup's front page counts", async ({ page, notes }) => {
  await openSetup(page)
  notes.keep('records', String(await counted(page, 'Records')))
})

Then("Setup's front page counts {int} more record(s)", async ({ page, notes }, more: number) => {
  await expect(async () => {
    await openSetup(page)
    expect(await counted(page, 'Records')).toBe(Number(notes.text('{records}')) + more)
  }).toPass({ timeout: 30_000 })
})

/** Every staff member the model has, and the administrator. */
Then("Setup's front page counts every user, and its tiles lead to their pages", async ({ page, model }) => {
  await openSetup(page)
  expect(await counted(page, 'Users')).toBeGreaterThanOrEqual(model.spec.users.length + 1)
  for (const [label, address] of [['Users', '/admin/users'], ['Records', '/admin/objects'], ['Plugins', '/admin/plugins']]) {
    await openSetup(page)
    await tile(page, label).click()
    await expect(page).toHaveURL(new RegExp(`${address}$`))
  }
})

Then("Setup's front page says forgotten passwords can't be reset by email, because {string}", async ({ page }, why: string) => {
  await openSetup(page)
  const section = page.locator('section', { has: page.getByRole('heading', { name: 'Forgotten passwords' }) })
  await expect(section).toContainText("People can't reset a forgotten password by email yet")
  await expect(section.locator('li')).toContainText([why])
})

createBdd(mailTest).Then("Setup's front page says forgotten passwords can be reset by email", async ({ page }) => {
  await openSetup(page)
  const section = page.locator('section', { has: page.getByRole('heading', { name: 'Forgotten passwords' }) })
  await expect(section).toContainText('People can reset a forgotten password from the sign-in page')
})

/** The block meant for a public forum names nobody and no address. */
Then("Setup › Support's details give the version and counts, and no one's name or address", async ({ page, model, notes }) => {
  await open(page, '/admin/support')
  const block = page.locator('pre.details')
  await expect(block).toContainText('# MissionFlow support details')
  await expect(block).toContainText(/Version: \S+/)
  await expect(block).toContainText(/Holds: \d+ users \(\d+ active\), \d+ objects, \d+ records, \d+ files/)
  const text = await block.innerText()
  const people = [ADMIN, ...model.spec.users].flatMap((u) => [u.name, u.email])
  const accounts = model.spec.emailAccounts.flatMap((a) => [a.fromAddress, a.server])
  for (const secret of [...people, ...accounts, notes.person('member').full, notes.person('member').email].filter(Boolean)) {
    expect(text, `the details leave out ${secret}`).not.toContain(secret)
  }
  await page.getByRole('button', { name: 'Copy', exact: true }).click()
  await expect(page.getByRole('button', { name: 'Copied' })).toBeVisible()
  await checkA11y(page)
})
