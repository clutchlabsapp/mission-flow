// New objects, lookups and roll-ups, made by a scenario in Setup.
import type { Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { addRollups, createObject, fillRollup, saveObject } from '../../lib/admin/objects.ts'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import type { Model } from '../../lib/models.ts'
import type { FieldSpec, RollupSpec } from '../../lib/spec.ts'
import { apiNameFrom, open, settled } from '../../lib/ui/basics.ts'

When(/^I create a new object, "([^"]+)", with a name and nothing else$/, async ({ page, model }, label: string) => {
  const object = { apiName: apiNameFrom(label), label, plural: `${label}s` }
  await createObject(page, { ...object, fields: [] })
  model.add(object)
})

/** Adds the fields. A new object's page shows them until someone changes
 *  its layout. */
const add = (page: Page, model: Model, label: string, fields: FieldSpec[]) => addRollups(page, model.object(label).apiName, fields)

/** One lookup a row: its label, and the object it looks up. */
When('I add these lookups to the object {string}:', ({ page, model }, label: string, table: DataTable) =>
  add(page, model, label, table.hashes().map((row) => ({
    apiName: apiNameFrom(row.Lookup), label: row.Lookup, type: 'reference', referenceTo: model.object(row['Looks up']).apiName,
  }))))

When('I add these fields to the object {string}:', ({ page, model }, label: string, table: DataTable) =>
  add(page, model, label, table.hashes().map((row) => ({ apiName: apiNameFrom(row.Label), label: row.Label, type: row.Type as FieldSpec['type'] }))))

/** A field's row on its object's screen in Setup, by its API name. */
const fieldRow = (page: Page, apiName: string) => page.locator('tbody tr', { has: page.getByRole('cell', { name: apiName, exact: true }) })

Then('the object is locked, as part of the plugin {string}', async ({ page }, plugin: string) => {
  await expect(page.locator('.alert-secondary')).toContainText(`This object came with the plugin ${plugin}`)
  await expect(page.locator('#object-label')).toBeDisabled()
})

Then('the field {string} is locked, as part of the plugin {string}', async ({ page }, field: string, plugin: string) => {
  await expect(fieldRow(page, field)).toContainText(`Part of ${plugin}`)
  await expect(fieldRow(page, field).getByRole('button')).toHaveCount(0)
})

Then('the field {string} can be edited', ({ page }, field: string) =>
  expect(fieldRow(page, field).getByRole('button', { name: 'Edit' })).toBeVisible())

When('I click {string} for the field {string}', ({ page }, button: string, field: string) =>
  fieldRow(page, field).getByRole('button', { name: button }).click())

/** Clearing the way for a plugin, the app must not suggest a name. */
When('I enter the new API name {string}', async ({ page }, name: string) => {
  const box = page.getByLabel('New API name')
  if (await page.locator('.update-problem').count()) await expect(box, 'nothing is suggested').toHaveValue('')
  await box.fill(name)
  await settled(page)
})

When('I remove the field {string}, and confirm that {string} loses its values', async ({ page }, field: string, label: string) => {
  let asked = ''
  page.once('dialog', (dialog) => {
    asked = dialog.message()
    return dialog.accept()
  })
  await fieldRow(page, field).getByRole('button', { name: 'Remove' }).click()
  expect(asked, 'the warning').toContain(label)
  await saveObject(page)
})

const rollups = (table: DataTable): FieldSpec[] => table.hashes().map((row) => ({
  apiName: apiNameFrom(row['Roll-up']), label: row['Roll-up'], type: 'rollup',
  rollup: { of: row.Of, via: row.Through || undefined, fn: row.Takes as RollupSpec['fn'], field: row.Field || undefined, by: row['Latest by'] || undefined },
}))

When('I add these roll-ups to the object {string}:', ({ page, model }, label: string, table: DataTable) =>
  add(page, model, label, rollups(table)))

/** The save is refused, and the message names the roll-ups in the loop. */
Then('MissionFlow refuses to change a roll-up on the object {string}, saying {string}:', async ({ page, model }, label: string, why: string, table: DataTable) => {
  await open(page, `/admin/objects/${model.object(label).apiName}`)
  for (const field of rollups(table)) {
    await page.locator('tr', { has: page.getByRole('cell', { name: field.label, exact: true }) }).getByRole('button', { name: 'Edit' }).click()
    const editor = page.locator('#field-editor')
    await fillRollup(page, editor, field.rollup!)
    await editor.getByRole('button', { name: 'Apply' }).click()
  }
  await expect(saveObject(page)).rejects.toThrow(why)
})
