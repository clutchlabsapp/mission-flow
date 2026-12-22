// Boxes that look up a record, and text typed in them that isn't one.
import type { Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { idOf } from '../../lib/records.ts'
import { fieldBlock, open } from '../../lib/ui/basics.ts'
import { fill, lookUp } from '../../lib/ui/records.ts'

const block = (page: Page, label: string) => fieldBlock(page.locator('form.record-form, form.card, #field-editor, .builder-edit'), label, true).first()
const box = (page: Page, label: string) => block(page, label).locator('.lookup input')

/** Typed as a person would, then they move on to the next box. */
async function typeOnly(page: Page, label: string, text: string) {
  await box(page, label).fill('')
  await box(page, label).pressSequentially(text, { delay: 20 })
  await expect(block(page, label).locator('.lookup-results')).toContainText('Nothing matches')
  await box(page, label).blur()
}

When('I open the {object} {string} to edit', async ({ page, notes, model }, label: string, name: string) => {
  await open(page, `/o/${model.object(label).apiName}/${await idOf({ page, notes, model }, label, notes.text(name))}/edit`)
  await expect(page.locator('form.record-form')).toBeVisible()
})

When('I enter {string} in the {string} box without picking a record', ({ page }, text: string, label: string) => typeOnly(page, label, text))

When('I choose {string} in the {string} box', ({ page }, record: string, label: string) => lookUp(page, box(page, label), record))

When('I clear the {string} box', async ({ page }, label: string) => {
  await expect(box(page, label)).not.toHaveValue('')
  await box(page, label).fill('')
  await box(page, label).blur()
})

Then('the {string} box says {string}', ({ page }, label: string, words: string) =>
  expect(block(page, label).getByRole('alert')).toContainText(words))

Then("the record isn't saved", async ({ page }) => {
  await page.waitForLoadState('networkidle')
  await expect(page).toHaveURL(/\/edit$/)
})

// ---------- a lookup's default value ----------

When('I edit the field {string} of the object {string}', async ({ page, model }, field: string, label: string) => {
  await open(page, `/admin/objects/${model.object(label).apiName}`)
  await page.locator('tr', { has: page.getByRole('cell', { name: field, exact: true }) }).getByRole('button', { name: 'Edit' }).click()
})

Then("the field isn't applied", ({ page }) => expect(page.locator('#field-editor')).toBeVisible())

Then('the field is applied', ({ page }) => expect(page.locator('#field-editor')).toHaveCount(0))

// ---------- on a public form ----------

/** On the second computer, so the page stays open for the next steps. */
When('I fill in the {string} form as a visitor, with {string} typed in the {string} box:', async ({ otherDesk, notes, model }, form: string, text: string, label: string, table: DataTable) => {
  await open(otherDesk, `/f/${model.form(form).slug}`)
  const sheet = otherDesk.locator('form.card')
  await fill(otherDesk, sheet, notes.values(table))
  await typeOnly(otherDesk, label, text)
  await sheet.locator('button[type=submit]').click()
})

Then("the visitor's {string} box says {string}, and nothing is sent", async ({ otherDesk }, label: string, words: string) => {
  await expect(block(otherDesk, label).getByRole('alert')).toContainText(words)
  await otherDesk.waitForLoadState('networkidle')
  await expect(otherDesk.locator('.thanks')).toHaveCount(0)
})

When("I clear the visitor's {string} box, and send the form", async ({ otherDesk }, label: string) => {
  await box(otherDesk, label).fill('')
  await otherDesk.locator('form.card button[type=submit]').click()
})

Then('the visitor is thanked', ({ otherDesk }) => expect(otherDesk.locator('.thanks')).toBeVisible())
