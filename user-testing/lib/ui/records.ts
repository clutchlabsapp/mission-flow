// Filling in and saving records the way staff do: the New and Edit screens,
// record lookups, repeating rows, and public forms (which use the same boxes).
import { type Locator, type Page, expect } from '@playwright/test'
import { escapeRegex, fieldBlock, landed, open } from './basics.ts'
import { checkA11y } from './accessibility.ts'
import { says, worded } from '../language.ts'

/** What goes in one box: text, a number, a tick, a choice's label, the
 *  labels to tick in a pick-several list, a record to find by typing, or
 *  rows for a repeating question. */
export type Value =
  | string | number | boolean
  | string[]
  | { find: string; pick?: string }
  | Record<string, Value>[]

/** Types `find` into a lookup and picks the match that reads `pick`. */
export async function lookUp(page: Page, input: Locator, find: string, pick = find) {
  await input.fill('')
  await input.pressSequentially(find, { delay: 20 })
  const match = input.locator('xpath=ancestor::div[contains(@class,"lookup")][1]')
    .locator('.lookup-results > div:not(.muted)', { hasText: new RegExp(`^\\s*${escapeRegex(pick)}(\\s·|\\s*$)`) }).first()
  await match.click()
  await expect(input).toHaveValue(new RegExp(escapeRegex(pick)))
  await input.blur()
}

/** Text for a box that takes more than text, as a feature's table writes it:
 *  "yes" or "no" for a tick, "Halal, Diabetic" for a pick-several list, a
 *  record's name for a lookup, and "Name: Ana, Age: 9; Name: Ben, Age: 12"
 *  for repeating rows. */
async function asValue(block: Locator, text: string): Promise<Value> {
  if (await block.locator('.repeat-input').count()) {
    return text.split(/;\s*/).map((row) => Object.fromEntries(row.split(/,\s*/).map((pair) => pair.split(/:\s*/) as [string, string])))
  }
  if (await block.locator('.lookup').count()) return { find: text }
  const ticks = await block.locator('input[type=checkbox]').count()
  if (ticks > 1) return text.split(/,\s*/)
  if (ticks) {
    expect(['yes', 'no'], 'a tick box takes yes or no').toContain(text)
    return text === 'yes'
  }
  return text
}

/** Fills each labelled box in `scope` (a record form, a public form, or one
 *  row of a repeating question). Labels are the ones on screen. */
export async function fill(page: Page, scope: Locator, values: Record<string, Value>) {
  for (const [label, given] of Object.entries(values)) {
    const block = fieldBlock(scope, label, true).first()
    await expect(block, `no box labelled "${label}"`).toBeVisible()
    const value = typeof given === 'string' ? await asValue(block, given) : given
    if (Array.isArray(value) && value.every((v) => typeof v === 'string')) {
      for (const label of value as string[]) await block.getByLabel(label, { exact: true }).check()
      continue
    }
    if (Array.isArray(value)) {
      const rows = block.locator('.repeat-row')
      for (const [i, row] of (value as Record<string, Value>[]).entries()) {
        if ((await rows.count()) <= i) await block.getByRole('button', { name: /^Add (a row|another)$/ }).click()
        await fill(page, rows.nth(i), row)
      }
      continue
    }
    const lookup = block.locator('.lookup input')
    if (typeof value === 'object') {
      await lookUp(page, lookup.first(), value.find, value.pick)
      continue
    }
    const select = block.locator('select')
    const tickBox = block.locator('input[type=checkbox]')
    if (await select.count()) await select.first().selectOption({ label: String(value) })
    else if (typeof value === 'boolean') await tickBox.first().setChecked(value)
    else await block.locator('input, textarea').first().fill(String(value))
  }
}

/** Waits for a record's page to draw after a save: the address changes
 *  first, and checking the screen sooner finds it half drawn. */
async function recordShown(page: Page) {
  await page.waitForLoadState('networkidle')
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
}

