// Two people change one record at once: the admin works at `otherDesk`
// while the person at `page` saves first.
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { idOf } from '../../lib/records.ts'
import { ADMIN } from '../../lib/server.ts'
import { fieldBlock, open, signIn } from '../../lib/ui/basics.ts'

const panel = (desk: import('@playwright/test').Page) => desk.getByRole('alert').filter({ has: desk.locator('table') })

When('the admin opens the {object} {string} to edit at the other desk', async ({ page, otherDesk, notes, model }, label: string, name: string) => {
  const id = await idOf({ page, notes, model }, label, notes.text(name))
  await signIn(otherDesk, ADMIN.email, ADMIN.password)
  await open(otherDesk, `/o/${model.object(label).apiName}/${id}/edit`)
  await expect(otherDesk.locator('form.record-form')).toBeVisible()
})

When('the admin changes {string} to {string} at the other desk and saves', async ({ otherDesk, notes }, field: string, value: string) => {
  await fieldBlock(otherDesk.locator('form.record-form'), field, true).first().locator('input').first().fill(notes.text(value))
  await otherDesk.locator('.page-header').getByRole('button', { name: 'Save' }).click()
})

Then('the admin is told someone else changed the same fields first:', async ({ otherDesk, notes }, table: DataTable) => {
  await expect(panel(otherDesk)).toBeVisible()
  await expect(otherDesk).toHaveURL(/\/edit$/)
  const rows = panel(otherDesk).locator('tbody tr')
  const want = notes.rows(table)
  await expect(rows).toHaveCount(want.length)
  for (const [i, row] of want.entries()) {
    await expect(rows.nth(i).locator('td')).toHaveText(Object.values(row).map(String))
  }
})

Then("the admin's save goes through", async ({ otherDesk }) => {
  await otherDesk.waitForURL((url) => !url.pathname.endsWith('/edit'))
  await expect(panel(otherDesk)).toHaveCount(0)
})

When('the admin saves theirs over mine', async ({ otherDesk }) => {
  await panel(otherDesk).getByRole('button', { name: 'Save mine over theirs' }).click()
  await otherDesk.waitForURL((url) => !url.pathname.endsWith('/edit'))
})

When('the admin drops theirs and takes mine', async ({ otherDesk }) => {
  await panel(otherDesk).getByRole('button', { name: 'Drop mine and use theirs' }).click()
  await expect(panel(otherDesk)).toHaveCount(0)
})

Then("the admin's form holds {string} in {string}", async ({ otherDesk, notes }, value: string, field: string) => {
  await expect(fieldBlock(otherDesk.locator('form.record-form'), field, true).first().locator('input').first()).toHaveValue(notes.text(value))
})
