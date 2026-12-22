// Mentoring process 7: the recruitment checkers read the match file. Matches
// are private, so at first only the person who owns one can open it. A group
// set up with the model shares every match with the readers group, and the
// recruitment coordinator sits in the group inside that one: she opens a match
// the program manager has just made, and because the rule says Read and edit
// she can put it on hold while its specialist waits for the admin to hand it
// over. The specialist who has not taken it, in the support team group that
// no match rule shares with, reads none of it - their profile may open
// Matches, but no rule reaches them.
//
// Varies each run: which specialist is left out, the start date, and which
// reader tries the match first.
import { expect, test } from '../../../lib/fixtures.ts'
import { isoDate, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { editRecord, shown } from '../../../lib/ui/records.ts'
import { search } from '../../../lib/ui/search.ts'
import { openView } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { MATCHES, MENTORS, YOUTH } from '../starter.ts'
import { MANAGER, RECRUITER, SPECIALISTS, makeMatch, matchName } from '../work.ts'

test('the recruitment checkers read the match file', async ({ page, rand }) => {
  test.setTimeout(8 * 60_000)
  const left = rand.pick(SPECIALISTS)
  const start = new Date(Date.now() - rand.int(0, 20) * 86_400_000)
  // Whether the specialist who cannot see the match tries before the checker
  // who can, so neither of them is simply reading after the other's doing.
  const checkerFirst = rand.chance(0.5)
  test.info().annotations.push({
    type: 'varies',
    description: `${left.name} left out; the match starts ${isoDate(start)}; `
      + `${checkerFirst ? 'the checker reads first' : 'the specialist tries first'}`,
  })

  let matchId = ''
  let name = ''
  await test.step('the program manager matches the youth at the top of the waiting list', async () => {
    await signIn(page, MANAGER, PASSWORD)
    await openView(page, 'Youth waiting to be matched')
    const top = page.locator('tbody tr').first()
    const youthName = (await top.locator('td').first().innerText()).trim()
    const y = YOUTH.find((y) => y.full === youthName)
    expect(y, `"${youthName}" is one of the waiting youth`).toBeTruthy()
    await top.locator('td').first().getByRole('link').click()
    await page.waitForURL(/\/o\/youthProfile\/[0-9A-Fa-f-]{36}$/)
    const youthId = page.url().split('/').pop()!

    // A free mentor whose checks are cleared: the ones the first day's matches
    // already use are taken, and an expired one would break the match's rule.
    const busy = new Set<number>(MATCHES.map((m) => m.mentor))
    const free = MENTORS.filter((m, i) => !busy.has(i) && m.clearedUntil > 0)
      .sort((a, b) => b.interests.filter((t) => y!.interests.includes(t)).length
        - a.interests.filter((t) => y!.interests.includes(t)).length)
    const mentor = free[0]
    name = matchName(mentor, y!)
    matchId = await makeMatch(page, y!, youthId, mentor, start)
    await signOut(page)
  })

  /** The checker, who is in the group inside the one the rule shares with,
   *  and nowhere in that one herself. */
  async function checkerReads() {
    await signIn(page, RECRUITER, PASSWORD)
    await open(page, `/o/match/${matchId}`)
    expect(await shown(page, 'Match'), 'the checker opens the match').toBe(name)
    expect(await shown(page, 'Status'), 'the match is active').toBe('Active')
    expect(await shown(page, 'Start date'), 'the match starts when the manager said').toBe(isoDate(start))
    // The rule says Read and edit, so she may hold the match the manager made.
    await editRecord(page, 'match', matchId, { Status: 'On hold' })
    await signOut(page)
  }

  /** The specialist who has not taken the match: no row, and the address refuses. */
  async function specialistSeesNothing() {
    await signIn(page, left.email, PASSWORD)
    const rows = await search(page, name, 'Matches')
    expect(await rows.count(), `no match row for ${left.name}`).toBe(0)
    await open(page, `/o/match/${matchId}`)
    const alert = page.locator('.alert.alert-danger')
    await expect(alert, 'the match refuses to open').toBeVisible()
    expect(await alert.innerText(), 'the reason on screen').toContain('You do not have access')
    await signOut(page)
  }

  await test.step('the checker reads it through the group inside, the specialist does not', async () => {
    for (const read of checkerFirst ? [checkerReads, specialistSeesNothing] : [specialistSeesNothing, checkerReads]) await read()
  })

  await test.step('the manager sees the match on hold', async () => {
    await signIn(page, MANAGER, PASSWORD)
    await open(page, `/o/match/${matchId}`)
    expect(await shown(page, 'Status'), 'the checker\'s edit stuck').toBe('On hold')
    expect(await shown(page, 'Match'), 'still the same match').toBe(name)
    await signOut(page)
  })

  await test.step('the specialist reads none of it after the hold', async () => {
    await specialistSeesNothing()
  })
})
