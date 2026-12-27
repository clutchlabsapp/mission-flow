// A plugin's public pages: turned on in Setup, opened by anyone.
import type { Page } from '@playwright/test'
import { Then, When } from '../../lib/bdd.ts'
import { expect, openingPublicPage } from '../../lib/fixtures.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'
import { fitsTheScreen, open } from '../../lib/ui/basics.ts'

/** The plugin's pages in Setup › Plugins, opened below its row. */
async function pagesOf(page: Page, plugin: string, title: string) {
  await open(page, '/admin/plugins')
  await page.locator('tbody tr', { hasText: plugin }).first().getByRole('button', { name: 'Pages', exact: true }).click()
  const block = page.locator('.site-page', { hasText: title })
  await expect(block).toBeVisible()
  await checkA11y(page)
  return block
}

async function saved(page: Page, work: () => Promise<void>) {
  const saving = page.waitForResponse((r) => r.request().method() === 'PUT' && r.url().includes('/pages/'))
  await work()
  expect((await saving).ok()).toBe(true)
  await page.waitForLoadState('networkidle')
}

When('I turn on the page {string} of the plugin {string} at {string}', async ({ page }, title: string, plugin: string, address: string) => {
  const block = await pagesOf(page, plugin, title)
  await block.getByLabel(`Address of ${title}`).fill(address)
  await saved(page, () => block.getByRole('button', { name: `Turn on ${title}` }).click())
  await expect(block.getByRole('link', { name: new RegExp(`${address}$`) })).toBeVisible()
})

When('I make the page {string} of the plugin {string} the front page', async ({ page }, title: string, plugin: string) => {
  const block = await pagesOf(page, plugin, title)
  await saved(page, () => block.getByRole('checkbox', { name: /front page/ }).check())
  await expect(block.getByText('Front page', { exact: true })).toBeVisible()
})

When('I turn off the page {string} of the plugin {string}', async ({ page }, title: string, plugin: string) => {
  const block = await pagesOf(page, plugin, title)
  await saved(page, () => block.getByRole('button', { name: `Turn off ${title}` }).click())
  await expect(block.getByText('Off', { exact: true })).toBeVisible()
})

/** A public page is sealed off: nothing, axe included, can run in it unless
 *  the plugin may run scripts. So its HTML is checked against WCAG in a page
 *  of its own, styles and all, in the light theme and the dark one. */
When('I visit the public page {string}', async ({ page, context }, address: string) => {
  openingPublicPage(page, address)
  const answer = await page.goto(address)
  expect(answer?.headers()['content-security-policy']).toContain('sandbox')
  await page.waitForLoadState('networkidle')
  await fitsTheScreen(page)
  const html = await page.content()
  const copy = await context.newPage()
  try {
    await copy.setViewportSize(page.viewportSize()!)
    for (const colorScheme of ['light', 'dark'] as const) {
      await copy.emulateMedia({ colorScheme })
      await copy.setContent(html)
      await checkA11y(copy, false)
    }
  } finally {
    await copy.close()
  }
})

When('I visit the address {string}', async ({ page }, address: string) => {
  await page.goto(address)
  await page.waitForLoadState('networkidle')
})

Then('the public page shows {string} and {string}', async ({ page, notes }, first: string, second: string) => {
  for (const words of [first, second]) await expect(page.getByText(notes.text(words), { exact: true }).first()).toBeVisible()
})

When("I follow the public page's link {string}", ({ page }, name: string) => page.getByRole('link', { name, exact: true }).click())
