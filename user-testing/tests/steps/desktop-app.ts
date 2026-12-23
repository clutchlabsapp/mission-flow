// The desktop app on a new computer: its welcome, the key and the backups.
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import { createBdd } from 'playwright-bdd'
import { desktopTest, expect } from '../../lib/fixtures.ts'
import type { Notes } from '../../lib/notes.ts'
import { settled } from '../../lib/ui/basics.ts'

const { When, Then } = createBdd(desktopTest)

const PASSWORD = 'New-chapter-first-1!'
const emailOf = (notes: Notes) => `founder${notes.text('{n}')}@example.org`

When('I open the desktop app', async ({ page, desktop }) => {
  await page.goto(desktop.enter)
  await page.waitForURL((url) => url.pathname === '/welcome')
  await settled(page)
})

When('I fill in my name as {someone}, and a password that I mistype the second time', async ({ page, notes }, name: string) => {
  await page.locator('#welcome-name').fill(notes.person(name).full)
  await page.locator('#welcome-email').fill(emailOf(notes))
  await page.locator('#welcome-password').fill(PASSWORD)
  await page.locator('#welcome-again').fill(`${PASSWORD}x`)
})

When('I enter the password again without the mistake', ({ page }) => page.locator('#welcome-again').fill(PASSWORD))

Then('the key is saved on the computer', async ({ page, desktop }) => {
  await expect(page.getByText(`Saved to ${desktop.saved}`)).toBeVisible()
  const [key] = readdirSync(desktop.saved)
  expect(readFileSync(join(desktop.saved, key), 'utf8').trim()).not.toBe('')
})

Then('the first backup is in the backup folder', async ({ page, desktop }) => {
  await expect(page.getByText(`Backing up to ${desktop.backups}`)).toBeVisible()
  expect(readdirSync(desktop.backups)).toHaveLength(1)
  await settled(page)
})

Then('this computer backs up every day, and lists {int} backup(s)', async ({ page, desktop }, count: number) => {
  await expect(page.getByText(`Backing up every day to ${desktop.backups}`)).toBeVisible()
  await expect(page.locator('tbody tr')).toHaveCount(count)
})

Then('the backups listed are all in the backup folder', async ({ page, desktop }) => {
  for (const name of await page.locator('tbody tr td:first-child').allInnerTexts()) {
    expect(existsSync(join(desktop.backups, name.trim())), `${name} is in the folder`).toBe(true)
  }
  await settled(page)
})

When('I close the desktop app and open it again', async ({ page, desktop }) => {
  await desktop.reopen()
  await page.goto(desktop.enter)
})

/** As anyone signs in, now the welcome is over. */
When('I log in to the desktop app as {someone}', async ({ page, notes }) => {
  // Opened again, the app is at a new address and already asking.
  if (new URL(page.url()).pathname !== '/login') await page.goto('/')
  await page.waitForURL((url) => url.pathname === '/login')
  await page.locator('input[type=email]').fill(emailOf(notes))
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.locator('form button').click()
})