/** Creates a record from its object's New screen and returns its id. */
export async function newRecord(page: Page, object: string, values: Record<string, Value>): Promise<string> {
  await open(page, `/o/${object}/new`)
  const form = page.locator('form.record-form')
  await fill(page, form, values)
  await page.locator('.page-header').getByRole('button', { name: 'Save' }).click()
  await landed(page, () => page.waitForURL(new RegExp(`/o/${object}/[0-9A-Fa-f-]{36}$`)))
  await recordShown(page)
  await checkA11y(page)
  return page.url().split('/').pop()!
}

/** What one field's box holds on the Edit screen: the ways a record's page
 *  could write it, a tick, or the boxes in each repeating row. A field the app
 *  works out itself has none of these. */
interface Box { label: string; reads?: string[]; ticked?: boolean; rows?: Box[][] }

/** What a record's page shows for one field: its text, or each row's cells. */
interface Shown { label: string; text: string; rows?: string[][] }

/** Every box on the Edit screen, in the layout's order. */
const boxes = (page: Page): Promise<Box[]> => page.locator('form.record-form').evaluate((form) => {
  const tidy = (text: string) => text.replace(/\s+/g, ' ').trim()
  const read = (field: Element): Box => {
    const name = field.querySelector(':scope > label')!
    const label = tidy([...name.childNodes].filter((n) => n.nodeType === Node.TEXT_NODE).map((n) => n.textContent).join(' '))
    if (field.querySelector(':scope > output')) return { label }
    const repeat = field.querySelector(':scope > .repeat-input')
    if (repeat) {
      return { label, rows: [...repeat.querySelectorAll(':scope > .repeat-row')].map((row) => [...row.querySelectorAll('.field')].map(read)) }
    }
    const several = [...field.querySelectorAll<HTMLInputElement>(':scope > div > label > input[type=checkbox]')]
    if (several.length) {
      return { label, reads: [several.filter((one) => one.checked).map((one) => tidy(one.parentElement!.textContent!)).sort().join(', ') || '—'] }
    }
    const input = field.querySelector<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>('input, select, textarea')!
    if (input instanceof HTMLSelectElement) return { label, reads: [tidy(input.selectedOptions[0]?.textContent ?? '') || '—'] }
    if (input.type === 'checkbox') return { label, ticked: (input as HTMLInputElement).checked }
    if (!input.value) return { label, reads: ['—'] }
    if (input.type === 'datetime-local') return { label, reads: [tidy(new Date(input.value).toLocaleString())] }
    if (input.type === 'number') {
      const money = new Intl.NumberFormat(undefined, { style: 'currency', currency: 'USD' }).format(Number(input.value))
      return { label, reads: [String(Number(input.value)), `${Number(input.value)}%`, tidy(money)] }
    }
    return { label, reads: [tidy(input.value)] }
  }
  // Not the owner, which a record's page doesn't list with its fields, nor
  // the boxes inside a repeating row, which are read with their row.
  return [...form.querySelectorAll('.field')]
    .filter((field) => !field.querySelector('#record-owner') && !field.parentElement!.closest('.field')).map(read)
})

/** Every field a record's page shows, in the layout's order. */
const fieldsShown = (page: Page): Promise<Shown[]> => page.locator('main.content').evaluate((main) => {
  const tidy = (text: string | null) => (text ?? '').replace(/\s+/g, ' ').trim()
  return [...main.querySelectorAll('.card .grid > .field')].filter((field) => field.querySelector(':scope > label')).map((field) => {
    const name = field.querySelector(':scope > label')!
    const label = tidy([...name.childNodes].filter((n) => n.nodeType === Node.TEXT_NODE).map((n) => n.textContent).join(' '))
    const table = field.querySelector('table.repeat-rows')
    const rows = table ? [...table.querySelectorAll('tbody tr')].map((row) => [...row.querySelectorAll('td')].map((cell) => tidy(cell.textContent))) : undefined
    return { label, text: tidy(field.querySelector(':scope > div')?.textContent ?? ''), rows }
  })
})

/** Whether a box holds what the page shows. */
function agrees(box: Box, text: string, rows: string[][] = []): boolean {
  if (box.rows) {
    return box.rows.length === rows.length
      && box.rows.every((row, i) => row.length === rows[i].length && row.every((cell, j) => agrees(cell, rows[i][j])))
  }
  if (box.ticked !== undefined) return box.ticked ? says(text, 'Yes') : text === '—' || says(text, 'No')
  return !box.reads || box.reads.includes(text) || box.reads.includes(text.split(', ').sort().join(', '))
}

