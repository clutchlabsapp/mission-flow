// A view's filters on fields with choices, picked from a list rather than
// typed, and a view summarized by who owns its records.
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { createView } from '../../lib/admin/reports.ts'
import { open } from '../../lib/ui/basics.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'
import { says } from '../../lib/language.ts'

/** The value list beside a new filter, in the view builder. */
Then('a filter on the {object} field {string} that {string} offers:', async ({ page, model }, label: string, field: string, op: string, table: DataTable) => {
  await open(page, `/views/new?object=${model.object(label).apiName}`)
  await expect(page.locator('#view-source')).toBeVisible()
  await page.locator('#view-source').selectOption(model.object(label).apiName)
  const filters = page.locator('.card', { has: page.getByRole('button', { name: 'Add filter' }) })
  await filters.getByRole('button', { name: 'Add filter' }).click()
  const row = filters.locator('.toolbar').first()
  await row.getByRole('combobox', { name: 'Field' }).selectOption({ label: field })
  await row.getByRole('combobox', { name: 'Operator' }).selectOption({ label: op })
  const value = row.getByRole('combobox', { name: 'Value' })
  await expect(value, 'the value is picked from a list').toBeVisible()
  const offered = (await value.locator('option').allInnerTexts()).map((one) => one.trim()).filter((one) => one !== '—')
  // Yes and No are the app's words, read in either language.
  const want = table.raw().map(([one]) => one)
  expect(offered.length, `${offered.join(', ')} for ${want.join(', ')}`).toBe(want.length)
  want.forEach((one, i) => expect(says(offered[i], one) || offered[i] === one, `${offered[i]} is ${one}`).toBe(true))
  await checkA11y(page)
})

/** A table: Field, Operator and Value, as the builder words them. */
When('I make a view of {object} called {string}, showing {string}, where:', async ({ page, notes, model }, label: string, name: string, columns: string, table: DataTable) => {
  await createView(page, {
    name: notes.text(name), object: model.object(label).apiName, columns: columns.split(/,\s*/),
    filters: notes.rows(table).map((row) => ({ field: row.Field, op: row.Operator, value: row.Value })),
  })
})

When('I make a view of {object} called {string}, showing {string}, grouped by {string}, where:',
  async ({ page, notes, model }, label: string, name: string, columns: string, by: string, table: DataTable) => {
    await createView(page, {
      name: notes.text(name), object: model.object(label).apiName, columns: columns.split(/,\s*/), groupBy: [by],
      filters: notes.rows(table).map((row) => ({ field: row.Field, op: row.Operator, value: row.Value })),
    })
  })
