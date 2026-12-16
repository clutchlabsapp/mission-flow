// Mentoring process 1: from mentor application to approved mentor. The
// recruitment coordinator moves each applicant through every safety step,
// so no mentor is matched before they're cleared; the program manager then
// sees them approved in the pipeline.
//
// Varies each run: the order the checks come back in, a check that fails
// (the application is declined), an applicant who drops out after the
// interview, and an old check that has expired and must be redone.
import { expect, test } from '../../../lib/fixtures.ts'
import { isoDate, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { newRecord, shown } from '../../../lib/ui/records.ts'
import { group, openView } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import {
  CHECKS, MANAGER, RECRUITER, aMentor, applicationName, applyOnline, approve, decline, interviewAndRequestChecks, recordCheck, takeApplication,
} from '../work.ts'

const day = (offset: number) => new Date(Date.now() + offset * 86_400_000)

test('a mentor applies and is approved', async ({ page, browser, baseURL, rand }) => {
  test.setTimeout(8 * 60_000)
  const m = aMentor(rand)
  const outcome = rand.weighted({ approved: 6, failed: 2, dropped: 1 })
  const failing = rand.pick(CHECKS)
  const renew = outcome === 'approved' && rand.chance(0.4)
  const order = rand.some([0, 1, 2], 3, 3)
  test.info().annotations.push({
    type: 'varies',
    description: `${outcome}${outcome === 'failed' ? ` on the ${failing.toLowerCase()} check` : ''}, checks back in order ${order.map((i) => CHECKS[i]).join(', ')}${renew ? ', an expired check redone' : ''}`,
  })

  await test.step('they apply at /f/mentor', () => applyOnline(browser, baseURL, rand, m))

  let appId = ''
  let checks: string[] = []
  await test.step('recruitment takes the application, interviews them and asks for the checks', async () => {
    await signIn(page, RECRUITER, PASSWORD)
    appId = await takeApplication(page, m, new Date(), true)
    await open(page, `/o/mentorApplication/${appId}`)
    expect(await shown(page, 'Stage')).toBe('Applied')
    checks = await interviewAndRequestChecks(page, appId, m, new Date())
  })

  if (outcome === 'dropped') {
    await test.step('they stop answering, so recruitment declines the application', () => decline(page, appId))
  } else {
    await test.step('recruitment records each check as it comes back', async () => {
      let clearedUntil = day(730)
      for (const i of order) {
        if (outcome === 'failed' && CHECKS[i] === failing) {
          await recordCheck(page, checks[i], 'Failed', new Date())
          await decline(page, appId)
          return
        }
        if (renew && CHECKS[i] === 'References') {
          // Their references were checked for another program two years
          // ago; that check has run out, so a new one is asked for.
          await recordCheck(page, checks[i], 'Clear', day(-740), day(-10))
          checks[i] = await newRecord(page, 'backgroundCheck', {
            Check: `References check (renewed) – ${m.full}`, Application: { find: m.full, pick: applicationName(m) },
            'Check type': 'References', Requested: isoDate(new Date()), Result: 'Pending',
          })
        }
        const expires = day(rand.int(500, 730))
        if (expires < clearedUntil) clearedUntil = expires
        await recordCheck(page, checks[i], 'Clear', new Date(), expires)
      }
      await approve(page, appId, day(1), clearedUntil)
      expect(await shown(page, 'Stage')).toBe('Approved')
    })
  }
  await signOut(page)

  await test.step('the program manager sees where they stand in the pipeline', async () => {
    await signIn(page, MANAGER, PASSWORD)
    await openView(page, 'Mentor pipeline by stage')
    await expect(group(page, outcome === 'approved' ? 'Approved' : 'Declined').getByText(applicationName(m))).toBeVisible()
  })
})
