// The search box in the top bar, as staff use it to find a record by name.
import { type Locator, type Page, expect } from '@playwright/test'
import { escapeRegex } from './basics.ts'
import { checkA11y } from './accessibility.ts'

/** Types `term` into the search box and returns the records it lists under
 *  `section` (an object's plural label, such as "People"), once the search
 *  is done. */
export async function search(page: Page, term: string, section: string): Promise<Locator> {
  const box = page.getByRole('combobox', { name: 'Search or jump to' })
  // Picking a result closes the box 150 ms later. A test can be back in
  // the box sooner than that, and be closed on; a person never is.
  await page.waitForTimeout(250)
  await box.click()
  await expect(box).toHaveAttribute('aria-expanded', 'true')
  // The box waits a moment after typing before it searches, so wait for
  // that search to answer, not just for the page to go quiet.
  const searched = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/search'
    && new URL(r.url()).searchParams.get('q') === term.trim())
  await box.fill(term)
  expect((await searched).ok()).toBe(true)
  const results = page.locator('#global-search-results')
  await expect(results).toBeVisible()
  await expect(results.getByText('Searching records…')).toHaveCount(0)
  return results.locator('.global-search-group')
    .filter({ has: page.locator('.global-search-heading', { hasText: new RegExp(`^\\s*${escapeRegex(section)}\\s*$`) }) })
    .getByRole('option')
}

/** Searches for a record and opens the one whose name is `name`. */
export async function openFromSearch(page: Page, term: string, section: string, name: string) {
  const rows = await search(page, term, section)
  await rows.filter({ hasText: new RegExp(`^\\s*${escapeRegex(name)}(\\s|$)`) }).first().click()
  await expect(page.getByRole('heading', { level: 1, name })).toBeVisible()
  await page.waitForLoadState('networkidle')
  await checkA11y(page)
}
