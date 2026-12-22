// An administrator reads the words this application shows people in another
// language, and writes the ones that are missing. The screen lists every
// word a person could be shown -- an object's labels and fields, a plugin's
// text, and the words this application carries in itself -- says which ones
// this build already answers, and keeps what the administrator writes.
//
// Nothing here touches what the young people's records hold: the words are
// this application's own wording, and the screen is left with no saved words
// when the test finishes, so the next process test reads the same list.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { openLanguages } from '../../../lib/admin/languages.ts'
import {
  discard, openTranslations, reviewBox, shownWords, showAll, stateCell, wordBox, wordText, written, wordRow, writeWord, writable,
} from '../../../lib/admin/translations.ts'
import { signIn } from '../../../lib/ui/basics.ts'

// Words of the objects this install has, so their keys and English come from
// the server, and one word this application carries in itself, which is
// already written in Spanish in this build.
const LABEL = 'object.person.label'
const CITY = 'object.group.field.city.label'
const FAMILY = 'object.group.field.type.option.family.label'
const ANALYZE = 'nav.group.analyze'

test('an administrator writes the words for one language', async ({ page }) => {
  await signIn(page, ADMIN.email, ADMIN.password)
  let done = 0
  let total = 0

  await test.step('the languages screen leads to the words of each one', async () => {
    await openLanguages(page)
    await expect(page.getByRole('link', { name: 'Write its words' })).toHaveCount(3)
    await page.getByRole('link', { name: 'Write its words' }).first().click()
    await writable(page, 'es')
    await expect(page.getByText(/\d+ of \d+/).first()).toBeVisible()
  })

  await test.step('the words waiting for a language are listed first', async () => {
    await openTranslations(page, 'es')
    await writable(page, 'es')
    await expect(wordRow(page, LABEL)).toBeVisible()
    await expect(stateCell(page, LABEL)).toHaveText('Not yet written')
    await expect(wordBox(page, CITY)).toHaveValue('')
    // A word this build already answers in Spanish is not waiting, so it
    // stays out of the way until the administrator asks for it.
    await expect(wordRow(page, ANALYZE)).toBeHidden()
    ;[done, total] = await written(page)
    expect(total).toBeGreaterThan(0)
    expect(done).toBeLessThan(total)

    // Ask for every word, and the ones this build carries join the list.
    await showAll(page, 'es')
    await expect(wordRow(page, ANALYZE)).toBeVisible()
    await expect(stateCell(page, ANALYZE)).toHaveText('In this build')
    await expect(wordBox(page, ANALYZE)).toHaveValue('')
    // A picklist choice is a word too, and this one has never been written.
    await expect(wordRow(page, FAMILY)).toBeVisible()
    await expect(stateCell(page, FAMILY)).toHaveText('Not yet written')
    expect((await shownWords(page)).length).toBe(total)
  })

  await test.step('writing a word keeps it and says whose wording it is', async () => {
    await writeWord(page, LABEL, 'Participant', true)
    expect(await wordText(page, LABEL)).toEqual('Participant')
    await expect(stateCell(page, LABEL)).toHaveText('Checked')
    await expect(reviewBox(page, LABEL)).toBeChecked()
    // A wording left unticked is one a machine may have brought in.
    await writeWord(page, CITY, 'Town')
    expect(await wordText(page, CITY)).toEqual('Town')
    await expect(stateCell(page, CITY)).toHaveText('Machine words')
    await expect(reviewBox(page, CITY)).not.toBeChecked()
    // Both count toward how far along this language has come.
    const [now] = await written(page)
    expect(now).toBe(done + 2)
  })

  await test.step('a word left blank falls back to the words this build ships', async () => {
    // Writing over a word this build carries, then leaving it blank again.
    await writeWord(page, ANALYZE, 'Do it')
    await expect(stateCell(page, ANALYZE)).toHaveText('Machine words')
    await discard(page, ANALYZE)
    await expect(stateCell(page, ANALYZE)).toHaveText('In this build')
    // The box stays blank: the blank is the choice to use this build's word.
    await expect(wordBox(page, ANALYZE)).toHaveValue('')
    // The words stay when the screen is opened again.
    await page.reload()
    await openTranslations(page, 'es')
    await showAll(page, 'es')
    await expect(stateCell(page, ANALYZE)).toHaveText('In this build')
    expect(await wordText(page, LABEL)).toEqual('Participant')
  })

  await test.step('the words an administrator wrote can be given back', async () => {
    await discard(page, LABEL)
    await discard(page, CITY)
    await expect(stateCell(page, LABEL)).toHaveText('Not yet written')
    const [left] = await written(page)
    expect(left).toBe(done)
  })
})
