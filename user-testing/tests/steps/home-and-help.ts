// The form on a home page, and the help.
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { landed, settled } from '../../lib/ui/basics.ts'
import { fill } from '../../lib/ui/records.ts'

const HOME_FORM = '.home-block form.record-form'

When('I fill in the form on the home page:', async ({ page, notes }, table: DataTable) => {
  await fill(page, page.locator(HOME_FORM), notes.values(table))
})

When('I save the form on the home page', async ({ page }) => {
  await page.locator(HOME_FORM).getByRole('button', { name: 'Save' }).click()
  await landed(page, () => expect(page.getByRole('status').filter({ hasText: 'Saved' })).toBeVisible())
  await settled(page)
})

/** The pages about setting the system up are for administrators. */
Then('the help has no page about {string}', async ({ page }, title: string) => {
  await expect(page.locator('article.help-content')).not.toBeEmpty()
  await expect(page.getByRole('navigation', { name: 'Help pages' }).getByRole('link', { name: new RegExp(title, 'i') })).toHaveCount(0)
})

When('I search the help for {string}', ({ page }, words: string) => page.getByLabel('Search help').fill(words))

When('I click the first help page found', async ({ page, notes }) => {
  const result = page.locator('.help-nav .result').first()
  await expect(result).toBeVisible()
  await settled(page)
  notes.keep('helpPage', (await result.locator('strong').innerText()).trim())
  await result.click()
})

Then('the help shows that page', async ({ page, notes }) => {
  await expect(page.locator('.help-main h2').first()).toHaveText(notes.text('{helpPage}'))
  await expect(page).toHaveURL(/\/help\/.+/)
  await settled(page)
})
