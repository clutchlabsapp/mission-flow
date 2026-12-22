// Records as a feature names them: by object and name. A record the
// scenario made or opened is found again by its address; others by search.
import { type Page, expect } from '@playwright/test'
import type { Model } from './models.ts'
import type { Notes } from './notes.ts'
import { landed, open } from './ui/basics.ts'
import { type Value, newRecord, shown } from './ui/records.ts'
import { openFromSearch } from './ui/search.ts'
import { figure } from './ui/views.ts'

interface Desk { page: Page; notes: Notes; model: Model }

export const idHere = (page: Page) => new URL(page.url()).pathname.split('/').pop()!

/** Creates a record and remembers it by its name. */
export async function create({ page, notes, model }: Desk, label: string, values: Record<string, Value>): Promise<string> {
  const id = await newRecord(page, model.object(label).apiName, values)
  notes.remember(label, (await page.getByRole('heading', { level: 1 }).innerText()).trim(), id)
  return id
}

/** Opens a record's page and returns its id. */
export async function openRecord({ page, notes, model }: Desk, label: string, name: string): Promise<string> {
  const { apiName, plural } = model.object(label)
  const known = notes.idOf(label, name)
  if (known) {
    await open(page, `/o/${apiName}/${known}`)
    await expect(page.getByRole('heading', { level: 1, name })).toBeVisible()
    return known
  }
  await openFromSearch(page, name, plural, name)
  notes.remember(label, name, idHere(page))
  return idHere(page)
}

/** The id of a record, opening it by search only when it isn't known. */
export const idOf = async (desk: Desk, label: string, name: string) => desk.notes.idOf(label, name) ?? openRecord(desk, label, name)

/** Checks the open record's fields. A number must be shown, even when it is
 *  0; "—" is a field with nothing in it. */
export async function fieldsRead(page: Page, want: Record<string, string>) {
  for (const [label, value] of Object.entries(want)) {
    const text = await shown(page, label)
    if (/^-?\d+(\.\d+)?$/.test(value)) expect(figure(text), label).toBeCloseTo(Number(value), 2)
    else expect(text, label).toBe(value)
  }
}

/** Clicks Delete on the open record, says yes, and waits to leave it. */
export async function deleteOpenRecord(page: Page) {
  const { pathname } = new URL(page.url())
  page.once('dialog', (d) => d.accept())
  await page.getByRole('button', { name: 'Delete', exact: true }).click()
  await landed(page, () => page.waitForURL((url) => url.pathname !== pathname))
}
