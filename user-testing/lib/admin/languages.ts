// Setup › Languages: which languages this install can be read in, how full
// each one's words are, and whether people may pick it yet. Nothing here saves
// the screen: the stored list is part of the setup every other process test
// reads, and Revert on this screen only undoes what the person has typed, not
// what was saved, so a test that switched a language on could not switch it
// back for sure.
import { type Locator, type Page, expect } from '@playwright/test'
import { box, escapeRegex, landed, open, tick } from '../ui/basics.ts'

/** Opens the screen; `open` already axe-checks it. */
export async function openLanguages(page: Page) {
  await open(page, '/admin/languages')
  await expect(page.getByRole('heading', { level: 1, name: 'Languages' })).toBeVisible()
}

/** The block for the language the picker calls `name`: its bar, its name box
 *  and its "People may choose it" tick. The code sits in brackets after the
 *  name, so matching the name up to that bracket cannot catch "Esperanto". */
export function languageRow(page: Page, name: string): Locator {
  return page.locator('.field').filter({
    has: page.locator('.coverage > .name', { hasText: new RegExp(`^${escapeRegex(name)}\\s*\\(`) }),
  })
}

/** How full a language's words are, as its bar is drawn: 0 to 100. */
export async function coverageOf(row: Locator): Promise<number> {
  const width = await row.locator('.bar > .fill').evaluate((fill: HTMLElement) => fill.style.width)
  return Number(width.replace('%', ''))
}

/** The count under a bar, "{done} of {total}", as its two numbers. */
export async function wordsOf(row: Locator): Promise<[number, number]> {
  const found = (await row.locator('.count').innerText()).match(/\d+/g) ?? []
  return [Number(found[0]), Number(found[1] ?? found[0])]
}

/** The "People may choose it" tick itself, so a test can ask whether the
 *  screen has locked it for a language nobody can switch off. */
export function offerTick(row: Locator): Locator {
  return tick(row, 'People may choose it')
}

/** Whether people may pick a language, as its tick is set. */
export async function pickable(row: Locator): Promise<boolean> {
  return (await offerTick(row)).isChecked()
}

/** The language a select of the app's own is set to, blank meaning the browser
 *  decides: the administrator's start-in box, or the person's own picker. */
export async function chosenLanguage(page: Page, label: string): Promise<string> {
  return (await box(page, label).evaluate((one: HTMLSelectElement) => one.value))
}

/** The languages a picker lists, in the order it shows them: the
 *  administrator's start-in box, or the person's own on My account. */
export async function languageChoices(page: Page, label = 'Language'): Promise<string[]> {
  return (await box(page, label).locator('option').allInnerTexts()).map((one) => one.trim())
}

/** Saves My account and waits for the screen to say it did. */
export async function saveAccount(page: Page) {
  await page.getByRole('button', { name: 'Save details' }).click()
  await landed(page, () => expect(page.getByText('Saved.')).toBeVisible())
}
