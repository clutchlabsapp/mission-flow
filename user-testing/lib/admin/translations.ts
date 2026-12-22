// The admin's translations screens: /admin/translations and
// /admin/translations/:code. An administrator reads and writes the words
// this application offers in each language, one language at a time.
//
// A row is one word a person could be shown: its key, the English it answers,
// the box to write this language's wording in, and its state. The key is the
// only cell that never changes, so it is how a row is found; the box carries
// the same key as its id, which is the surer hook of the two.
import { type Locator, type Page, expect } from '@playwright/test'
import { escapeRegex, landed, open, saveWith } from '../ui/basics.ts'

/** The states a word can be in, as the screen's own filter boxes name them. */
const STATES = ['missing', 'machine', 'outdated', 'checked', 'included']

/** The screen for one language. */
export async function openTranslations(page: Page, code: string) {
  await open(page, `/admin/translations/${code}`)
  await expect(page.getByRole('heading', { level: 1, name: 'Translations' })).toBeVisible()
}

/** The language this screen is set to write, as its own box says it. */
export async function writable(page: Page, code: string) {
  await expect(page.getByRole('heading', { level: 1, name: 'Translations' })).toBeVisible()
  await expect(page.locator(`[id="translations-language-${code}"]`)).toHaveValue(code)
}

/** The row for one key, found by the box that carries that key as its id. */
export function wordRow(page: Page, key: string): Locator {
  return page.locator('tbody > tr').filter({
    has: page.locator(`[id="translations-word-${key}"]`),
  }).first()
}

/** The box to write this language's wording for one key in. */
export function wordBox(page: Page, key: string): Locator {
  return page.locator(`[id="translations-word-${key}"]`)
}

/** The words this screen shows for one key, as its box holds them. */
export async function wordText(page: Page, key: string): Promise<string> {
  return wordBox(page, key).inputValue()
}

/** The state of one word, as the muted span in its last cell says it. */
export function stateCell(page: Page, key: string): Locator {
  return wordRow(page, key).locator('td').nth(3).locator('span.muted')
}

/** The box that says an administrator has read this wording themselves. */
export function reviewBox(page: Page, key: string): Locator {
  return page.locator(`[id="translations-review-${key}"]`)
}

/** Every word on the screen: its key and its state, in the order listed. */
export async function shownWords(page: Page): Promise<string[]> {
  const listed: string[] = []
  for (const row of await page.locator('tbody > tr').all()) {
    const cells = row.locator('td')
    const key = (await cells.nth(0).textContent()) ?? ''
    const state = (await cells.nth(3).locator('span.muted').textContent()) ?? ''
    listed.push(`${key.trim()} ${state.trim()}`)
  }
  return listed
}

/** How many of the words for this language have a wording, saved or shipped. */
export async function written(page: Page): Promise<[number, number]> {
  const found = (await page.locator('p.muted', { hasText: /of \d+ written/ }).innerText()).match(/\d+/g) ?? []
  return [Number(found[0]), Number(found[1] ?? found[0])]
}

/** Write one word, and say whether it has been read over. */
export async function writeWord(page: Page, key: string, words: string, checked = false) {
  await wordBox(page, key).fill(words)
  if (checked) await reviewBox(page, key).check()
  await saveWith(page, 'Save', 'Saved.')
}

/** Take a word back to the words this build ships. */
export async function discard(page: Page, key: string) {
  await wordBox(page, key).fill('')
  await saveWith(page, 'Save', 'Saved.')
}

/** The screen's box for one state of one language's words. */
export function stateFilter(page: Page, code: string, state: string): Locator {
  return page.locator(`[id="translations-${state}-${code}"]`)
}

/** Show every word, whatever its state. */
export async function showAll(page: Page, code: string) {
  for (const state of STATES) await stateFilter(page, code, state).check()
}

/** Show only the words in one state: the other filters go off, this one on. */
export async function showOnly(page: Page, code: string, state: string) {
  for (const other of STATES) {
    if (other === state) await stateFilter(page, code, other).check()
    else await stateFilter(page, code, other).uncheck()
  }
}
