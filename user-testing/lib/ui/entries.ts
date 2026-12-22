// Working through form entries: open a form's entries, find one by what it
// says, and move it along its statuses.
import { type Locator, type Page, expect } from '@playwright/test'
import { open } from './basics.ts'
import { checkA11y } from './accessibility.ts'

/** Opens a form's entries from the Form entries screen, showing only those
 *  with `status` when given. */
export async function openEntries(page: Page, formName: string, status?: string) {
  await open(page, '/entries')
  await page.getByRole('link', { name: formName, exact: true }).click()
  await expect(page.getByRole('heading', { level: 1, name: formName })).toBeVisible()
  await page.waitForLoadState('networkidle')
  if (status) {
    await page.getByRole('group', { name: 'Show entries by status' }).getByRole('button', { name: status, exact: true }).click()
    await expect(page.getByText(`with status ${status}`)).toBeVisible()
    await page.waitForLoadState('networkidle')
  }
  await checkA11y(page)
}

/** The entry row that shows every one of `texts`, such as a first and
 *  last name. */
export function entry(page: Page, ...texts: string[]): Locator {
  return texts.reduce((rows, text) => rows.filter({ hasText: text }), page.locator('tbody tr'))
}

/** Moves an entry to a new status and waits for it to save. */
export async function moveEntry(row: Locator, status: string) {
  const saving = row.page().waitForResponse((r) => r.request().method() === 'PATCH' && r.url().includes('/entries/'))
  await row.locator('select.status').selectOption(status)
  expect((await saving).ok()).toBe(true)
}
