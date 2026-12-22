// Arts center process 5: a membership's paperwork. A visitor joins online
// and gets a confirmation email with a PDF of what they sent. The front
// desk signs them up, keeps the PDF of their Join entry in the new
// membership's files, and prints the day's other joins as one PDF for the
// paper folder.
//
// Varies each run: the plan (a family's household prints as a table), and
// how many others joined the same day.
import { expect, test } from '../../../lib/fixtures.ts'
import { someone } from '../../../lib/people.ts'
import { ADMIN } from '../../../lib/server.ts'
import { open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { entry, openEntries } from '../../../lib/ui/entries.ts'
import { entryPdf, hasFile, openEntry, recordFiles, savePdfTo, tickedPdf } from '../../../lib/ui/pdf.ts'
import { visitor } from '../../../lib/ui/visitor.ts'
import { PASSWORD } from '../spec.ts'
import { PLANS } from '../starter.ts'
import { type Joiner, joinOnline, memberName, signUpMember } from '../work.ts'

const FRONT_DESK = 'sam@arts.example.org'
const SUBJECT = 'Welcome to Riverside Arts Center'

test('a new member’s paperwork, from confirmation to their files', async ({ page, browser, baseURL, rand }) => {
  test.setTimeout(8 * 60_000)
  const joiner = (): Joiner => {
    const name = rand.weighted({ Individual: 3, Family: 3, Patron: 1 })
    const plan = PLANS.find((p) => p.name === name)!
    const adult = someone(rand)
    if (!adult.email) adult.email = `member${rand.int(1, 99999)}@example.com`
    const kids = plan.name === 'Family' ? Array.from({ length: rand.int(1, 3) }, () => ({ ...someone(rand, adult.last), age: rand.int(6, 17) })) : []
    return { adult, kids, plan, start: new Date(), status: 'Active', autoRenew: rand.chance(0.5), method: 'Card', slip: false }
  }
  const j = joiner()
  const others = Array.from({ length: rand.int(1, 3) }, joiner)
  test.info().annotations.push({ type: 'varies', description: `${j.plan.name} plan${j.kids.length ? ` with ${j.kids.length} child(ren)` : ''}; ${others.length} other join(s) that day` })

  await test.step('visitors join online at /f/join', async () => {
    for (const who of [j, ...others]) {
      const device = await visitor(browser, baseURL, rand)
      await joinOnline(await device.newPage(), who)
      await device.close()
    }
  })

  await test.step('each gets a confirmation email', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, '/admin/email')
    const log = page.locator('.card', { has: page.locator('.section-title', { hasText: 'Send log' }) })
    for (const who of [j, ...others]) {
      await expect(log.locator('tbody tr', { hasText: who.adult.email }).filter({ hasText: SUBJECT }).first()).toBeVisible()
    }
    await signOut(page)
  })

  await test.step('front desk signs the member up and files their Join PDF', async () => {
    await signIn(page, FRONT_DESK, PASSWORD)
    await signUpMember(page, j, true)
    await openEntries(page, 'Join or renew')
    await openEntry(entry(page, j.adult.first, j.adult.last).first())
    const pdf = await entryPdf(page)
    expect(pdf.filename).toMatch(/^join-[0-9a-f]{8}\.pdf$/i)
    expect(pdf.pages, 'a Join entry fits on one page').toBe(1)
    const name = memberName(j)
    await savePdfTo(page, 'member', name.split(' ')[0], name)
    await page.getByRole('link', { name: 'Open the record' }).click()
    await expect(page.getByRole('heading', { level: 1, name })).toBeVisible()
    // The record's file list fills in a moment after its page opens.
    await expect.poll(async () => hasFile(await recordFiles(page), pdf.filename), { message: `${pdf.filename} is in the member's files` }).toBe(true)
  })

  await test.step('front desk prints the day’s other joins as one PDF', async () => {
    await openEntries(page, 'Join or renew', 'New')
    const rows = others.map((o) => entry(page, o.adult.first, o.adult.last).first())
    const pdf = await tickedPdf(page, rows)
    expect(pdf.filename).toBe(`join-${others.length}-entries.pdf`)
    expect(pdf.pages, 'each entry on a page of its own').toBe(others.length)
  })
})