/** The fields whose box and page disagree, in words. Empty when all agree. */
function differences(held: Box[], page: Shown[]): string[] {
  return held.flatMap((box, i) => {
    const there = page[i]
    if (there?.label !== box.label) return [`the box "${box.label}" is where the page shows "${there?.label}"`]
    return agrees(box, there.text, there.rows) ? [] : [`${box.label}: the box holds ${JSON.stringify(box.rows ?? box.ticked ?? box.reads![0])}, the page shows "${there.text}"`]
  })
}

/** Changes a record from its Edit screen. On the way it checks every field,
 *  not only the ones changed: each box starts with what the record's page
 *  shows, and after saving the page shows the new values, with the fields
 *  nobody touched as they were. */
export async function editRecord(page: Page, object: string, id: string, values: Record<string, Value>) {
  await page.goto(`/o/${object}/${id}`)
  await recordShown(page)
  const before = await fieldsShown(page)
  await open(page, `/o/${object}/${id}/edit`)
  const start = await boxes(page)
  expect(start.length, 'boxes on the Edit screen').toBeGreaterThan(0)
  expect(differences(start, before), 'the Edit screen starts with what the record holds').toEqual([])

  await fill(page, page.locator('form.record-form'), values)
  const filled = await boxes(page)
  await page.locator('.page-header').getByRole('button', { name: 'Save' }).click()
  await landed(page, () => page.waitForURL(new RegExp(`/o/${object}/${id}$`)))
  await recordShown(page)

  const after = await fieldsShown(page)
  const changed = filled.filter((box, i) => JSON.stringify(box) !== JSON.stringify(start[i])).map((box) => box.label)
  expect(differences(filled, after), `after changing ${changed.join(', ') || 'nothing'}, the record holds what its boxes did`).toEqual([])
  await checkA11y(page)
}

/** What a record's page shows for a field, as text. */
export async function shown(page: Page, label: string): Promise<string> {
  return (await fieldBlock(page, label, true).first().locator('xpath=./div').innerText()).trim()
}

/** A member of the public fills in a form at /f/<slug> and sends it. */
export async function sendForm(page: Page, slug: string, answers: Record<string, Value>) {
  await open(page, `/f/${slug}`)
  const form = page.locator('form.card')
  await fill(page, form, answers)
  await form.locator('button[type=submit]').click()
  await landed(page, () => expect(page.locator('.thanks')).toBeVisible())
  await checkA11y(page)
}

/** Writes and sends an email from the record that is open, from its
 *  Emails card, and waits for it to show in the record's list. To starts
 *  with the record's address; `to` adds a typed one. Each of `cc` is a
 *  person found by typing part of their name, picked by their address. */
export async function emailFromRecord(page: Page, subject: string, message: string, more: { to?: string; cc?: { search: string; email: string }[] } = {}) {
  const emails = page.locator('.card', { has: page.locator('.section-title', { hasText: /^Emails/ }) })
  await emails.getByRole('button', { name: 'Write an email' }).click()
  // A box of chips is found by its input; `has` looks inside each box.
  const toBox = emails.locator('.recipients', { has: page.getByRole('combobox', { name: 'To', exact: true }) })
  const to = toBox.getByRole('combobox')
  if (more.to) {
    await to.fill(more.to)
    await to.press('Enter')
  }
  await expect(toBox.locator('.recipient').first()).toBeVisible()
  if (more.cc?.length) {
    await emails.getByRole('button', { name: 'Add Cc or Bcc' }).click()
    const ccBox = emails.locator('.recipients', { has: page.getByRole('combobox', { name: 'Cc', exact: true }) })
    const cc = ccBox.getByRole('combobox')
    for (const person of more.cc) {
      await cc.fill(person.search)
      await emails.getByRole('option', { name: new RegExp(escapeRegex(person.email), 'i') }).click()
      await expect(ccBox.locator(`.recipient[title="${person.email}" i]`)).toBeVisible()
    }
  }
  await emails.getByLabel('Subject').fill(subject)
  await emails.getByLabel('Message').fill(message)
  // The preview shows the words as they will be sent.
  await expect(emails.locator('.preview')).toContainText(message.split('\n')[0].replace(/[*_]/g, ''))
  await emails.getByRole('button', { name: 'Send' }).click()
  await landed(page, () => expect(emails.locator('.email-subject', { hasText: subject })).toBeVisible())
}

