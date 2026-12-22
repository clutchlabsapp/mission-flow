// Reading views the way staff do: open one by name from the Views list,
// then read its groups' counts and totals.
import { type Locator, type Page, expect } from '@playwright/test'
import { says } from '../language.ts'
import { escapeRegex, open } from './basics.ts'
import { checkA11y } from './accessibility.ts'

/** Opens a view by its name from the Views screen. */
export async function openView(page: Page, name: string) {
  await open(page, '/views')
  // The list itself, not the sidebar, which may link to the view too.
  await page.getByRole('main').getByRole('link', { name, exact: true }).click()
  await expect(page.getByRole('heading', { level: 1, name })).toBeVisible()
  await page.waitForLoadState('networkidle')
  await checkA11y(page)
}

/** The group headed `heading` in a summarized view showing its records. */
export function group(page: Page, heading: string): Locator {
  return page.locator('.view-group').filter({
    has: page.locator('.view-group-header > strong', { hasText: new RegExp(`^${escapeRegex(heading)}$`) }),
  })
}

/** How many records a group holds: 0 when the view has no such group. */
export async function groupCount(page: Page, heading: string): Promise<number> {
  const header = group(page, heading).locator('.view-group-header .muted').first()
  if (!(await header.count())) return 0
  return Number((await header.innerText()).match(/\d+/)![0])
}

/** How many records the open view matched, from the count under its name. */
export async function viewTotal(page: Page): Promise<number> {
  const text = await page.getByText(/^\s*\d+ records?(\s|$)/).first().innerText()
  return Number(text.match(/\d+/)![0])
}

/** A group's total: at the foot of its table when the totalled field is a
 *  column, else in a badge by its heading ("Sum Amount: $1,234.50"). Null
 *  when the view has no such group. */
export async function groupSum(page: Page, heading: string): Promise<number | null> {
  const badge = group(page, heading).locator('tfoot.view-foot strong, .view-group-header .badge').first()
  if (!(await badge.count())) return null
  const text = (await badge.innerText()).split(':').pop()!
  return Number(text.replace(/[^0-9.-]/g, ''))
}

/** What the open view shows in `column` on the row that mentions `row`. */
export async function cell(page: Page, row: string, column: string): Promise<string> {
  const headers = (await page.locator('table thead th').allInnerTexts()).map((h) => h.trim())
  // Headings show in capitals, so compare them without case.
  const at = headers.findIndex((h) => says(h.replace(/\s*[▲▼↑↓]\s*$/, ''), column))
  expect(at, `the view has a ${column} column`).toBeGreaterThanOrEqual(0)
  const line = page.locator('tbody tr', { hasText: row }).first()
  await expect(line, `the view has a row for ${row}`).toBeVisible()
  return (await line.locator('td').nth(at).innerText()).trim()
}

/** A number as a screen shows it, such as "$1,234.50" or "12"; blank
 *  ("—") reads as 0. */
export const amount = (text: string) => Number(text.replace(/[^0-9.-]/g, '') || 0)

/** A number that must be shown, even when it is 0: blank fails. */
export function figure(text: string): number {
  expect(text, 'a number, not a blank').toMatch(/\d/)
  return amount(text)
}
