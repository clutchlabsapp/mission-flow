// Fewer steps in Setup and data entry: the cursor on a new record, the page
// a link opens, the order of picklist choices and layout sections, the field
// editor beside the field list, and an export imported back by its IDs.
import { readFileSync } from 'node:fs'
import { type Locator, type Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import type { Notes } from '../../lib/notes.ts'
import { saveObject } from '../../lib/admin/objects.ts'
import { box, card, escapeRegex, fieldBlock, landed, open, settled } from '../../lib/ui/basics.ts'
import { openView } from '../../lib/ui/views.ts'
import { says } from '../../lib/language.ts'

/** Reads a CSV as the app writes it: every cell quoted, rows on \r\n. */
export function readCsv(text: string): string[][] {
  const rows: string[][] = []
  let row: string[] = []
  let cell = ''
  let quoted = false
  const body = text.replace(/^\ufeff/, '')
  for (let i = 0; i < body.length; i++) {
    const c = body[i]
    if (quoted) {
      if (c !== '"') cell += c
      else if (body[i + 1] === '"') { cell += '"'; i++ }
      else quoted = false
    } else if (c === '"') quoted = true
    else if (c === ',') { row.push(cell); cell = '' }
    else if (c === '\n') { row.push(cell); rows.push(row); row = []; cell = '' }
    else if (c !== '\r') cell += c
  }
  if (cell || row.length) { row.push(cell); rows.push(row) }
  return rows
}

const toCsv = (rows: string[][]) =>
  Buffer.from(rows.map((r) => r.map((v) => `"${v.replaceAll('"', '""')}"`).join(',')).join('\r\n'))

/** The file a scenario exported, and the rows it kept, until it imports them. */
const exported = new WeakMap<Notes, { name: string; rows: string[][] }>()

const objectRow = (page: Page, apiName: string) =>
  page.locator('tr', { has: page.locator('td.muted', { hasText: new RegExp(`^${escapeRegex(apiName)}$`) }) })

async function newForm(page: Page, apiName: string) {
  await open(page, `/o/${apiName}/new`)
  await expect(page.locator('form.record-form')).toBeVisible()
}

When('I start a new {object}', async ({ page, model }, label: string) => {
  await newForm(page, model.object(label).apiName)
})

Then('the cursor is in the {string} box', async ({ page }, label: string) => {
  await expect(box(page.locator('form.record-form'), label)).toBeFocused()
})

Then('Owner comes after every other box on the form', async ({ page }) => {
  const fields = page.locator('form.record-form .field')
  await expect(fields.last().locator('#record-owner')).toBeVisible()
  expect(await fields.count(), 'the form has fields as well as Owner').toBeGreaterThan(1)
})

const scrolled = (page: Page) => page.evaluate(() => window.scrollY)

When('I scroll to the bottom of the Objects list in Setup, on a short window', async ({ page }) => {
  const size = page.viewportSize()!
  await page.setViewportSize({ width: size.width, height: 360 })
  await open(page, '/admin/objects')
  await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))
  await expect.poll(() => scrolled(page), { message: 'the list is long enough to scroll' }).toBeGreaterThan(100)
})

When("I follow the last object's link", async ({ page }) => {
  const from = new URL(page.url()).pathname
  // Whatever the last row links to: its object, in Setup.
  await page.getByRole('main').locator('tbody tr').last().getByRole('link').first().click()
  await page.waitForURL((url) => url.pathname !== from)
  await settled(page)
})

Then('the new page is at its top', async ({ page }) => {
  await expect.poll(() => scrolled(page)).toBe(0)
})

When('I go back', async ({ page }) => {
  await page.goBack()
  await settled(page)
})

Then('the Objects list is scrolled down where I left it', async ({ page }) => {
  expect(new URL(page.url()).pathname).toBe('/admin/objects')
  await expect.poll(() => scrolled(page)).toBeGreaterThan(100)
})

When('I edit the field {string} on the {string} object', async ({ page, model }, field: string, label: string) => {
  const object = model.object(label)
  await open(page, `/admin/objects/${object.apiName}`)
  const fields = 'fields' in object ? (object.fields as { apiName: string; label: string }[]) : []
  const apiName = fields.find((f) => f.label === field)?.apiName
  expect(apiName, `${label} has a field ${field}`).toBeTruthy()
  await objectRow(page, apiName!).getByRole('button', { name: 'Edit' }).click()
  await expect(box(page.locator('#field-editor'), 'Label')).toHaveValue(field)
})

/** Side by side means the editor starts right of the list's middle, and the
 *  two overlap from top to bottom. */
