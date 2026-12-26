// The app's name, colours and logo, and the wording on home pages.
import type { Page } from '@playwright/test'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { fromMenu, landed, saveWith, settled } from '../../lib/ui/basics.ts'

/** A small teal square. */
const LOGO = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAEUlEQVR4nGOQrs/GihiGlgQAaz9BQZX/SYkAAAAASUVORK5CYII=', 'base64')

/** Where the logo comes from: the one uploaded, or MissionFlow's own. */
const UPLOADED = /^\/api\/branding\/logo/
const BUILT_IN = /^\/logo(-dark)?\.svg$/

const nameBox = (page: Page) => page.locator('#branding-app-name')
const colourBoxes = (page: Page) => page.locator('.swatch-row input[type=text]')
const coloursNow = (page: Page) => colourBoxes(page).evaluateAll((all) => all.map((i) => (i as HTMLInputElement).value))

Then('the overview counts at least {int} users', async ({ page }, least: number) => {
  const users = page.locator('.overview-tile', { hasText: 'Users' }).locator('strong')
  expect(Number(await users.innerText())).toBeGreaterThanOrEqual(least)
})

When('I note the name and colours the app has now', async ({ page, notes }) => {
  await expect(nameBox(page)).not.toHaveValue('')
  notes.keep('appName', await nameBox(page).inputValue())
  notes.keep('colours', (await coloursNow(page)).join(' '))
})

When("I fill in the app's name as {string} and choose the {string} colours", async ({ page, notes }, name: string, preset: string) => {
  const [first] = await coloursNow(page)
  await nameBox(page).fill(notes.text(name))
  await page.getByRole('button', { name: preset, exact: true }).click()
  await expect(colourBoxes(page).first()).not.toHaveValue(first)
})

When('I fill in the name and colours the app had before', async ({ page, notes }) => {
  await nameBox(page).fill(notes.text('{appName}'))
  for (const [i, colour] of notes.text('{colours}').split(' ').entries()) {
    await colourBoxes(page).nth(i).fill(colour)
    await colourBoxes(page).nth(i).blur()
  }
})

When('I save the branding', ({ page }) => saveWith(page, 'Save', 'Everyone sees this'))

When('I add a logo', async ({ page }) => {
  await page.getByLabel('Upload a logo').setInputFiles({ name: 'logo.png', mimeType: 'image/png', buffer: LOGO })
  await landed(page, () => expect(page.getByAltText('Current logo')).toHaveAttribute('src', UPLOADED))
  await settled(page)
})

When('I remove the logo', async ({ page }) => {
  await page.getByRole('button', { name: 'Remove logo' }).click()
  await expect(page.getByAltText('Current logo')).toHaveAttribute('src', BUILT_IN)
})

/** A blank title goes back to the view's own name. */
When('I edit the title of {string} on the {string} home page to {string}', async ({ page }, block: string, home: string, title: string) => {
  await fromMenu(page, 'Home pages')
  await page.getByRole('main').getByRole('link', { name: home, exact: true }).click()
  await expect(page.locator('#home-name')).toHaveValue(home)
  await settled(page)
  await page.getByLabel(`Title for ${block}`).fill(title)
  const saving = page.waitForResponse((r) => r.request().method() === 'PATCH' && r.url().includes('/admin/home-pages/'))
  await page.locator('.page-header').getByRole('button', { name: 'Save', exact: true }).click()
  expect((await saving).ok()).toBe(true)
})

Then('the sign-in page has the name {string} and the new logo', async ({ page, notes }, name: string) => {
  await page.goto('/login')
  await expect(page.getByRole('heading', { level: 1, name: notes.text(name) })).toBeVisible()
  await expect(page.locator('.login-logo')).toHaveAttribute('src', UPLOADED)
  await expect(page.locator('link[rel=icon][type="image/png"]'), 'the browser tab’s icon').toHaveAttribute('href', /^\/api\/branding\/icon/)
})

Then('the sign-in page has the name and logo it had before', async ({ page, notes }) => {
  await page.goto('/login')
  await expect(page.getByRole('heading', { level: 1, name: notes.text('{appName}'), exact: true })).toBeVisible()
  await expect(page.locator('.login-logo')).toHaveAttribute('src', BUILT_IN)
})
