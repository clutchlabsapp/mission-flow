// PDFs of form entries, as staff get them: one entry's from its Download
// PDF link, ticked entries' as one file, or one saved into a record's
// files. The PDFs are read only as far as a person would check them:
// their name and how many pages they have.
import { readFile } from 'node:fs/promises'
import { type Locator, type Page, expect } from '@playwright/test'
import { escapeRegex, landed } from './basics.ts'
import { checkA11y } from './accessibility.ts'
import { lookUp } from './records.ts'

export interface Pdf {
  filename: string
  pages: number
}

async function saved(page: Page, click: () => Promise<void>): Promise<Pdf> {
  const [download] = await Promise.all([page.waitForEvent('download'), click()])
  const bytes = await readFile((await download.path())!)
  expect(bytes.subarray(0, 5).toString(), `${download.suggestedFilename()} is a PDF`).toBe('%PDF-')
  // The page tree says how many pages there are: "/Type /Pages … /Count 3".
  const count = bytes.toString('latin1').match(/\/Type \/Pages[\s\S]*?\/Count (\d+)/)
  return { filename: download.suggestedFilename(), pages: Number(count?.[1] ?? 0) }
}

/** Opens an entry from its row in the entries list. */
export async function openEntry(row: Locator) {
  const button = row.getByRole('button', { name: 'View' })
  if (await button.count()) await button.click()
  await expect(row.page().getByRole('link', { name: 'Download PDF' })).toBeVisible()
  await checkA11y(row.page())
}

/** Downloads the open entry's PDF. */
export function entryPdf(page: Page): Promise<Pdf> {
  return saved(page, () => page.getByRole('link', { name: 'Download PDF' }).click())
}

/** Ticks each row, then downloads them as one PDF. */
export async function tickedPdf(page: Page, rows: Locator[]): Promise<Pdf> {
  for (const row of rows) await row.locator('td.tick input').check()
  await expect(page.getByText(new RegExp(`^\\s*${rows.length} (entry|entries) selected`))).toBeVisible()
  return saved(page, () => page.getByRole('button', { name: 'Download as one PDF' }).click())
}

/** Saves the open entry's PDF into a record's files, finding the record
 *  by typing `find` and picking the match that reads `pick`. */
export async function savePdfTo(page: Page, object: string, find: string, pick = find) {
  await page.getByRole('button', { name: 'Save PDF to a record' }).click()
  await page.locator('#save-object').selectOption(object)
  await lookUp(page, page.locator('#save-record'), find, pick)
  await page.getByRole('button', { name: 'Save PDF', exact: true }).click()
  await landed(page, () => expect(page.locator('.saved')).toContainText("Saved to the record's files"))
}

/** The names of the files on the open record's page. */
export async function recordFiles(page: Page): Promise<string[]> {
  const files = page.locator('.card', { has: page.locator('.section-title', { hasText: /^\s*Files/ }) })
  await expect(files).toBeVisible()
  await page.waitForLoadState('networkidle')
  return (await files.locator('tbody tr td:first-child a').allInnerTexts()).map((t) => t.trim())
}

/** True when `names` holds a file named like `pattern`. */
export const hasFile = (names: string[], pattern: string) => names.some((n) => new RegExp(`^${escapeRegex(pattern)}`).test(n))
