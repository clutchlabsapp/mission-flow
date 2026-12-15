// Working through form entries: open a form's entries, find one by what it
// says, and move it along its statuses.
import { type Locator, type Page, expect } from '@playwright/test'
import { open } from './basics.ts'

/** Opens a form's entries from the Form entries screen. */
export async function openEntries(page: Page, formName: string) {
  await open(page, '/entries')
  await page.getByRole('link', { name: formName, exact: true }).click()
  await expect(page.getByRole('heading', { level: 1, name: formName })).toBeVisible()
  await page.waitForLoadState('networkidle')
}

/** The entry row that shows `text`, such as the sender's last name. */
export function entry(page: Page, text: string): Locator {
  return page.locator('tbody tr', { hasText: text })
}

/** Moves an entry to a new status and waits for it to save. */
export async function moveEntry(row: Locator, status: string) {
  const saving = row.page().waitForResponse((r) => r.request().method() === 'PATCH' && r.url().includes('/entries/'))
  await row.locator('select.status').selectOption(status)
  expect((await saving).ok()).toBe(true)
}
