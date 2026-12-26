// Views and dashboards people make and change for themselves.
import type { Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { createDashboard, createView } from '../../lib/admin/reports.ts'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { box, card, landed, settled } from '../../lib/ui/basics.ts'
import { openDashboard, tile, tileFigure } from '../../lib/ui/dashboards.ts'
import { openView, viewTotal } from '../../lib/ui/views.ts'

/** Opens the edit screen of the view or dashboard on screen. */
async function edit(page: Page, heading: string) {
  await page.getByRole('main').getByRole('link', { name: 'Edit', exact: true }).click()
  await expect(page.getByRole('heading', { level: 1, name: heading })).toBeVisible()
  await settled(page)
}

async function save(page: Page, back: RegExp) {
  await settled(page)
  await page.locator('.page-header').getByRole('button', { name: 'Save', exact: true }).click()
  await landed(page, () => page.waitForURL(back))
}

/** The numbers in one column of the open view, by its heading. */
async function numbersIn(page: Page, column: string): Promise<number[]> {
  const headings = (await page.locator('table thead th').allInnerTexts()).map((h) => h.trim().toLowerCase())
  const at = headings.findIndex((h) => h.startsWith(column.toLowerCase()))
  return page.locator('tbody tr').evaluateAll((rows, i) => rows.map((r) => Number(r.querySelectorAll('td')[i].textContent)), at)
}

When('I create a new view {string} of {object}, with the columns {string}', async ({ page, notes, model }, name: string, plural: string, columns: string) => {
  const object = model.spec.objects.find((o) => o.plural === plural)!
  await createView(page, { name: notes.text(name), object: object.apiName, columns: columns.split(', ') })
})

When('I create a new dashboard {string} with the big number {string} from the view {string}', async ({ page, notes }, name: string, title: string, view: string) => {
  await createDashboard(page, { name: notes.text(name), tiles: [{ view: notes.text(view), drawAs: 'Big number', title }] })
})

/** Notes how many of the records there now should be left: other scenarios
 *  may have added some. */
When('I edit the view {string} to keep records whose {string} is at least {int}', async ({ page, notes }, name: string, field: string, least: number) => {
  const view = notes.text(name)
  await openView(page, view)
  const numbers = await numbersIn(page, field)
  expect(numbers).toHaveLength(await viewTotal(page))
  notes.keep('kept', String(numbers.filter((n) => n >= least).length))
  await edit(page, 'Edit View')
  await expect(box(page, 'View name')).toHaveValue(view)
  const filters = card(page, 'Filters')
  await filters.getByRole('button', { name: 'Add filter' }).click()
  const row = filters.locator('.toolbar').first()
  await row.locator('select').nth(0).selectOption({ label: field })
  await row.locator('select').nth(1).selectOption({ label: 'at least' })
  await row.locator('input').fill(String(least))
  await box(page, 'Description').fill(`${field} of ${least} or more`)
  await save(page, /\/views\/[0-9A-Fa-f-]{36}$/)
  await openView(page, view)
})

Then('the view kept only the records with a {string} of at least {int}', async ({ page, notes }, field: string, least: number) => {
  const numbers = await numbersIn(page, field)
  expect(numbers).toHaveLength(Number(notes.text('{kept}')))
  expect(await viewTotal(page)).toBe(numbers.length)
  expect(Math.min(...numbers)).toBeGreaterThanOrEqual(least)
})

When('I edit the dashboard {string}:', async ({ page, notes }, name: string, table: DataTable) => {
  const changes = notes.values(table)
  await openDashboard(page, notes.text(name))
  await edit(page, 'Edit Dashboard')
  await expect(page.locator('.tile-editor')).toHaveCount(1)
  await box(page.locator('.tile-editor').first(), 'Title').fill(changes['Rename the first tile to'])
  await page.getByRole('button', { name: 'Add tile' }).click()
  const added = page.locator('.tile-editor').nth(1)
  await box(added, 'View').selectOption({ label: changes['From the view'] })
  await box(added, 'Draw it as').selectOption({ label: 'The view’s own table' })
  await box(added, 'Title').fill(changes['Add a table tile called'])
  await save(page, /\/dashboards\/[0-9A-Fa-f-]{36}$/)
})

Then('the {string} tile lists every one of these:', async ({ page, notes }, title: string, table: DataTable) => {
  for (const [text] of table.raw()) await expect(tile(page, title).getByText(notes.text(text), { exact: true })).toBeVisible()
})

When('I note the figure on the {string} tile', async ({ page, notes }, title: string) => {
  notes.keep('figure', String(await tileFigure(page, title)))
})

Then('the {string} tile shows the figure I noted', async ({ page, notes }, title: string) => {
  expect(await tileFigure(page, title)).toBe(Number(notes.text('{figure}')))
})
