// Mentoring process 5: a mentor's application file. The recruitment
// coordinator fills in their own pronouns on My account first. A mentor
// applies online and gets a confirmation email with a PDF of what they
// sent; recruitment files that PDF on the Mentor Application, notes the
// mentor's pronouns, and records the background checks. The application's
// Checks cleared and Clearance ends are roll-ups, so a failed check doesn't
// count and the earliest expiry wins; recruitment approves the mentor
// cleared until that date.
//
// Varies each run: the mentor, their pronouns, which check fails first and
// is run again, and how long each check lasts.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { isoDate, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { entry, openEntries } from '../../../lib/ui/entries.ts'
import { entryPdf, hasFile, openEntry, recordFiles, savePdfTo } from '../../../lib/ui/pdf.ts'
import { editRecord, newRecord, shown } from '../../../lib/ui/records.ts'
import { openFromSearch } from '../../../lib/ui/search.ts'
import { figure } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { CHECKS, RECRUITER, aMentor, applicationName, applyOnline, approve, interviewAndRequestChecks, recordCheck, takeApplication } from '../work.ts'

const DAY = 86_400_000
const PRONOUNS = ['they/them', 'she/her', 'he/him', 'she/they', 'he/they']
const SUBJECT = 'Thank you for applying to mentor'

test('a mentor’s application file', async ({ page, browser, baseURL, rand }) => {
  test.setTimeout(8 * 60_000)
  const m = aMentor(rand)
  const theirPronouns = rand.pick(PRONOUNS)
  const mine = rand.pick(PRONOUNS)
  const failing = rand.int(0, CHECKS.length - 1)
  const lasts = CHECKS.map(() => rand.pick([365, 730, 1095]))
  const today = new Date()
  const expiry = (i: number) => new Date(today.getTime() + lasts[i] * DAY)
  test.info().annotations.push({
    type: 'varies',
    description: `${theirPronouns}; the ${CHECKS[failing]} check fails first; checks last ${lasts.join('/')} days`,
  })

  await test.step('recruitment fills in their pronouns on My account', async () => {
    await signIn(page, RECRUITER, PASSWORD)
    await open(page, '/account')
    await page.locator('#account-pronouns').selectOption(mine)
    await page.locator('#account-pronunciation').fill('TESS (rhymes with “less”)')
    await page.getByRole('button', { name: 'Save details' }).click()
    await expect(page.getByText('Saved.')).toBeVisible()
    await signOut(page)
  })

  await test.step('a mentor applies at /f/mentor', () => applyOnline(browser, baseURL, rand, m))

  await test.step('the admin sees the confirmation went out, and the coordinator’s pronouns', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, '/admin/email')
    const log = page.locator('.card', { has: page.locator('.section-title', { hasText: 'Send log' }) })
    await expect(log.locator('tbody tr', { hasText: m.email }).filter({ hasText: SUBJECT }).first()).toBeVisible()
    await open(page, '/admin/users')
    await expect(page.locator('tr', { hasText: RECRUITER }).getByText(`(${mine})`)).toBeVisible()
    await signOut(page)
  })

  let appId = ''
  await test.step('recruitment takes the application and files its PDF', async () => {
    await signIn(page, RECRUITER, PASSWORD)
    appId = await takeApplication(page, m, today, true)
    await openEntries(page, 'Mentor application')
    await openEntry(entry(page, m.first, m.last).first())
    const pdf = await entryPdf(page)
    expect(pdf.filename).toMatch(/^mentor-[0-9a-f]{8}\.pdf$/i)
    expect(pdf.pages).toBe(1)
    await savePdfTo(page, 'mentorApplication', m.full, applicationName(m))
    await open(page, `/o/mentorApplication/${appId}`)
    // The record's file list fills in a moment after its page opens.
    await expect.poll(async () => hasFile(await recordFiles(page), pdf.filename), { message: `${pdf.filename} is in the application's files` }).toBe(true)
  })

  await test.step('recruitment notes how the mentor wants to be addressed', async () => {
    await openFromSearch(page, m.full, 'People', m.full)
    const personId = page.url().split('/').pop()!
    await editRecord(page, 'person', personId, { Pronouns: theirPronouns })
    expect(await shown(page, 'Pronouns')).toBe(theirPronouns)
  })

  await test.step('the checks come back, one failing and run again', async () => {
    const ids = await interviewAndRequestChecks(page, appId, m, today)
    await open(page, `/o/mentorApplication/${appId}`)
    expect(figure(await shown(page, 'Checks cleared')), 'no checks cleared yet').toBe(0)
    for (const [i, id] of ids.entries()) {
      await recordCheck(page, id, i === failing ? 'Failed' : 'Clear', today, expiry(i))
    }
    await open(page, `/o/mentorApplication/${appId}`)
    expect(figure(await shown(page, 'Checks cleared')), 'a failed check does not count').toBe(CHECKS.length - 1)
    // The check is run again, and this time it clears.
    const again = await newRecord(page, 'backgroundCheck', {
      Check: `${CHECKS[failing]} check (again) – ${m.full}`, Application: { find: m.full, pick: applicationName(m) },
      'Check type': CHECKS[failing], Requested: isoDate(today), Result: 'Pending',
    })
    await recordCheck(page, again, 'Clear', today, expiry(failing))
  })

  await test.step('recruitment approves them, cleared until the first check runs out', async () => {
    const first = isoDate(new Date(Math.min(...CHECKS.map((_, i) => expiry(i).getTime()))))
    await expect(async () => {
      await open(page, `/o/mentorApplication/${appId}`)
      expect(figure(await shown(page, 'Checks cleared'))).toBe(CHECKS.length)
      expect(await shown(page, 'Clearance ends')).toBe(first)
    }).toPass({ timeout: 15_000 })
    await approve(page, appId, today, new Date(`${first}T00:00:00Z`))
    expect(await shown(page, 'Cleared until')).toBe(first)
    expect(await shown(page, 'Stage')).toBe('Approved')
  })
})