async function besideOrUnder(list: Locator, editor: Locator, wide: boolean) {
  const a = (await list.boundingBox())!
  const b = (await editor.boundingBox())!
  if (wide) {
    expect(b.x, 'the editor is to the right of the list').toBeGreaterThan(a.x + a.width / 2)
    expect(b.y, 'the editor starts beside the list, not below it').toBeLessThan(a.y + a.height)
  } else {
    expect(b.y, 'the editor is under the list').toBeGreaterThanOrEqual(a.y + a.height - 1)
  }
}

Then('the field editor sits beside the list of fields on a wide screen, or under it on a narrow one', async ({ page }) => {
  const editor = page.locator('#field-editor')
  const list = page.locator('.field-split-list')
  await besideOrUnder(list, editor, (page.viewportSize()?.width ?? 1280) >= 1200)
  // The row being edited is marked, so the eye finds it in the list.
  await expect(list.locator('tr[aria-current="true"]')).toHaveCount(1)
})

When('I move the choice {string} to the top, then apply and save the object', async ({ page }, choice: string) => {
  const editor = page.locator('#field-editor')
  const up = editor.getByRole('button', { name: `Move ${choice} up` })
  // Up until it's first, where the button turns off.
  for (let i = 0; i < 50 && await up.isEnabled(); i++) await up.click()
  await expect(up).toBeDisabled()
  await editor.getByRole('button', { name: 'Apply' }).click()
  await expect(editor).toHaveCount(0)
  await saveObject(page)
})

Then('a new {object} offers these {string} choices, in order:', async ({ page, model }, label: string, field: string, table: DataTable) => {
  await newForm(page, model.object(label).apiName)
  const options = box(page.locator('form.record-form'), field).locator('option')
  const shown = (await options.allInnerTexts()).map((text) => text.trim())
  // The first entry is the empty choice, which says nothing is picked.
  expect(shown.filter((text) => table.raw().some(([want]) => want === text))).toEqual(table.raw().map(([want]) => want))
  expect(shown.indexOf(table.raw()[0][0]), 'the first choice comes before every other').toBeLessThanOrEqual(1)
})

/** A pick-several field's tick boxes, by their labels, in order. */
Then('a new {object} offers these {string} ticks, in order:', async ({ page, model }, label: string, field: string, table: DataTable) => {
  await newForm(page, model.object(label).apiName)
  const ticks = fieldBlock(page.locator('form.record-form'), field, true).locator('label:has(input[type=checkbox])')
  expect((await ticks.allInnerTexts()).map((text) => text.trim())).toEqual(table.raw().map(([want]) => want))
})

async function openLayout(page: Page, apiName: string) {
  await open(page, `/admin/objects/${apiName}/layout`)
  await expect(page.locator('.page-header').getByRole('button', { name: 'Save layout' })).toBeVisible()
}

async function saveLayout(page: Page) {
  await page.locator('.page-header').getByRole('button', { name: 'Save layout' }).click()
  await landed(page, () => expect(page.locator('.alert-primary', { hasText: 'Layout saved' })).toBeVisible())
}

const sectionTitles = (page: Page) => page.getByRole('textbox', { name: 'Section title' })
/** A section's card in the layout builder, by the title typed in it. */
const sectionCard = (page: Page, title: string) => page.locator('.card').filter({
  has: page.getByRole('button', { name: `Move the ${title} section up` }).or(page.getByRole('button', { name: `Move the ${title} section down` })),
})
const fieldRow = (scope: Locator, field: string) => scope.locator('tr').filter({ hasText: new RegExp(`^\\s*${escapeRegex(field)} \\(`) })
const addToSection = (scope: Locator, field: string) => scope.getByRole('combobox', { name: 'Field to add' }).selectOption({ label: field })

When('I move {string} into a new section {string} on the {string} layout, move the section to the top, and save', async ({ page, notes, model }, field: string, name: string, label: string) => {
  await openLayout(page, model.object(label).apiName)
  const title = notes.text(name)
  await fieldRow(page.locator('.card'), field).getByRole('button', { name: '×' }).click()
  await page.getByRole('button', { name: 'Add section' }).click()
  await sectionTitles(page).last().fill(title)
  await addToSection(sectionCard(page, title), field)
  await expect(fieldRow(sectionCard(page, title), field)).toHaveCount(1)
  const up = page.getByRole('button', { name: `Move the ${title} section up` })
  for (let i = 0; i < 20 && await up.isEnabled(); i++) await up.click()
  await expect(up).toBeDisabled()
  await expect(sectionTitles(page).first()).toHaveValue(title)
  await saveLayout(page)
})

