// Public forms, as visitors fill them in, and the entries staff work through.
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { openRecord } from '../../lib/records.ts'
import { open } from '../../lib/ui/basics.ts'
import { entry, moveEntry, openEntries } from '../../lib/ui/entries.ts'
import { entryPdf, hasFile, openEntry, recordFiles, savePdfTo, tickedPdf } from '../../lib/ui/pdf.ts'
import { sendForm } from '../../lib/ui/records.ts'

When('I fill in the {string} form as a visitor:', async ({ asVisitor, notes, model }, form: string, table: DataTable) => {
  await asVisitor((tab) => sendForm(tab, model.form(form).slug, notes.values(table)))
})

When('I open the {string} entries', ({ page, notes }, form: string) => openEntries(page, notes.text(form)))

/** The newest entry that shows the person's first and last name. */
When("I open the {string} entry from {someone}", async ({ page, notes }, form: string, name: string) => {
  const p = notes.person(name)
  await openEntries(page, form)
  await openEntry(entry(page, p.first, p.last).first())
})

Then('the entry says {string}', async ({ page, notes }, text: string) => {
  await expect(page.locator('.answers')).toContainText(notes.text(text))
})

Then('the entry answers {string} with {string}', async ({ page }, question: string, answer: string) => {
  await expect(page.locator('dl.answers dt', { hasText: question }).locator('xpath=following-sibling::dd[1]')).toHaveText(answer)
})

When('I choose the status {string} for the {string} entry from {someone}', async ({ page, notes }, status: string, form: string, name: string) => {
  const p = notes.person(name)
  await openEntries(page, form)
  await moveEntry(entry(page, p.first, p.last).first(), status)
})

When('I choose the status {string} for the {string} entry with {string}', async ({ page, notes }, status: string, form: string, text: string) => {
  await openEntries(page, form)
  await moveEntry(entry(page, notes.text(text)).first(), status)
})

/** Its own page in the PDF, filed on the record, and still there after. */
When("I save the {string} entry from {someone} as a PDF in the files of the {object} {string}", async ({ page, notes, model }, form: string, name: string, label: string, record: string) => {
  const p = notes.person(name)
  await openEntries(page, form)
  await openEntry(entry(page, p.first, p.last).first())
  const pdf = await entryPdf(page)
  expect(pdf.filename).toMatch(new RegExp(`^${model.form(form).slug}-[0-9a-f]{8}\\.pdf$`, 'i'))
  expect(pdf.pages, 'an entry fits on one page').toBe(1)
  await savePdfTo(page, model.object(label).apiName, notes.text(record))
  notes.keep('pdf', pdf.filename)
})

Then('the PDF is in the files of the {object} {string}', async ({ page, notes, model }, label: string, record: string) => {
  await openRecord({ page, notes, model }, label, notes.text(record))
  // The record's file list fills in a moment after its page opens.
  await expect.poll(async () => hasFile(await recordFiles(page), notes.text('{pdf}')), { message: 'the PDF is in the files' }).toBe(true)
})

When('I save the {string} entries from {someone} and {someone} as one PDF', async ({ page, notes, model }, form: string, one: string, other: string) => {
  await openEntries(page, form, 'New')
  const rows = [one, other].map((name) => entry(page, notes.person(name).first, notes.person(name).last).first())
  const pdf = await tickedPdf(page, rows)
  expect(pdf.filename).toBe(`${model.form(form).slug}-${rows.length}-entries.pdf`)
  notes.keep('pages', String(pdf.pages))
})

Then('the PDF has {int} pages', ({ notes }, pages: number) => { expect(Number(notes.text('{pages}'))).toBe(pages) })

Then('the {string} form asks {string}', async ({ asVisitor, model }, form: string, question: string) => {
  await asVisitor(async (tab) => {
    await open(tab, `/f/${model.form(form).slug}`)
    await expect(tab.getByText(question)).toBeVisible()
  })
})

Then("the {string} form doesn't ask {string}", async ({ asVisitor, model }, form: string, question: string) => {
  await asVisitor(async (tab) => {
    await open(tab, `/f/${model.form(form).slug}`)
    await expect(tab.locator('form.card')).toBeVisible()
    await expect(tab.getByText(question)).toHaveCount(0)
  })
})