/** What an email listed on the open record says it was sent from and to,
 *  once opened: its From line and any Cc line. */
export async function sentEmail(page: Page, subject: string): Promise<{ from: string; cc: string }> {
  const emails = page.locator('.card', { has: page.locator('.section-title', { hasText: /^Emails/ }) })
  const row = emails.locator('.email', { has: page.locator('.email-subject', { hasText: subject }) }).first()
  await row.locator('.email-row').click()
  // Found by what they are, not their words, which are in the app's language.
  const from = row.locator('.email-open .email-from')
  await expect(from).toBeVisible()
  const cc = row.locator('.email-open .email-cc')
  return { from: await from.innerText(), cc: await cc.count() ? await cc.innerText() : '' }
}

/** The records listed under a related list on a record's page, such as a
 *  shift's "Shift Signups", as table rows, once the list has loaded. */
export async function related(page: Page, label: string): Promise<Locator> {
  const title = page.locator('.section-title', { hasText: new RegExp(`^\\s*${escapeRegex(label)} \\(\\d+\\)`) })
  await expect(title).toBeVisible()
  return page.locator('.card').filter({ has: title }).locator('tbody tr')
}

/** One row of a record's History, as the card reads it. */
export interface HistoryRow {
  /** When the change happened, in the browser's own format. */
  when: string
  /** What changed: a field's label, or Created, Deleted, Owner changed. */
  what: string
  from: string
  to: string
  /** Who made the change. */
  by: string
}

/** What a line says when it is not about one field. They read the same to a
 *  test in any language. */
const EVENTS = ['Created', 'Deleted', 'Owner changed']

/** A record's own History, newest change first, as the rows read on screen.
 *  One row per field a change touched, so a change that touched two fields
 *  is two rows; a create or a delete is one row holding a snapshot of the
 *  record as "label: value" pairs. A value that was blank reads as an em
 *  dash, and the date in `when` is the browser's own format, so tests
 *  compare the other four cells only. */
export async function history(page: Page): Promise<HistoryRow[]> {
  const title = page.locator('.section-title', { hasText: /^\s*History/ })
  await expect(title).toBeVisible()
  const rows = page.locator('.card').filter({ has: title }).locator('tbody tr')
  await expect(rows.first(), 'the history card').toBeVisible()
  const out: HistoryRow[] = []
  for (const row of await rows.all()) {
    const cell = (label: string) => row.locator(`td${worded('data-label', label)}`).innerText().then((text) => text.trim())
    const what = await cell('What')
    out.push({ when: await cell('When'), what: EVENTS.find((one) => says(what, one)) ?? what, from: await cell('From'), to: await cell('To'), by: await cell('By') })
  }
  return out
}

/** How many deletes the admin's Recycle Bin holds, none included: other
 *  tests in the same worker may have left some there. */
export async function recycleBinSize(page: Page): Promise<number> {
  await open(page, '/admin/recycle-bin')
  await expect(page.locator('h1')).toHaveText('Recycle Bin')
  const rows = page.locator('table tbody tr')
  await expect(rows.first().or(page.getByText('Nothing has been deleted.')), 'the recycle bin').toBeVisible()
  return rows.count()
}

/** The admin's Recycle Bin at /admin/recycle-bin: one row per delete, newest
 *  first, each offering Restore and Delete for good. */
export async function recycleBin(page: Page): Promise<Locator> {
  await open(page, '/admin/recycle-bin')
  await expect(page.locator('h1')).toHaveText('Recycle Bin')
  const rows = page.locator('table tbody tr')
  await expect(rows.first(), 'the recycle bin').toHaveCount(1)
  return rows
}
