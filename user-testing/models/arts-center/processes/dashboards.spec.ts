// Arts center process 6: the front desk reads the dashboards. They sell a
// membership that ends within the month and put one student on a waitlist,
// so the tiles have something to count; the front desk is offered only the
// dashboards their profile shares, and a tile whose view is not shared with
// them says so in place of a number. The development director, looking at
// the same dashboard, gets that tile's figure; Classes is not shared with
// their profile, so it is not offered to them.
//
// Varies each run: the plan and how soon the membership ends, the course
// the student takes, and whether the student enrolls or waits for a place.
import { expect, test } from '../../../lib/fixtures.ts'
import { type Someone, someone } from '../../../lib/people.ts'
import { isoDate, signIn, signOut } from '../../../lib/ui/basics.ts'
import { newRecord, shown } from '../../../lib/ui/records.ts'
import { says } from '../../../lib/language.ts'
import { dashboardNames, openDashboard, tile, tileComplaint, tileFigure, tileMeasure, tileTitles } from '../../../lib/ui/dashboards.ts'
import { openView, viewTotal } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { COURSES, PLANS } from '../starter.ts'

const FRONT_DESK = 'rosa@arts.example.org'
const DEVELOPMENT = 'tomas@arts.example.org'

const today = new Date()
const day = (offset: number) => isoDate(new Date(today.getFullYear(), today.getMonth(), today.getDate() + offset))

test('the front desk reads the dashboards', async ({ page, rand }) => {
  test.setTimeout(6 * 60_000)
  const plan = rand.pick(PLANS)
  // A membership that ends in the next 30 days, but not today: the view
  // counts days, so it must be safely inside the window for the whole run.
  const endsIn = rand.int(3, 28)
  const adult = someone(rand)
  if (!adult.email) adult.email = `member${rand.int(1, 99999)}@example.com`
  const student = someone(rand)
  const course = rand.pick(COURSES)
  const waitlisted = rand.chance(0.5)
  test.info().annotations.push({
    type: 'varies',
    description: `${plan.name}, ends in ${endsIn} days, ${course.title}, ${waitlisted ? 'waitlisted' : 'enrolled'}`,
  })

  await signIn(page, FRONT_DESK, PASSWORD)

  await test.step('front desk sells a membership that ends within the month', async () => {
    await newRecord(page, 'person', {
      'First Name': adult.first, 'Last Name': adult.last, Email: adult.email,
      ...(adult.phone ? { Phone: adult.phone } : {}), Type: 'Supporter',
    })
    await newRecord(page, 'person', {
      'First Name': student.first, 'Last Name': student.last,
      ...(student.email ? { Email: student.email } : {}),
      ...(student.phone ? { Phone: student.phone } : {}), Type: 'Program Participant',
    })
    await newRecord(page, 'member', {
      'Member name': adult.full,
      Person: { find: adult.last, pick: adult.full }, Plan: { find: plan.name },
      'Start date': isoDate(new Date(today.getFullYear() - 1, today.getMonth(), today.getDate())),
      'End date': day(endsIn), Status: 'Active',
    })
    expect(await shown(page, 'End date')).toContain(day(endsIn))
  })

  await test.step('front desk puts a student in or on the waitlist for a course', async () => {
    await newRecord(page, 'enrollment', {
      Enrollment: `${student.full} – ${course.title}`,
      Course: { find: course.title }, Student: { find: student.last, pick: student.full },
      Member: { find: adult.last, pick: adult.full },
      Status: waitlisted ? 'Waitlist' : 'Enrolled',
    })
    expect(await shown(page, 'Status')).toContain(waitlisted ? 'Waitlist' : 'Enrolled')
  })

  await test.step('front desk is offered only the two dashboards their profile shares', async () => {
    const names = await dashboardNames(page)
    expect(names.sort()).toEqual(['Classes', 'Membership'])
    expect(names).not.toContain('Development')
  })

  let ending = 0
  await test.step('the Membership dashboard counts the membership that ends soon', async () => {
    await openDashboard(page, 'Membership')
    expect(await tileTitles(page)).toEqual(['Members by plan', 'Ending in 30 days', 'Revenue by source'])
    ending = await tileFigure(page, 'Ending in 30 days')
    expect(ending).toBeGreaterThanOrEqual(1)
    // A chart tile draws a shape, not a number: it says what it counts but
    // shows no figure of its own.
    expect(says(await tileMeasure(page, 'Members by plan'), 'records'), 'it counts records').toBe(true)
    await expect(tile(page, 'Members by plan').locator('.tile-metric')).toHaveCount(0)
    await openView(page, 'Memberships ending in the next 30 days')
    expect(ending, 'the tile and the view count the same memberships').toBe(await viewTotal(page))
  })

  await test.step('the Classes dashboard counts the waitlist', async () => {
    await openDashboard(page, 'Classes')
    const waiting = await tileFigure(page, 'On a waitlist')
    if (waitlisted) expect(waiting).toBeGreaterThanOrEqual(1)
    await openView(page, 'Waitlisted students by course')
    expect(waiting, 'the tile and the view count the same students').toBe(await viewTotal(page))
  })

  await test.step('the money tile on the Membership dashboard refuses the front desk', async () => {
    await openDashboard(page, 'Membership')
    expect(await tileComplaint(page, 'Revenue by source')).toBe("This tile's view is gone, or is not shared with you")
    await signOut(page)
  })

  await test.step('the development director gets that tile, and the same figure elsewhere', async () => {
    await signIn(page, DEVELOPMENT, PASSWORD)
    const names = await dashboardNames(page)
    expect(names.sort(), 'Membership and Development are shared with them, Classes is not').toEqual(['Development', 'Membership'])
    await openDashboard(page, 'Membership')
    expect(await tileComplaint(page, 'Revenue by source')).toBe('')
    expect(says(await tileMeasure(page, 'Revenue by source'), 'sum of amount'), 'it adds up the amounts').toBe(true)
    expect(await tileFigure(page, 'Ending in 30 days'), 'the same tile for another profile').toBe(ending)
    await signOut(page)
  })
})
