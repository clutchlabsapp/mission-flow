// New objects, lookups and roll-ups, made by a scenario in Setup.
import type { Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { addRollups, createObject, fillRollup, saveObject } from '../../lib/admin/objects.ts'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import type { Model } from '../../lib/models.ts'
import type { FieldSpec, RollupSpec } from '../../lib/spec.ts'
import { apiNameFrom, open } from '../../lib/ui/basics.ts'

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
