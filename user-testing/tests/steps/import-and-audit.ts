// Bringing in a spreadsheet, and the audit log's line for it.
import type { Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import type { Notes } from '../../lib/notes.ts'
import { idHere } from '../../lib/records.ts'
import { ADMIN } from '../../lib/server.ts'
import { landed, open, settled } from '../../lib/ui/basics.ts'
import { said } from '../../lib/language.ts'

const csv = (rows: string[][]) =>
  Buffer.from(rows.map((r) => r.map((v) => `"${v.replaceAll('"', '""')}"`).join(',')).join('\r\n'))

/** The table is the file. "id of {ana}" is a record's id, noted earlier. */
When('I choose the file {string} to import as {string}:', async ({ page, notes }, name: string, object: string, table: DataTable) => {
  const rows = table.raw().map((row) => row.map((cell) =>
    cell.startsWith('id of ') ? notes.idOf('Person', notes.text(cell.slice('id of '.length)))! : notes.value(cell)))
  await open(page, '/admin/import')
  await page.locator('#import-object').selectOption({ label: object })
  await page.locator('#import-file').setInputFiles({ name: notes.text(name), mimeType: 'text/csv', buffer: csv(rows) })
  await expect(page.getByText(`${rows.length - 1} rows to import`)).toBeVisible()
  await expect(page.getByText(`${rows[0].length} of ${rows[0].length} columns mapped`)).toBeVisible()
})

Then('the import says {string}', async ({ page }, words: string) => {
  await expect(page.locator('.alert').filter({ hasText: words })).toBeVisible()
  await settled(page)
})

/** Each part of what an import did, such as "1 created", in its result. */
Then('the import says {string} and {string}', async ({ page }, one: string, other: string) => {
  const result = page.locator('.alert').filter({ hasText: said(one) })
  await expect(result).toContainText(said(other))
  await settled(page)
})

/** Lines count from the headings, as a spreadsheet's do. */
Then('the import stopped only at line {int}, on {string}', async ({ page, notes }, line: number, words: string) => {
  const problem = page.locator('table', { hasText: 'What stopped it' }).locator('tbody tr')
  await expect(problem).toHaveCount(1)
  await expect(problem.locator('td').first()).toHaveText(String(line))
  await expect(problem).toContainText(notes.text(words))
})

When('I note the ids of {someone}, {someone} and {someone} from the People list', ({ page, notes }, ...names: string[]) => noteIds(page, notes, names))
When('I note the ids of {someone} and {someone} from the People list', ({ page, notes }, ...names: string[]) => noteIds(page, notes, names))

/** Opens each person from the People list and remembers their record's id. */
async function noteIds(page: Page, notes: Notes, names: string[]) {
  for (const { full, last } of names.map((name) => notes.person(name))) {
    await open(page, '/o/person')
    await page.getByRole('main').getByPlaceholder('Search…').fill(last)
    await expect(page.locator('tbody tr', { hasText: full })).toHaveCount(1)
    await settled(page)
    await page.getByRole('main').locator('tbody').getByRole('link', { name: full }).first().click()
    await page.waitForURL(/\/o\/person\/[0-9A-Fa-f-]{36}$/)
    notes.remember('Person', full, idHere(page))
  }
}

Then('the audit log has {int} line(s) with {string}, by the admin', async ({ page, notes }, count: number, words: string) => {
  await landed(page, () => expect(page.locator('tbody tr').first()).toBeVisible())
  await expect(page.locator('tbody tr', { hasText: notes.text(words) }).filter({ hasText: ADMIN.email })).toHaveCount(count)
})

When('I choose to see only sign-ins in the audit log', async ({ page }) => {
  await page.locator('#audit-action').selectOption('auth')
  await expect(page.locator('tbody tr', { hasText: 'Signed in' }).first()).toBeVisible()
  await settled(page)
})
