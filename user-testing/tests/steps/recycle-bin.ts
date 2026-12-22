// The administrator's recycle bin.
import type { Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { worded } from '../../lib/language.ts'
import { recycleBin, recycleBinSize } from '../../lib/ui/records.ts'

const deletes = (page: Page) => page.locator('table tbody tr')

When('I note how many deletes the recycle bin holds', async ({ page, notes }) => {
  notes.keep('deletes', String(await recycleBinSize(page)))
})

Then('the recycle bin holds as many deletes as before', async ({ page, notes }) => {
  expect(await recycleBinSize(page)).toBe(Number(notes.text('{deletes}')))
})

Then('the recycle bin starts with, newest first:', async ({ page, notes }, table: DataTable) => {
  const bin = await recycleBin(page)
  for (const [i, row] of notes.rows(table).entries()) {
    for (const [column, value] of Object.entries(row)) {
      await expect(bin.nth(i).locator(`td${worded('data-label', column)}`)).toHaveText(value)
    }
  }
})

When('I click {string} for {string} in the recycle bin', async ({ page, notes }, button: string, name: string) => {
  const bin = await recycleBin(page)
  page.once('dialog', (d) => d.accept())
  await bin.filter({ hasText: notes.text(name) }).getByRole('button', { name: button }).click()
})

Then('the recycle bin has {string} but not {string}', async ({ page, notes }, kept: string, gone: string) => {
  await expect(deletes(page).filter({ hasText: notes.text(gone) })).toHaveCount(0)
  await expect(deletes(page).filter({ hasText: notes.text(kept) })).toHaveCount(1)
})
