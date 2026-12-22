// Mentoring process 15: the program takes on families who read Swahili, a
// language MissionFlow doesn't come with. The admin adds it, writes a word
// by hand, sends the rest out as a spreadsheet and reads it back in, and
// switches it on. A coordinator then chooses it and finds the menu, the
// program's own objects and the counts in it. Nobody else sees a change, and
// a browser that already has the words doesn't fetch them again.
import { readFile } from 'node:fs/promises'
import { expect, testAlone } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { addLanguage, findWord, languageRow, openLanguages, openTranslations, wordRow, wordsOf, writeWord } from '../../../lib/admin/languages.ts'
import { checkA11y } from '../../../lib/ui/accessibility.ts'
import { open, saveWith, signIn, signOut } from '../../../lib/ui/basics.ts'
import { PASSWORD } from '../spec.ts'
import { RECRUITER } from '../work.ts'

const test = testAlone('language')

test('an administrator adds a language of their own', async ({ page }) => {
  const asked: string[] = []
  page.on('request', (r) => { if (/\/api\/languages\/.+\/words/.test(r.url())) asked.push(r.url()) })

  await test.step('English is all there is, and it cannot be switched off', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await openLanguages(page)
    const english = languageRow(page, 'English')
    const [done, total] = await wordsOf(english)
    expect(done).toBe(total)
    await expect(english.getByLabel('People may choose it', { exact: true })).toBeDisabled()
    await expect(languageRow(page, 'Spanish').getByLabel('People may choose it', { exact: true })).not.toBeChecked()
  })

  await test.step('they add Swahili, and are told no to Arabic for now', async () => {
    await addLanguage(page, { code: 'ar' })
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('alert')).toContainText('right to left')
    await page.getByRole('button', { name: 'Remove Arabic' }).click()
    await addLanguage(page, { name: 'Swahili' })
    await saveWith(page, 'Save')
    const [done, total] = await wordsOf(languageRow(page, 'Swahili'))
    expect(done).toBe(0)
    expect(total).toBeGreaterThan(100)
  })

  await test.step('they write a word by hand', async () => {
    await page.getByRole('link', { name: 'Write the words for Swahili' }).click()
    await expect(page.locator('#translations-language')).toHaveValue('sw')
    await openTranslations(page, 'sw')
    await writeWord(page, 'org.object.person.labelPlural', 'People', 'Watu', true)
    await expect(wordRow(page, 'org.object.person.labelPlural')).toContainText('Checked')
    await findWord(page, 'Unpin {title}')
    await wordRow(page, 'nav.unpin').getByRole('textbox').fill('Ondoa')
    await expect(wordRow(page, 'nav.unpin'), 'a lost placeholder is pointed out').toContainText('{title}')
    await page.getByRole('button', { name: 'Undo changes' }).click()
    await checkA11y(page)
  })

  await test.step('the rest goes out as a spreadsheet and comes back filled in', async () => {
    const download = page.waitForEvent('download')
    await page.getByRole('button', { name: 'Export to a file' }).click()
    const sheet = await readFile(await (await download).path(), 'utf8')
    expect(sheet).toContain('"org.object.person.labelPlural","People","Watu","yes"')
    const filled = sheet.replace('"nav.page.home","Home",""', '"nav.page.home","Home","Nyumbani"') + '\r\n"no.such.word","x","y",""'
    await page.locator('input[type=file]').setInputFiles({ name: 'words-sw.csv', mimeType: 'text/csv', buffer: Buffer.from(filled) })
    await expect(page.getByRole('status').filter({ hasText: '1 word read from the file' })).toContainText('1 row was skipped')
    await saveWith(page, 'Save', 'Saved.')
    await openLanguages(page)
    const swahili = languageRow(page, 'Swahili')
    expect((await wordsOf(swahili))[0]).toBe(2)
    await swahili.getByLabel('People may choose it', { exact: true }).check()
    await saveWith(page, 'Save')
    await signOut(page)
  })

  await test.step('a coordinator reads the app in it', async () => {
    await signIn(page, RECRUITER, PASSWORD)
    await open(page, '/account')
    expect(asked, 'nobody has needed the words yet').toEqual([])
    await page.locator('#account-language').selectOption({ label: 'Swahili' })
    const menu = page.locator('nav.sidebar')
    await page.getByRole('button', { name: 'Save details' }).click()
    await expect(menu.getByText('Nyumbani', { exact: true })).toBeAttached()
    await open(page, '/o/person')
    await expect(page.getByRole('heading', { level: 1, name: 'Watu' })).toBeVisible()
    await open(page, '/account')
    await expect(menu.getByText('Nyumbani', { exact: true })).toBeAttached()
    expect(asked, 'the browser kept the words').toHaveLength(1)
    await page.locator('#account-language').selectOption('')
    await page.getByRole('button', { name: 'Save details' }).click()
    await expect(menu.getByText('Home', { exact: true })).toBeAttached()
  })
})
