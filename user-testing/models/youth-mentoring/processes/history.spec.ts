// Mentoring process 6: a match keeps its own history. The program manager
// enrols a young person and pairs them with a mentor already cleared; the
// admin hands the match to a match support specialist, who logs a check-in,
// and the manager closes the match with a reason. The match's own History
// then tells that story back, newest change first, saying what changed,
// the value before and after, and who made each one.
//
// Varies each run: the young person, which cleared mentor takes the match,
// which specialist it is handed to, and why the match closed.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { history, shown } from '../../../lib/ui/records.ts'
import { isoDate, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { PASSWORD } from '../spec.ts'
import { MENTORS, SCHOOLS } from '../starter.ts'
import {
  CLOSE_REASONS, MANAGER, SPECIALISTS, aYouth, checkIn, closeMatch, enrollYouth, handOver, makeMatch, matchName,
} from '../work.ts'

/** What the audit trail shows for a value that was blank. */
const blank = '—'

test('a match keeps its own history', async ({ page, rand }) => {
  test.setTimeout(8 * 60_000)
  const cleared = MENTORS.filter((m) => m.clearedUntil > 0)
  const mentor = rand.pick(cleared)
  const specialist = rand.pick(SPECIALISTS)
  const reason = rand.pick(CLOSE_REASONS)
  const y = aYouth(rand, SCHOOLS)
  const match = matchName(mentor, y)
  const call = { date: new Date(), spokeWith: 'Guardian' as const, meetings: rand.int(2, 8), hours: rand.int(3, 20) }
  test.info().annotations.push({
    type: 'varies',
    description: `${mentor.full} takes ${y.full}; the match goes to ${specialist.name} and closes as ${reason}`,
  })

  let youthId = ''
  let matchId = ''
  await test.step('the manager enrols a young person and matches them', async () => {
    await signIn(page, MANAGER, PASSWORD)
    youthId = await enrollYouth(page, y, new Date(), false)
    matchId = await makeMatch(page, y, youthId, mentor, new Date())

    // A match made today has one line of history: the moment it was made.
    await open(page, `/o/match/${matchId}`)
    const made = await history(page)
    expect(made.length, 'history lines on a match made today').toBe(1)
    expect(made[0].what, 'the only line').toBe('Created')
    expect(made[0].by, 'who made the match').toBe('Nadia Brooks')
    expect(made[0].from, 'nothing before it was made').toBe(blank)
    expect(made[0].to, 'a snapshot of the match as it was made').toContain(`Match: ${match}`)
    await signOut(page)
  })

  await test.step('the admin hands it over, the specialist checks in, the manager closes it', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await handOver(page, matchId, match, specialist.name, new Date())
    await signOut(page)
    await signIn(page, specialist.email, PASSWORD)
    await checkIn(page, matchId, match, call)
    await signOut(page)
    await signIn(page, MANAGER, PASSWORD)
    await closeMatch(page, matchId, youthId, reason)
    await signOut(page)
  })

  await test.step('the match reads as closed', async () => {
    await signIn(page, MANAGER, PASSWORD)
    await open(page, `/o/match/${matchId}`)
    expect(await shown(page, 'Status'), 'Status').toBe('Closed')
    expect(await shown(page, 'Close reason'), 'Close reason').toBe(reason)
    expect(await shown(page, 'Last check-in'), 'Last check-in').toBe(isoDate(call.date))
    await signOut(page)
  })

  await test.step('the match tells back every change, newest first', async () => {
    await signIn(page, MANAGER, PASSWORD)
    await open(page, `/o/match/${matchId}`)
    const rows = await history(page)
    const whats = rows.map((r) => r.what)
    expect(whats, 'every change to the match is listed').toEqual(expect.arrayContaining([
      'Status', 'Close reason', 'Last check-in', 'Owner changed', 'Created',
    ]))
    expect(whats.at(-1), 'the oldest line is still the one it was made').toBe('Created')
    // Newest first, so an older change sits lower down the list.
    expect(whats.indexOf('Owner changed'), 'the handover is older than the check-in, so it is listed below it').toBeGreaterThan(whats.indexOf('Last check-in'))
    expect(whats.indexOf('Last check-in'), 'the check-in is older than the close, so it is listed below it').toBeGreaterThan(whats.indexOf('Status'))

    const line = (what: string) => {
      const found = rows.filter((r) => r.what === what)
      expect(found.length, `lines for "${what}"`).toBe(1)
      return found[0]
    }

    const closed = line('Status')
    expect(closed.from, 'Status before the close').toBe('Active')
    expect(closed.to, 'Status after the close').toBe('Closed')
    expect(closed.by, 'who closed the match').toBe('Nadia Brooks')

    const why = line('Close reason')
    expect(why.from, 'no reason before the close').toBe(blank)
    expect(why.to, 'the reason given').toBe(reason)
    expect(why.by, 'who gave the reason').toBe('Nadia Brooks')

    const lastCall = line('Last check-in')
    expect(lastCall.from, 'the match had no check-in before').toBe(blank)
    expect(lastCall.to, 'the date the specialist noted').toBe(isoDate(call.date))
    expect(lastCall.by, 'who noted the check-in').toBe(specialist.name)

    const handed = line('Owner changed')
    expect(handed.from, 'who owned the match before').toBe('Nadia Brooks')
    expect(handed.to, 'who owns it now').toBe(specialist.name)
    expect(handed.by, 'only the admin could hand it over').toBe('Administrator')
    await signOut(page)
  })

  await test.step('the young person keeps their own history, not the match\'s', async () => {
    await signIn(page, MANAGER, PASSWORD)
    await open(page, `/o/youthProfile/${youthId}`)
    expect(await shown(page, 'Status'), 'the youth is closed with the match').toBe('Closed')
    const rows = await history(page)
    expect(rows.map((r) => r.what), 'the youth\'s own lines').toEqual(['Status', 'Status', 'Created'])
    expect(rows[0].to, 'closed with the match').toBe('Closed')
    expect(rows[1].to, 'matched before that').toBe('Matched')
    expect(rows[2].what, 'the oldest line is the enrolment').toBe('Created')
    await signOut(page)
  })
})
