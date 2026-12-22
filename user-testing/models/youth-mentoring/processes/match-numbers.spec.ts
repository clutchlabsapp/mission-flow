// Mentoring process 4: a match's numbers keep themselves. A specialist logs
// the month's calls for one of their matches, catching up on older ones
// out of order. The match's Check-ins, Latest check-in and Hours this year
// are roll-ups, so they must be right however the check-ins arrive.
//
// Then the rule that a match needs a cleared mentor: roll-ups re-check the
// match whenever a check-in changes it, so once the mentor's clearance has
// lapsed, the other specialist cannot log a check-in until recruitment
// renews it.
//
// Varies each run: how many check-ins, their dates and hours, and the order
// they are logged in.
import { expect, test } from '../../../lib/fixtures.ts'
import { isoDate, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { editRecord, shown } from '../../../lib/ui/records.ts'
import { openFromSearch } from '../../../lib/ui/search.ts'
import { figure } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { MATCHES, MENTORS, YOUTH } from '../starter.ts'
import { type CheckIn, RECRUITER, SPECIALISTS, applicationName, checkIn, matchName } from '../work.ts'

const DAY = 86_400_000

test('a match’s numbers keep themselves', async ({ page, rand }) => {
  test.setTimeout(8 * 60_000)
  const m = MATCHES[0]
  const name = matchName(MENTORS[m.mentor], YOUTH[m.youth])
  const specialist = SPECIALISTS.find((s) => s.name === m.specialist)!
  const calls: CheckIn[] = Array.from({ length: rand.int(2, 4) }, () => ({
    date: new Date(Date.now() - rand.int(0, m.startedDaysAgo - 1) * DAY),
    spokeWith: rand.pick(['Mentor', 'Youth', 'Guardian'] as const), meetings: rand.int(1, 4), hours: rand.int(1, 8),
  }))
  const order = rand.some([...calls.keys()], calls.length)
  test.info().annotations.push({ type: 'varies', description: `${calls.length} check-ins, logged in the order ${order.map((i) => i + 1).join(', ')}` })

  let matchId = ''
  await test.step(`${specialist.name} logs the match’s check-ins`, async () => {
    await signIn(page, specialist.email, PASSWORD)
    await openFromSearch(page, name, 'Matches', name)
    matchId = page.url().split('/').pop()!
    for (const i of order) await checkIn(page, matchId, name, calls[i])
  })

  await test.step('the match shows its count, latest date and hours this year', async () => {
    const year = new Date().getUTCFullYear()
    await expect(async () => {
      await open(page, `/o/match/${matchId}`)
      expect(figure(await shown(page, 'Check-ins')), 'Check-ins').toBe(calls.length)
      expect(await shown(page, 'Latest check-in'), 'Latest check-in').toBe(calls.map((c) => isoDate(c.date)).sort().at(-1))
      expect(figure(await shown(page, 'Hours this year')), 'Hours this year')
        .toBe(calls.filter((c) => c.date.getUTCFullYear() === year).reduce((s, c) => s + c.hours, 0))
    }).toPass({ timeout: 15_000 })
    await signOut(page)
  })

  const other = MATCHES[1]
  const otherName = matchName(MENTORS[other.mentor], YOUTH[other.youth])
  const mentor = MENTORS[other.mentor]
  const otherSpecialist = SPECIALISTS.find((s) => s.name === other.specialist)!
  let appId = ''
  await test.step(`${mentor.full}’s clearance lapses`, async () => {
    await signIn(page, RECRUITER, PASSWORD)
    await openFromSearch(page, mentor.full, 'Mentor Applications', applicationName(mentor))
    appId = page.url().split('/').pop()!
    await editRecord(page, 'mentorApplication', appId, { 'Cleared until': isoDate(new Date(Date.now() - DAY)) })
    await signOut(page)
  })

  const call: CheckIn = { date: new Date(), spokeWith: 'Mentor', meetings: rand.int(1, 3), hours: rand.int(1, 5) }
  await test.step(`${otherSpecialist.name} cannot log a check-in for ${otherName}`, async () => {
    await signIn(page, otherSpecialist.email, PASSWORD)
    await openFromSearch(page, otherName, 'Matches', otherName)
    const otherId = page.url().split('/').pop()!
    await expect(checkIn(page, otherId, otherName, call)).rejects.toThrow(/whose background checks are current/)
    await signOut(page)
  })

  await test.step('recruitment renews the clearance and the check-in goes in', async () => {
    await signIn(page, RECRUITER, PASSWORD)
    await editRecord(page, 'mentorApplication', appId, { 'Cleared until': isoDate(new Date(Date.now() + 365 * DAY)) })
    await signOut(page)
    await signIn(page, otherSpecialist.email, PASSWORD)
    await openFromSearch(page, otherName, 'Matches', otherName)
    const otherId = page.url().split('/').pop()!
    await checkIn(page, otherId, otherName, call)
    await open(page, `/o/match/${otherId}`)
    expect(figure(await shown(page, 'Check-ins'))).toBeGreaterThanOrEqual(1)
    expect(await shown(page, 'Latest check-in')).toBe(isoDate(call.date))
  })
})
