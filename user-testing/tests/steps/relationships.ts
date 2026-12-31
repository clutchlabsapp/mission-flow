// Relationships between two people: added from one person's page, and
// read on both, since MissionFlow saves the other side itself.
import type { Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { says, worded } from '../../lib/language.ts'
import type { Notes } from '../../lib/notes.ts'
import { deleteOpenRecord, idHere } from '../../lib/records.ts'
import { apiNameFrom, escapeRegex, fieldBlock, landed, open } from '../../lib/ui/basics.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'
import { addRollups, addToLayout, saveObject } from '../../lib/admin/objects.ts'
import { editRecord, fill, related } from '../../lib/ui/records.ts'

/** A relationship by the words a feature says it in: "{guardian} as
 *  {youth}'s Guardian". */
const named = (notes: Notes, related: string, of: string, type: string) =>
  `${notes.person(related).full} as ${notes.person(of).full}'s ${notes.text(type)}`

async function personPage(page: Page, notes: Notes, name: string) {
  const id = notes.idOf('Person', notes.person(name).full)
  expect(id, `the scenario has made {${name}}`).toBeTruthy()
  await open(page, `/o/person/${id}`)
  await expect(page.getByRole('heading', { level: 1, name: notes.person(name).full })).toBeVisible()
}

/** The Relationships card on the open person's page. */
const card = (page: Page) => page.locator('.card').filter({ has: page.locator('.section-title', { hasText: /^\s*Relationships \(\d+\)/ }) })

/** Starts a relationship from the Relationships list on {of}'s page, which
 *  fills in the person, and fills in the rest. */
async function startRelationship(page: Page, notes: Notes, related: string, of: string, type: string, more: Record<string, string> = {}) {
  await personPage(page, notes, of)
  await card(page).getByRole('link', { name: 'New' }).click()
  await page.waitForURL(/\/o\/relationship\/new\?person=/)
  const form = page.locator('form.record-form')
  await expect(form.locator('.lookup input').first(), 'the person is filled in').toHaveValue(new RegExp(escapeRegex(notes.person(of).full)))
  await fill(page, form, { 'Related Person': { find: notes.person(related).full }, Relationship: notes.text(type), ...more })
  await page.locator('.page-header').getByRole('button', { name: 'Save' }).click()
}

async function addRelationship(page: Page, notes: Notes, related: string, of: string, type: string, more: Record<string, string> = {}) {
  await startRelationship(page, notes, related, of, type, more)
  await landed(page, () => page.waitForURL(/\/o\/relationship\/[0-9A-Fa-f-]{36}$/))
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await checkA11y(page)
  notes.remember('Relationship', named(notes, related, of, type), idHere(page))
}

When("I add {someone} as {someone}'s {string}", ({ page, notes }, related: string, of: string, type: string) =>
  addRelationship(page, notes, related, of, type))

When("I add {someone} as {someone}'s {string}:", ({ page, notes }, related: string, of: string, type: string, table: DataTable) =>
  addRelationship(page, notes, related, of, type, notes.values(table)))

async function refused(page: Page, notes: Notes, related: string, of: string, type: string, why: string, more: Record<string, string> = {}) {
  await startRelationship(page, notes, related, of, type, more)
  await expect(page.locator('.alert.alert-danger, .invalid-feedback').filter({ hasText: notes.text(why) }).first()).toBeVisible()
  await expect(page).toHaveURL(/\/o\/relationship\/new/)
  await checkA11y(page)
}

Then("MissionFlow refuses {someone} as {someone}'s {string}, saying {string}",
  ({ page, notes }, related: string, of: string, type: string, why: string) => refused(page, notes, related, of, type, why))

Then("MissionFlow refuses {someone} as {someone}'s {string}, saying {string}:",
  ({ page, notes }, related: string, of: string, type: string, why: string, table: DataTable) =>
    refused(page, notes, related, of, type, why, notes.values(table)))

/** Their profile can read relationships but not add them. */
Then("I can't start a relationship from {someone}'s page", async ({ page, notes }, of: string) => {
  await personPage(page, notes, of)
  await expect(card(page)).toBeVisible()
  await expect(card(page).getByRole('link', { name: 'New' })).toHaveCount(0)
})

/** The rows of the Relationships list on {someone}'s page, in any order.
 *  Columns are the list's own: Related Person, Relationship, Active, Start
 *  Date. A person is written {name}; Active is Yes or No. */
Then("{someone}'s relationships read:", async ({ page, notes }, of: string, table: DataTable) => {
  const want = table.hashes().map((row) => Object.fromEntries(Object.entries(row).map(([column, cell]) => [column, notes.value(cell)])))
  await expect(async () => {
    await personPage(page, notes, of)
    const rows = await related(page, 'Relationships')
    await expect(rows).toHaveCount(want.length, { timeout: 2_000 })
    const read: Record<string, string>[] = []
    for (const row of await rows.all()) {
      const one: Record<string, string> = {}
      for (const column of Object.keys(want[0] ?? {})) one[column] = (await row.locator(`td${worded('data-label', column)}`).innerText()).trim()
      read.push(one)
    }
    const agree = (got: Record<string, string>, wanted: Record<string, string>) =>
      Object.entries(wanted).every(([column, value]) => column === 'Active' ? says(got[column], value) : got[column] === (value || '—'))
    for (const wanted of want) expect(read.some((got) => agree(got, wanted)), `a row ${JSON.stringify(wanted)} among ${JSON.stringify(read)}`).toBe(true)
  }).toPass({ timeout: 30_000 })
})

Then("{someone} has no relationships", async ({ page, notes }, of: string) => {
  await personPage(page, notes, of)
  await expect(await related(page, 'Relationships')).toHaveCount(0)
})

/** Opens one side, from the person's page, the way staff reach it. */
async function openSide(page: Page, notes: Notes, other: string, of: string, type?: string) {
  await personPage(page, notes, of)
  let rows = (await related(page, 'Relationships')).filter({ hasText: notes.person(other).full })
  if (type) rows = rows.filter({ has: page.locator(`td${worded('data-label', 'Relationship')}`, { hasText: new RegExp(`^\\s*${escapeRegex(type)}\\s*$`) }) })
  await expect(rows, 'one row to open').toHaveCount(1)
  await rows.first().getByRole('link', { name: 'View' }).click()
  await page.waitForURL(/\/o\/relationship\/[0-9A-Fa-f-]{36}$/)
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
}

When("I edit {someone}'s relationship to {someone}:", async ({ page, notes }, of: string, other: string, table: DataTable) => {
  await openSide(page, notes, other, of)
  await editRecord(page, 'relationship', idHere(page), notes.values(table))
})

When("I edit {someone}'s {string} relationship to {someone}:", async ({ page, notes }, of: string, type: string, other: string, table: DataTable) => {
  await openSide(page, notes, other, of, type)
  await editRecord(page, 'relationship', idHere(page), notes.values(table))
})

When("I delete {someone}'s relationship to {someone}", async ({ page, notes }, of: string, related: string) => {
  await openSide(page, notes, related, of)
  await deleteOpenRecord(page)
})

/** The Other Side on one side's page leads to the other side, whose own
 *  Other Side leads back, and the Edit screen doesn't let it be changed. */
Then("{someone}'s relationship to {someone} leads to its other side, which can't be changed by hand",
  async ({ page, notes }, of: string, related: string) => {
    await openSide(page, notes, related, of)
    const here = idHere(page)
    const other = fieldBlock(page, 'Other Side', true).getByRole('link')
    await expect(other).toBeVisible()
    await other.click()
    await page.waitForURL((url) => !url.pathname.endsWith(here))
    await expect(fieldBlock(page, 'Person', true).first()).toContainText(notes.person(related).full)
    const back = fieldBlock(page, 'Other Side', true).getByRole('link')
    await expect(back).toHaveAttribute('href', new RegExp(`${here}$`, 'i'))
    await open(page, `/o/relationship/${here}/edit`)
    const box = fieldBlock(page.locator('form.record-form'), 'Other Side', true).locator('input').first()
    await expect(box).toBeDisabled()
  })

/** Setup › Objects: a new choice for Relationship, and its reverse. */
async function addChoice(page: Page, notes: Notes, label: string, reverse: string, reverseLabel?: string) {
  await open(page, '/admin/objects/relationship')
  await page.locator('tr', { has: page.locator('td.muted', { hasText: /^type$/ }) }).getByRole('button', { name: 'Edit' }).click()
  const editor = page.locator('#field-editor')
  const add = async (value: string, text: string, back: string) => {
    await editor.getByRole('button', { name: 'Add value' }).click()
    const row = editor.locator('.toolbar').filter({ has: page.getByPlaceholder('reverse', { exact: true }) }).last()
    await row.getByPlaceholder('value', { exact: true }).fill(value)
    await row.getByPlaceholder('Label', { exact: true }).fill(text)
    await row.getByPlaceholder('reverse', { exact: true }).fill(back)
  }
  const value = notes.text(label).replace(/\W+/g, '')
  await add(value, notes.text(label), reverse === label ? value : notes.text(reverse).replace(/\W+/g, ''))
  if (reverseLabel) await add(notes.text(reverse).replace(/\W+/g, ''), notes.text(reverseLabel), value)
  await editor.getByRole('button', { name: 'Apply' }).click()
}

When('I add the relationship {string}, whose reverse is {string}, and save', async ({ page, notes }, label: string, reverse: string) => {
  await addChoice(page, notes, label, reverse, reverse)
  await saveObject(page)
})

Then('MissionFlow refuses the relationship {string} with no reverse, saying {string}', async ({ page, notes }, label: string, why: string) => {
  await addChoice(page, notes, label, '')
  await expect(saveObject(page)).rejects.toThrow(notes.text(why))
})

/** A roll-up on Person that counts one type of relationship while it lasts:
 *  on each person's side, through the Person lookup. */
When('I add a roll-up {string} to Person, counting their active {string} relationships', async ({ page, notes }, label: string, type: string) => {
  await addRollups(page, 'person', [{
    apiName: apiNameFrom(notes.text(label)), label: notes.text(label), type: 'rollup',
    rollup: { of: 'Relationships', via: 'Person', fn: 'Count', filters: [{ field: 'Relationship', op: 'equals', value: type }, { field: 'End Date', op: 'is blank' }] },
  }])
  await addToLayout(page, 'person', [notes.text(label)])
})