When('I put {string} back in the first section of the {string} layout, remove the section {string}, and save', async ({ page, notes, model }, field: string, label: string, name: string) => {
  await openLayout(page, model.object(label).apiName)
  await sectionCard(page, notes.text(name)).getByRole('button', { name: 'Remove section' }).click()
  await addToSection(page.locator('.card').first(), field)
  await saveLayout(page)
})

Then("a new {object}'s form starts with the section {string}, holding {string}", async ({ page, notes, model }, label: string, name: string, field: string) => {
  await newForm(page, model.object(label).apiName)
  const first = page.locator('form.record-form > div').first()
  await expect(first.locator('.section-title')).toHaveText(notes.text(name))
  await expect(box(first, field)).toBeVisible()
})

Then("a new {object}'s form has no section {string}, and still has {string}", async ({ page, notes, model }, label: string, name: string, field: string) => {
  await newForm(page, model.object(label).apiName)
  await expect(page.locator('form.record-form .section-title', { hasText: notes.text(name) })).toHaveCount(0)
  await expect(box(page.locator('form.record-form'), field)).toBeVisible()
})

When('I export the {string} view', async ({ page, notes }, name: string) => {
  await openView(page, name)
  const [download] = await Promise.all([page.waitForEvent('download'), page.getByRole('button', { name: 'Export CSV' }).click()])
  const path = await download.path()
  exported.set(notes, { name: download.suggestedFilename(), rows: readCsv(readFileSync(path, 'utf8')) })
})

Then('the export starts with the column {string}', ({ notes }, column: string) => {
  const file = exported.get(notes)
  expect(file, 'a view was exported').toBeTruthy()
  expect(says(file!.rows[0][0], column), `the first column is ${file!.rows[0][0]}`).toBe(true)
  // Each row's first cell is its record's ID.
  for (const row of file!.rows.slice(1)) expect(row[0]).toMatch(/^[0-9A-F]{8}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{12}$/i)
})

When('I keep only the exported rows for {string} and {string}, with {string} changed to {string}', ({ notes }, a: string, b: string, column: string, value: string) => {
  const file = exported.get(notes)!
  const [heading, ...rows] = file.rows
  const at = heading.indexOf(column)
  expect(at, `the export has a ${column} column`).toBeGreaterThan(-1)
  const names = [notes.value(a), notes.value(b)]
  const kept = rows.filter((row) => names.includes(row[1]))
  expect(kept.map((row) => row[1]).sort(), 'both households are in the export').toEqual([...names].sort())
  for (const row of kept) row[at] = value
  file.rows = [heading, ...kept]
})

When('I import the changed rows as {string}, with {string} mapped to the record\'s ID', async ({ page, notes }, object: string, column: string) => {
  const file = exported.get(notes)!
  await open(page, '/admin/import')
  await page.locator('#import-object').selectOption({ label: object })
  await page.locator('#import-file').setInputFiles({ name: file.name, mimeType: 'text/csv', buffer: toCsv(file.rows) })
  await expect(page.getByText(`${file.rows.length - 1} rows to import`)).toBeVisible()
  await expect(page.getByText(`${file.rows[0].length} of ${file.rows[0].length} columns mapped`)).toBeVisible()
  // The app maps the ID heading for you, and says what it does.
  // The heading is in the words of the app's language when it was exported.
  const heading = file.rows[0].find((one) => says(one, column))
  expect(heading, `the file has a ${column} column`).toBeTruthy()
  await expect(page.getByRole('combobox', { name: `Field for the column ${heading}` })).toHaveValue('id')
  await expect(page.locator('.alert-primary', {
    hasText: 'Rows with a record ID update that record. Rows with a blank ID add new records, or update the record they match below.',
  })).toBeVisible()
  await page.getByRole('button', { name: 'Import', exact: true }).click()
})

/** Setup › Objects: one more choice at the end of a picklist, saved. */
When('I add the choice {string} to the {string} field on the {string} object', async ({ page, notes, model }, choice: string, field: string, label: string) => {
  await open(page, `/admin/objects/${model.object(label).apiName}`)
  await page.locator('tbody tr', { has: page.getByRole('cell', { name: field, exact: true }) }).getByRole('button', { name: 'Edit' }).click()
  const editor = page.locator('#field-editor')
  await editor.getByRole('button', { name: 'Add value' }).click()
  const row = editor.locator('.toolbar', { has: page.getByPlaceholder('value', { exact: true }) }).last()
  await row.getByPlaceholder('value', { exact: true }).fill(notes.text(choice))
  await row.getByPlaceholder('Label', { exact: true }).fill(notes.text(choice))
  await editor.getByRole('button', { name: 'Apply' }).click()
  await saveObject(page)
})
