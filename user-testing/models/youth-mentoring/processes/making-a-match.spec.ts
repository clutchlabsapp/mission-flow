// Mentoring process 2: making a match. The program manager pairs the young
// person who has waited longest with a mentor who shares their interests;
// the admin hands the match to a match support specialist with a task for
// the first check-in; the specialist sees it on their home page, and the
// other specialist does not.
//
// Varies each run: which specialist takes the match, and a first choice of
// mentor whose background checks ran out after approval, which Mission
// Flow must refuse.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { signIn, signOut } from '../../../lib/ui/basics.ts'
import { search } from '../../../lib/ui/search.ts'
import { openView } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { MATCHES, MENTORS, YOUTH } from '../starter.ts'
import { MANAGER, SPECIALISTS, handOver, makeMatch, matchName } from '../work.ts'

test('the youth who has waited longest is matched', async ({ page, rand }) => {
  test.setTimeout(8 * 60_000)
  const specialist = rand.pick(SPECIALISTS)
  const other = SPECIALISTS.find((s) => s !== specialist)!
  const expiredFirst = rand.chance(0.5)
  test.info().annotations.push({ type: 'varies', description: `${specialist.name}'s match${expiredFirst ? ', an expired mentor tried first' : ''}` })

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

    // Free, cleared mentors, the one sharing most interests first.
    const busy = new Set<number>(MATCHES.map((m) => m.mentor))
    const free = MENTORS.filter((m, i) => !busy.has(i) && m.clearedUntil > 0)
      .sort((a, b) => b.interests.filter((t) => y!.interests.includes(t)).length - a.interests.filter((t) => y!.interests.includes(t)).length)
    if (expiredFirst) {
      const expired = MENTORS.find((m) => m.clearedUntil < 0)!
      await expect(makeMatch(page, y!, youthId, expired, new Date())).rejects.toThrow(/background checks are current/)
    }
    const mentor = free[0]
    name = matchName(mentor, y!)
    matchId = await makeMatch(page, y!, youthId, mentor, new Date())
    await signOut(page)
  })

  await test.step(`the admin hands it to ${specialist.name} with a first check-in task`, async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await handOver(page, matchId, name, specialist.name, new Date(Date.now() + 7 * 86_400_000))
    await signOut(page)
  })

  await test.step(`${specialist.name} sees the match and the task`, async () => {
    await signIn(page, specialist.email, PASSWORD)
    await expect(page.getByRole('main').getByText(name)).toBeVisible()
    await expect(await search(page, `First check-in: ${name}`, 'Tasks')).toHaveCount(1)
    await signOut(page)
  })

  await test.step(`${other.name} cannot see it`, async () => {
    await signIn(page, other.email, PASSWORD)
    await expect(page.getByRole('main').getByText(name)).toHaveCount(0)
    await expect(await search(page, name, 'Matches')).toHaveCount(0)
  })
})
