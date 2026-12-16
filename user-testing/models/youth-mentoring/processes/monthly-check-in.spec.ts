// Mentoring process 3: the monthly check-in, including a safety flag. A
// match support specialist calls each of their matches; one mentor sends
// their report online instead, and one contact raises a safety concern.
// The program manager sees the flag, puts the match on hold and sets
// herself a follow-up task.
//
// Varies each run: which specialist, whether the concern comes from a call
// or the mentor's online report, and the specialist trying to open the
// other specialist's match, which Mission Flow must refuse.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { entry, moveEntry, openEntries } from '../../../lib/ui/entries.ts'
import { shown } from '../../../lib/ui/records.ts'
import { openFromSearch } from '../../../lib/ui/search.ts'
import { openView } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { MATCHES, MENTORS, YOUTH } from '../starter.ts'
import { type CheckIn, MANAGER, SPECIALISTS, checkIn, holdForConcern, matchName, reportOnline } from '../work.ts'

const CONCERNS = [
  'Youth mentioned being left alone at home for several days',
  'Mentor asked to take the youth on an overnight trip',
  'Guardian says the mentor has been texting late at night',
]

test('a month of check-ins with a safety flag', async ({ page, browser, baseURL, rand }) => {
  test.setTimeout(8 * 60_000)
  const s = rand.int(0, 1)
  const specialist = SPECIALISTS[s]
  const mine = MATCHES.filter((m) => m.specialist === specialist.name)
  const theirs = MATCHES.find((m) => m.specialist !== specialist.name)!
  const reported = mine[0]
  const reportName = matchName(MENTORS[reported.mentor], YOUTH[reported.youth])
  const concernOnline = rand.chance(0.5)
  const concern = rand.pick(CONCERNS)
  const peek = rand.chance(0.5)
  test.info().annotations.push({
    type: 'varies',
    description: `${specialist.name}; the concern comes ${concernOnline ? 'in the online report' : 'on a call'}${peek ? '; they try to open the other specialist’s match' : ''}`,
  })

  const report: CheckIn = { date: new Date(), spokeWith: 'Mentor', meetings: rand.int(2, 4), hours: rand.int(4, 10), concern: concernOnline ? concern : undefined }
  await test.step('a mentor sends their report at /f/mentor-report', () => reportOnline(browser, baseURL, rand, reportName, report))

  let otherId = ''
  if (peek) {
    await test.step('the other specialist’s match link reaches them by mistake', async () => {
      await signIn(page, ADMIN.email, ADMIN.password)
      const name = matchName(MENTORS[theirs.mentor], YOUTH[theirs.youth])
      await openFromSearch(page, name, 'Matches', name)
      otherId = page.url().split('/').pop()!
      await signOut(page)
    })
  }

  let flagged = ''
  await test.step(`${specialist.name} works through their matches`, async () => {
    await signIn(page, specialist.email, PASSWORD)
    // A match is due once 30 days pass since its last check-in, or since it
    // started when it has none yet. The specialist calls every match all the
    // same, so they go from their active matches below.
    await openView(page, 'Matches with no check-in this month')
    for (const m of mine) {
      const row = page.locator('tbody tr', { hasText: matchName(MENTORS[m.mentor], YOUTH[m.youth]) })
      if (m.startedDaysAgo >= 30) await expect.soft(row, 'due a check-in').toBeVisible()
      else await expect.soft(row, 'not due a check-in yet').toHaveCount(0)
    }
    await openView(page, 'Active matches')
    const rows = page.locator('tbody tr')
    const names: { name: string; id: string }[] = []
    for (const row of await rows.all()) {
      const link = row.locator('td').first().getByRole('link')
      names.push({ name: (await link.innerText()).trim(), id: (await link.getAttribute('href'))!.split('/').pop()! })
    }
    expect(names.map((n) => n.name)).toEqual(expect.arrayContaining(mine.map((m) => matchName(MENTORS[m.mentor], YOUTH[m.youth]))))

    // The online report becomes this month's check-in for that match.
    await openEntries(page, 'Monthly mentor report', 'New')
    const reportRow = entry(page, reportName).first()
    const reportMatch = names.find((n) => n.name === reportName)!
    await checkIn(page, reportMatch.id, reportName, report)
    if (report.concern) flagged = reportName
    await openEntries(page, 'Monthly mentor report', 'New')
    await moveEntry(reportRow, 'Logged')

    // Everyone else gets a call; on one call someone raises a concern.
    const calls = names.filter((n) => n.name !== reportName)
    const raising = concernOnline ? -1 : rand.int(0, Math.max(0, calls.length - 1))
    for (const [i, n] of calls.entries()) {
      const c: CheckIn = {
        date: new Date(), spokeWith: rand.pick(['Mentor', 'Youth', 'Guardian']), meetings: rand.int(1, 4), hours: rand.int(2, 10),
        concern: i === raising ? concern : undefined,
      }
      await checkIn(page, n.id, n.name, c)
      if (c.concern) flagged = n.name
    }
    if (!flagged) {
      // Only one match, and its mentor reported online without a concern:
      // the guardian raises it on a call.
      await checkIn(page, reportMatch.id, reportName, { date: new Date(), spokeWith: 'Guardian', meetings: 0, hours: 0, concern })
      flagged = reportName
    }

    if (peek) {
      await open(page, `/o/match/${otherId}`)
      await expect(page.getByRole('heading', { level: 1, name: matchName(MENTORS[theirs.mentor], YOUTH[theirs.youth]) })).toHaveCount(0)
      await expect(page.locator('.alert-danger, .empty')).toBeVisible()
    }
    await signOut(page)
  })

  await test.step('the program manager sees the flag, puts the match on hold and follows up', async () => {
    await signIn(page, MANAGER, PASSWORD)
    await expect(page.getByRole('main').getByText(concern).first()).toBeVisible()
    await openView(page, 'Check-ins flagged with a safety concern')
    await expect(page.locator('tbody tr', { hasText: concern }).first()).toBeVisible()
    await openFromSearch(page, flagged, 'Matches', flagged)
    const matchId = page.url().split('/').pop()!
    await holdForConcern(page, matchId, flagged, concern, new Date())
    await open(page, `/o/match/${matchId}`)
    expect(await shown(page, 'Status')).toBe('On hold')
  })
})
