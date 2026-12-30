// Records: made, changed, opened, checked and removed on their own screens.
import type { DataTable } from 'playwright-bdd'
import { Given, Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { create, deleteOpenRecord, fieldsRead, idHere, idOf, openRecord } from '../../lib/records.ts'
import { open, settled } from '../../lib/ui/basics.ts'
import { editRecord, emailFromRecord, history, related, sentEmail } from '../../lib/ui/records.ts'
import { search } from '../../lib/ui/search.ts'

Given('I create a new {object}:', async ({ page, notes, model }, label: string, table: DataTable) => {
  await create({ page, notes, model }, label, notes.values(table))
})

When('I create a new {object} for every one of these:', async ({ page, notes, model }, label: string, table: DataTable) => {
  for (const values of notes.rows(table)) await create({ page, notes, model }, label, values)
})

Then('MissionFlow refuses a new {object}, saying {string}:', async ({ page, notes, model }, label: string, why: string, table: DataTable) => {
  await expect(create({ page, notes, model }, label, notes.values(table))).rejects.toThrow(why)
})

When('I edit the {object} {string}:', async ({ page, notes, model }, label: string, name: string, table: DataTable) => {
  const id = await idOf({ page, notes, model }, label, notes.text(name))
  await editRecord(page, model.object(label).apiName, id, notes.values(table))
})

/** The first column names the record; the rest are its new values. */
When('I edit the {object} for every one of these:', async ({ page, notes, model }, label: string, table: DataTable) => {
  for (const { [label]: name, ...values } of notes.rows(table)) {
    await editRecord(page, model.object(label).apiName, await idOf({ page, notes, model }, label, name), values)
  }
})

When('I open the {object} {string}', async ({ page, notes, model }, label: string, name: string) => {
  await openRecord({ page, notes, model }, label, notes.text(name))
})

When('I remove the {object} {string}', async ({ page, notes, model }, label: string, name: string) => {
  await openRecord({ page, notes, model }, label, notes.text(name))
  await deleteOpenRecord(page)
})

When('I search the {string} list for {string}', async ({ page, notes }, _list: string, text: string) => {
  await page.getByRole('main').getByPlaceholder('Search…').fill(notes.text(text))
  await settled(page)
})

When('I click {string} in the list', async ({ page, notes }, name: string) => {
  await page.getByRole('main').getByRole('link', { name: notes.text(name) }).first().click()
  await expect(page.getByRole('heading', { level: 1, name: notes.text(name) })).toBeVisible()
  await settled(page)
})

When("I email {someone} from the open record, with the subject {string}", ({ page, notes }, name: string, subject: string) =>
  emailFromRecord(page, notes.text(subject), `Dear ${notes.person(name).first},\n\nThank you. We look forward to seeing you soon.`))

When("I email {someone} from the open record, with the subject {string}, copying {someone}",
  ({ page, notes }, name: string, subject: string, copied: string) => {
    const cc = notes.person(copied)
    return emailFromRecord(page, notes.text(subject), `Dear ${notes.person(name).first},\n\nThank you. We look forward to seeing you soon.`,
      { cc: [{ search: cc.last, email: cc.email }] })
  })

Then("the email {string} on the open record was copied to {someone}", async ({ page, notes }, subject: string, copied: string) => {
  const { cc } = await sentEmail(page, notes.text(subject))
  expect(cc.toLowerCase()).toContain(notes.person(copied).email.toLowerCase())
})

Then('the list has {int} record(s)', async ({ page }, count: number) => {
  await expect(page.getByText(new RegExp(`^${count} records?$`))).toBeVisible()
})

/** Read again until it is right, as roll-ups follow a moment after a save. */
Then('the {object} {string} shows:', async ({ page, notes, model }, label: string, name: string, table: DataTable) => {
  await expect(async () => {
    await openRecord({ page, notes, model }, label, notes.text(name))
    await fieldsRead(page, notes.values(table))
  }).toPass({ timeout: 30_000 })
})

Then('the record shows:', async ({ page, notes }, table: DataTable) => {
  // Its Edit screen has the same labels, and stays up until a save lands.
  await expect(page.locator('form.record-form')).toHaveCount(0)
  await fieldsRead(page, notes.values(table))
})

Then('search finds {int} {object} called {string}', async ({ page, notes, model }, count: number, label: string, name: string) => {
  // An email is filed as an Interaction a moment after it is sent.
  await expect(async () => {
    const found = await search(page, notes.text(name), model.object(label).plural)
    await expect(found.filter({ hasText: notes.text(name) })).toHaveCount(count, { timeout: 1_000 })
  }).toPass({ timeout: 30_000 })
})

/** No search row, and its address refuses. */
Then("I can't find or open the {object} {string}", async ({ page, notes, model }, label: string, name: string) => {
  const id = notes.idOf(label, notes.text(name))
  expect(id, `the scenario has seen the ${label} "${notes.text(name)}"`).toBeTruthy()
  const { apiName, plural } = model.object(label)
  expect(await (await search(page, notes.text(name), plural)).count(), `search finds no ${notes.text(name)}`).toBe(0)
  await open(page, `/o/${apiName}/${id}`)
  await expect(page.locator('.alert.alert-danger')).toContainText('You do not have access')
  await expect(page.getByRole('heading', { level: 1, name: notes.text(name) })).toHaveCount(0)
})

Then('the {object} {string} has no page any more', async ({ page, notes, model }, label: string, name: string) => {
  await open(page, `/o/${model.object(label).apiName}/${notes.idOf(label, notes.text(name))}`)
  await expect(page.locator('.alert.alert-danger')).toHaveText('Record not found')
})

Then('I can edit the open record but not delete it', async ({ page }) => {
  await expect(page.getByRole('link', { name: 'Edit' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Delete', exact: true })).toHaveCount(0)
})

Then('its {string} list has {int} row(s) with {string}', async ({ page, notes }, list: string, count: number, text: string) => {
  await expect((await related(page, list)).filter({ hasText: notes.value(text) })).toHaveCount(count)
})

/** Opens one of the rows and removes that record, leaving the others. */
When('I remove the first {string} row with {string}', async ({ page, notes }, list: string, text: string) => {
  const here = page.url()
  await (await related(page, list)).filter({ hasText: notes.value(text) }).first().getByRole('link', { name: 'View' }).click()
  await page.waitForURL((url) => url.href !== here)
  expect(idHere(page)).toMatch(/^[0-9A-Fa-f-]{36}$/)
  await deleteOpenRecord(page)
})

Then('its history reads, newest first:', async ({ page, notes }, table: DataTable) => {
  const lines = await history(page)
  const read = lines.map(({ what, from, to, by }) => ({ What: what, From: from, To: to, By: by }))
  const want = notes.rows(table)
  expect(read.map((line) => line.What)).toEqual(want.map((line) => line.What))
  for (const [i, line] of want.entries()) {
    for (const [column, value] of Object.entries(line)) {
      // A record's first line holds a snapshot of it, too long to write out.
      if (value) expect(read[i][column as keyof (typeof read)[0]], `${line.What}: ${column}`).toContain(value)
    }
  }
})
