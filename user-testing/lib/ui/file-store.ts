// Keeping records' files outside the database: an administrator saves a
// storage plugin's keys, turns it on, and picks it under Setup › Overview.
import { type Page, expect } from '@playwright/test'
import { code } from '../phone.ts'
import { type Kind, pluginName } from '../storage-plugins.ts'
import { landed, open } from './basics.ts'

const row = (page: Page, kind: Kind) =>
  page.locator('tbody tr').filter({ has: page.locator('td').first().filter({ hasText: pluginName(kind) }) }).first()

/** Fills in a fake storage plugin's keys under Setup › Plugins and saves
 *  them, giving what the screen said. */
export async function saveStorageKeys(page: Page, email: string, password: string, kind: Kind, values: Record<string, string>) {
  await open(page, '/admin/plugins')
  await row(page, kind).getByRole('button', { name: 'Connections' }).click()
  for (const [key, value] of Object.entries(values)) await page.locator(`#${kind}-${key}`).fill(value)
  await page.locator('#connection-password').fill(password)
  await page.locator('#connection-code').fill(await code(new URL(page.url()).origin, email))
  await page.getByRole('button', { name: 'Save keys' }).click()
  const said = page.getByText(/Connected to/).first().or(page.locator('.alert-danger').first())
  await expect(said).toBeVisible({ timeout: 30_000 })
  return (await said.innerText()).trim()
}

/** Turns a fake storage plugin on, if it is off. */
export async function turnOnStorage(page: Page, kind: Kind) {
  await open(page, '/admin/plugins')
  const turnOn = row(page, kind).getByRole('button', { name: 'Turn on' })
  if (await turnOn.isVisible()) {
    await turnOn.click()
    await expect(page.locator('.alert-success').filter({ hasText: `Turned ${pluginName(kind)} on.` })).toBeVisible()
  }
}

/** Picks where records' files go under Setup › Overview. */
export async function keepFilesIn(page: Page, store: string, encrypt = false) {
  await open(page, '/admin')
  await page.getByLabel('Keep records’ files in').selectOption({ label: store })
  const sealing = page.getByLabel('Encrypt files before they leave')
  if (await sealing.isVisible()) await sealing.setChecked(encrypt)
  await page.locator('form:has(#file-store)').getByRole('button', { name: 'Save' }).click()
  await landed(page, () => expect(page.locator('form:has(#file-store)').getByRole('status')).toHaveText('Saved.'))
}
