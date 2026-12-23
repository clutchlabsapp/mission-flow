// Languages: offered, added and translated in Setup, and read by staff.
import { readFile } from 'node:fs/promises'
import type { Page } from '@playwright/test'
import { createBdd } from 'playwright-bdd'
import { addLanguage, findWord, languageRow, openLanguages, openTranslations, wordRow, wordsOf, writeWord } from '../../lib/admin/languages.ts'
import { aloneTest, expect } from '../../lib/fixtures.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'
import { saveWith } from '../../lib/ui/basics.ts'

/** With every request the browser made for a language's words. */
export const languageTest = aloneTest.extend<{ asked: string[] }>({
  asked: [async ({ page }, use) => {
    const asked: string[] = []
    page.on('request', (r) => { if (/\/api\/languages\/.+\/words/.test(r.url())) asked.push(r.url()) })
    await use(asked)
  }, { auto: true }],
})
const { When, Then } = createBdd(languageTest)

const mayChoose = (page: Page, name: string) => languageRow(page, name).getByLabel('People may choose it', { exact: true })

When('I open the languages', ({ page }) => openLanguages(page))

Then("English is complete, and can't be switched off", async ({ page }) => {
  const [done, total] = await wordsOf(languageRow(page, 'English'))
  expect(done).toBe(total)
  await expect(mayChoose(page, 'English')).toBeDisabled()
})

Then("{string} isn't offered yet", ({ page }, name: string) => expect(mayChoose(page, name)).not.toBeChecked())

When('I add the language Arabic, which reads right to left', async ({ page }) => {
  await addLanguage(page, { code: 'ar' })
  await page.getByRole('button', { name: 'Save' }).click()
})

Then("I'm told it reads {string}", ({ page }, words: string) => expect(page.getByRole('alert')).toContainText(words))

When('I remove Arabic, and add Swahili', async ({ page }) => {
  await page.getByRole('button', { name: 'Remove Arabic' }).click()
  await addLanguage(page, { name: 'Swahili' })
  await saveWith(page, 'Save')
})

Then('{string} has {int} words written, of more than {int}', async ({ page }, name: string, count: number, least: number) => {
  const [done, total] = await wordsOf(languageRow(page, name))
  expect(done).toBe(count)
  expect(total).toBeGreaterThan(least)
})

When('I add the language Swahili', async ({ page }) => {
  await addLanguage(page, { name: 'Swahili' })
  await saveWith(page, 'Save')
})

When('I go to write the words for {string}', async ({ page }, name: string) => {
  await page.getByRole('link', { name: `Write the words for ${name}` }).click()
  await expect(page.locator('#translations-language')).toHaveValue('sw')
  await openTranslations(page, 'sw')
})

When('I enter {string} for {string}, and mark it checked', async ({ page }, word: string, english: string) => {
  await writeWord(page, 'org.object.person.labelPlural', english, word, true)
  await expect(wordRow(page, 'org.object.person.labelPlural')).toContainText('Checked')
})

Then('leaving {string} out of {string} is pointed out', async ({ page }, placeholder: string, english: string) => {
  await findWord(page, english)
  await wordRow(page, 'nav.unpin').getByRole('textbox').fill('Ondoa')
  await expect(wordRow(page, 'nav.unpin')).toContainText(placeholder)
  await page.getByRole('button', { name: 'Undo changes' }).click()
  await checkA11y(page)
})

/** With a line for a word MissionFlow doesn't have, which it skips. */
When('I fill in {string} for {string} in the exported spreadsheet, and read it back in', async ({ page }, word: string, english: string) => {
  const download = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Export to a file' }).click()
  const sheet = await readFile(await (await download).path(), 'utf8')
  expect(sheet).toContain('"org.object.person.labelPlural","People","Watu","yes"')
  const filled = sheet.replace(`"nav.page.home","${english}",""`, `"nav.page.home","${english}","${word}"`)
  expect(filled, 'the word was still to be written').not.toBe(sheet)
  await page.locator('input[type=file]').setInputFiles({
    name: 'words-sw.csv', mimeType: 'text/csv', buffer: Buffer.from(`${filled}\r\n"no.such.word","x","y",""`),
  })
})

Then("I'm told {int} word was read and {int} row was skipped", ({ page }, read: number, skipped: number) =>
  expect(page.getByRole('status').filter({ hasText: `${read} word read from the file` })).toContainText(`${skipped} row was skipped`))

When('I save the words', ({ page }) => saveWith(page, 'Save', 'Saved.'))

/** What the words are in English, to bring their rows up in the long list. */
const ENGLISH: Record<string, string> = { 'nav.unpin': 'Unpin {title}', 'nav.page.home': 'Home', 'org.object.person.labelPlural': 'People' }
async function rowOf(page: Page, key: string) {
  await findWord(page, ENGLISH[key])
  return wordRow(page, key)
}
const typeFor = async (page: Page, key: string, text: string) => (await rowOf(page, key)).getByRole('textbox').fill(text)
async function says(page: Page, key: string, text: string) {
  await expect((await rowOf(page, key)).getByRole('textbox')).toHaveValue(text)
}

When('I type {string} for {string}, and {string} for {string}', async ({ page }, a: string, keyA: string, b: string, keyB: string) => {
  await typeFor(page, keyA, a)
  await typeFor(page, keyB, b)
})

/** The save is held at the browser's edge until both are typed. */
When('I change {string} to {string} and {string} to {string} while the words are being saved', async ({ page }, keyA: string, a: string, keyB: string, b: string) => {
  let release = () => {}
  const typed = new Promise<void>((done) => { release = done })
  const saves = '**/api/admin/translations/sw'
  await page.route(saves, async (route) => {
    if (route.request().method() === 'PATCH') await typed
    await route.continue()
  })
  const sent = page.waitForRequest((r) => r.method() === 'PATCH')
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await sent
  await typeFor(page, keyA, a)
  await typeFor(page, keyB, b)
  release()
  await expect(page.getByRole('status').filter({ hasText: 'Saved.' })).toBeVisible()
  await page.unroute(saves)
})

Then('{string} still says {string}, and {string} says {string}', async ({ page }, keyA: string, a: string, keyB: string, b: string) => {
  await says(page, keyA, a)
  await says(page, keyB, b)
})
Then('{string} says {string}', ({ page }, key: string, text: string) => says(page, key, text))

Then("I'm warned that leaving would lose them", async ({ page }) => {
  const asked = page.waitForEvent('dialog').then(async (d) => { const m = d.message(); await d.dismiss(); return m })
  await page.locator('main').getByRole('heading', { level: 1 }).waitFor()
  await page.locator('nav.sidebar a[href="/admin/languages"]').dispatchEvent('click')
  expect(await asked).toContain('Leave without saving?')
  await expect(page).toHaveURL(/translations\/sw/)
})

When('I open the translations of {string} again', ({ page }, code: string) => openTranslations(page, code))

/** Words are fetched when someone first reads the language, then kept. */
Then('the browser has fetched the words {int} time(s)', ({ asked }, times: number) => { expect(asked).toHaveLength(times) })

When(/^I choose (?:the language "([^"]+)"|the organization's language) on my account$/, async ({ page }, name?: string) => {
  await page.locator('#account-language').selectOption(name ? { label: name } : '')
  await page.getByRole('button', { name: 'Save details' }).click()
})

Then('the menu says {string}', ({ page }, word: string) =>
  expect(page.locator('nav.sidebar').getByText(word, { exact: true })).toBeAttached())
