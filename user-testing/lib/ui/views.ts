// Reading views the way staff do: open one by name from the Views list,
// then read its groups' counts and totals.
import { type Locator, type Page, expect } from '@playwright/test'
import { open } from './basics.ts'

/** Opens a view by its name from the Views screen. */
export async function openView(page: Page, name: string) {
  await open(page, '/views')
  await page.getByRole('link', { name, exact: true }).click()
  await expect(page.getByRole('heading', { level: 1, name })).toBeVisible()
  await page.waitForLoadState('networkidle')
}

/** The group headed `heading` in a summarized view showing its records. */
export function group(page: Page, heading: string): Locator {
  return page.locator('.view-group').filter({
    has: page.locator('.view-group-header > strong', { hasText: new RegExp(`^${heading.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`) }),
  })
}

/** How many records a group holds: 0 when the view has no such group. */
export async function groupCount(page: Page, heading: string): Promise<number> {
  const header = group(page, heading).locator('.view-group-header .muted').first()
  if (!(await header.count())) return 0
  return Number((await header.innerText()).match(/\d+/)![0])
}
