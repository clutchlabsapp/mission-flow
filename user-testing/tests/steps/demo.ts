// The browser demo. Its database lives in the tab, and loading a page starts
// it again, so once it is open everything here is reached by clicking.
import { readFile } from 'node:fs/promises'
import { createBdd } from 'playwright-bdd'
import { demoTest, expect } from '../../lib/fixtures.ts'
import { card, settled } from '../../lib/ui/basics.ts'

const { Given, Then } = createBdd(demoTest)

Given('the browser demo is open', async ({ page }) => {
  await page.goto('/')
  const failed = page.getByText('The demo could not start.')
  await expect(page.locator('nav.sidebar').or(failed)).toBeVisible({ timeout: 120_000 })
  await expect(failed).toHaveCount(0)
  await settled(page)
})

/** By its link, as a visitor does: only the page's own requests reach the
 *  demo's server. */
Then('clicking {string} saves a file saying {string}', async ({ page, notes }, name: string, text: string) => {
  const saving = page.waitForEvent('download')
  await card(page, /^\s*Files/).getByRole('link', { name: notes.text(name) }).click()
  const saved = await saving
  expect(saved.suggestedFilename()).toBe(notes.text(name))
  expect(await readFile(await saved.path(), 'utf8')).toBe(notes.text(text))
})

Then('Setup offers only the database for files', async ({ page }) => {
  const store = page.locator('.file-store')
  await expect(store).toContainText('Files are kept in the database.')
  await expect(store.locator('select, input, button')).toHaveCount(0)
})
