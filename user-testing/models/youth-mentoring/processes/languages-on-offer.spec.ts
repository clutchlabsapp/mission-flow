// Mentoring process 8: which languages this program can be read in. Nobody
// has saved Setup › Languages, so the admin opens it and finds English on
// offer at full strength, its tick locked on because English is the language
// the app is written in. Spanish shows too, partway through the same total of
// words, unticked: this build has some Spanish words waiting, so the language
// is not missing from the list, it simply is not something people may pick yet,
// and its bar says how far from ready it is. Nobody is pushed into a language:
// the start-in box is blank, so each browser decides, and the recruitment
// coordinator's own picker on My account lists only what is on offer. They
// try English, then hand the screen back to their browser; the stored list
// is never touched, because every other process test reads this same setup
// and Revert here only undoes what the admin has typed, not what was saved.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { chosenLanguage, coverageOf, languageChoices, languageRow, offerTick, openLanguages, pickable, saveAccount, wordsOf } from '../../../lib/admin/languages.ts'
import { box, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { PASSWORD } from '../spec.ts'
import { RECRUITER } from '../work.ts'

test('the languages on offer, and who gets one', async ({ page }) => {
  test.setTimeout(4 * 60_000)

  await test.step('the admin sees English full and locked, Spanish waiting', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await openLanguages(page)
    await expect(page.getByText('Which languages people can read the app in')).toBeVisible()

    const english = languageRow(page, 'English')
    const [done, total] = await wordsOf(english)
    expect(total, 'the words a language needs').toBeGreaterThan(0)
    expect(done, 'English has all of them').toBe(total)
    expect(await coverageOf(english), 'the English bar is full').toBe(100)
    expect(await pickable(english), 'English is on offer').toBe(true)
    expect(offerTick(english), 'and cannot be switched off').toBeDisabled()
    expect(box(english, 'Name'), 'the picker calls it English').toHaveValue('English')
    await expect(
      english.locator('.muted', { hasText: 'stays on offer and cannot be switched off' }),
    ).toBeVisible()

    // The build has Spanish partway translated, so the row is there before anyone
    // puts it on offer; the bar is the work left to do, out of the same total.
    // The counts are read rather than hard-coded, because every screen converted
    // to the catalog moves both numbers.
    const spanish = languageRow(page, 'Spanish')
    const [spanishDone, spanishTotal] = await wordsOf(spanish)
    expect(spanishTotal, 'Spanish is measured against the same total').toBe(total)
    expect(spanishDone, 'Spanish has some words in place').toBeGreaterThan(0)
    expect(spanishDone, 'Spanish is not whole yet').toBeLessThan(total)
    const spanishCoverage = await coverageOf(spanish)
    expect(spanishCoverage, 'so its bar is partway').toBeGreaterThan(0)
    expect(spanishCoverage, 'and not full').toBeLessThan(100)
    expect(spanishCoverage, 'the bar matches the words').toBe(Math.round((spanishDone / spanishTotal) * 100))
    expect(await pickable(spanish), 'and nobody may pick it yet').toBe(false)
    await expect(spanish.locator('.muted', { hasText: 'cannot be switched off' })).toHaveCount(0)

    expect(await chosenLanguage(page, 'Start people in'), 'nobody is pushed into a language').toBe('')
    expect(await languageChoices(page, 'Start people in'), 'the box offers the browser plus every language this build has words for').toEqual([
      'Their browser decides',
      'English',
      'Spanish',
      'French',
      'Chinese',
    ])
    await signOut(page)
  })

  await test.step('the coordinator picks from what is on offer, then gives it back', async () => {
    await signIn(page, RECRUITER, PASSWORD)
    await open(page, '/account')
    // Their picker is the administrator's list, so the waiting language is
    // not a choice they can make, and blank is always there.
    expect(await languageChoices(page), 'only English is on offer to them').toEqual([
      'Follow my browser',
      'English',
    ])
    expect(await chosenLanguage(page, 'Language'), 'they have not chosen').toBe('')

    await page.locator('#account-language').selectOption({ label: 'English' })
    await saveAccount(page)
    expect(await chosenLanguage(page, 'Language'), 'the screen kept their choice').toBe('en')

    // Back the way they were, so the next test reads the same person.
    await page.locator('#account-language').selectOption({ label: 'Follow my browser' })
    await saveAccount(page)
    expect(await chosenLanguage(page, 'Language'), 'their browser decides again').toBe('')
    await signOut(page)
  })
})
