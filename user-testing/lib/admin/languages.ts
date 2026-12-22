// Setup › Languages and Setup › Translations: which languages people may
// read the app in, and the words of each.
import { type Locator, type Page, expect } from '@playwright/test'
import { open, saveWith } from '../ui/basics.ts'

export async function openLanguages(page: Page) {
  await open(page, '/admin/languages')
  await expect(page.getByRole('heading', { level: 1, name: 'Languages' })).toBeVisible()
}

/** One language's block on the Languages screen. */
export const languageRow = (page: Page, name: string): Locator => page.getByRole('group', { name, exact: true })

/** How many of its words a language has, and how many there are. */
export async function wordsOf(row: Locator): Promise<[number, number]> {
  const [done, total] = (await row.locator('.count').innerText()).match(/\d+/g) ?? []
  return [Number(done), Number(total)]
}

/** Adds a language by its name in the list, or by its code when the list
 *  hasn't got it. */
export async function addLanguage(page: Page, language: { name: string } | { code: string }) {
  await page.locator('#languages-pick').selectOption({ label: 'name' in language ? language.name : 'Another, by its code' })
  if ('code' in language) await page.locator('#languages-code').fill(language.code)
  await page.getByRole('button', { name: 'Add', exact: true }).click()
}

export async function openTranslations(page: Page, code: string) {
  await open(page, `/admin/translations/${code}`)
  await expect(page.locator('#translations-language')).toHaveValue(code)
}

/** Shows the words that contain some text, whatever state they are in. */
export async function findWord(page: Page, english: string) {
  await page.locator('#translations-show').selectOption('all')
  await page.locator('#translations-search').fill(english)
}

export const wordRow = (page: Page, key: string): Locator => page.locator(`tr[data-key="${key}"]`)

/** Writes one word, and saves. */
export async function writeWord(page: Page, key: string, english: string, text: string, checked = false) {
  await findWord(page, english)
  await wordRow(page, key).getByRole('textbox').fill(text)
  if (checked) await wordRow(page, key).getByRole('checkbox').check()
  await saveWith(page, 'Save', 'Saved.')
}
