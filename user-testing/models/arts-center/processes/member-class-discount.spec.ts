// Arts center process 1: a member signs up for a class at a discount.
// The front desk sells a membership and enrolls a student at the member
// price in one visit; the education director sees the course fill up.
//
// Varies each run: the plan, a family that already joined online at
// /f/join, a course that is full (the student goes on the waitlist), and a
// sibling enrolled in the same visit.
import { expect, test } from '../../../lib/fixtures.ts'
import { type Someone, someone } from '../../../lib/people.ts'
import type { Rand } from '../../../lib/random.ts'
import { isoDate, signIn, signOut } from '../../../lib/ui/basics.ts'
import { entry, moveEntry, openEntries } from '../../../lib/ui/entries.ts'
import { newRecord, sendForm, shown } from '../../../lib/ui/records.ts'
import { visitor } from '../../../lib/ui/visitor.ts'
import { groupCount, openView } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { COURSES, type Course, PLANS } from '../starter.ts'

const FRONT_DESK = 'rosa@arts.example.org'
const EDUCATION = 'priya@arts.example.org'

const today = new Date()
const inMonths = (n: number) => isoDate(new Date(today.getFullYear(), today.getMonth() + n, today.getDate()))

/** Who is in the family, and their ages. */
interface Student extends Someone { age: number }

/** A course for someone that age; `small` picks the one with 2 places for a teen. */
function courseFor(rand: Rand, age: number, small: boolean): Course {
  const range = age < 13 ? 'Kids 6-12' : age < 18 ? 'Teens 13-17' : 'Adults'
  if (small && range === 'Teens 13-17') return COURSES.find((c) => c.capacity === 2)!
  return rand.pick(COURSES.filter((c) => c.ageRange === range || c.ageRange === 'All ages'))
}

/** Dues as the Join form works them out: families pay per person. */
const dues = (plan: string, household: number) =>
  plan === 'Patron' ? 250 : plan === 'Family' ? 120 + 15 * household : 60

test('a member signs up for a class at a discount', async ({ page, browser, baseURL, rand }) => {
  // Draw the plan once: drawn inside find(), each plan compared would get a
  // new draw, and none of them might match.
  const planName = rand.weighted({ Individual: 4, Family: 4, Patron: 1 })
  const plan = PLANS.find((p) => p.name === planName)!
  const family = plan.name === 'Family'
  const adult = someone(rand)
  // The Join form needs an email; the 5% without one only join at the desk.
  if (!adult.email) adult.email = `member${rand.int(1, 99999)}@example.com`
  const kids: Student[] = family
    ? Array.from({ length: rand.chance(0.4) ? 2 : 1 }, () => ({ ...someone(rand, adult.last), age: rand.int(6, 17) }))
    : []
  const students: Student[] = family ? kids : [{ ...adult, age: rand.int(19, 80) }]
  const joinedOnline = rand.chance(0.3)
  const small = rand.chance(0.25)
  const household = kids.map((k) => ({ Name: k.full, Age: k.age }))
  const owed = dues(plan.name, household.length)
  const memberName = family ? `${adult.last} family` : adult.full
  test.info().annotations.push({ type: 'varies', description: `${plan.name}, ${students.length} student(s), ${joinedOnline ? 'joined online' : 'joins at the desk'}${small ? ', tries the small course' : ''}` })

  if (joinedOnline) {
    await test.step('the family joins online at /f/join', async () => {
      const device = await visitor(browser, baseURL, rand)
      const tab = await device.newPage()
      await sendForm(tab, 'join', {
        'First name': adult.first, 'Last name': adult.last, Email: adult.email, Phone: adult.phone,
        Plan: plan.name, ...(family ? { 'Household members': household } : {}),
      })
      await device.close()
    })
  }

  await signIn(page, FRONT_DESK, PASSWORD)

  let adultName = adult.full
  await test.step('front desk adds the people and household', async () => {
    if (joinedOnline) {
      await openEntries(page, 'Join or renew')
      await expect(entry(page, adult.first, adult.last).first()).toBeVisible()
    }
    let groupName: string | undefined
    if (family) {
      groupName = `${adult.last} household`
      await newRecord(page, 'group', { Name: groupName, Type: 'Family' })
    }
    const person = (p: Someone) => ({
      'First Name': p.first, 'Last Name': p.last,
      ...(p.email ? { Email: p.email } : {}), Phone: p.phone, Type: 'Supporter',
      ...(groupName ? { 'Primary Group': { find: groupName } } : {}),
    })
    await newRecord(page, 'person', person(adult))
    adultName = await page.getByRole('heading', { level: 1 }).innerText()
    for (const kid of kids) await newRecord(page, 'person', { ...person({ ...kid, email: '' }), Type: 'Program Participant' })
  })

  await test.step('front desk sells the membership and takes the dues', async () => {
    await newRecord(page, 'member', {
      'Member name': memberName,
      Person: { find: adult.last, pick: adultName }, Plan: { find: plan.name },
      'Start date': isoDate(today), 'End date': inMonths(plan.months), Status: 'Active',
      'Auto-renew': rand.chance(0.5),
    })
    await newRecord(page, 'transaction', {
      Direction: 'Incoming', Amount: owed, Stage: 'Received', Date: isoDate(today),
      Method: rand.pick(['Card', 'Cash', 'Check']), Person: { find: adult.last, pick: adultName }, 'Revenue source': 'Dues',
    })
    await expect(page.getByText(`$${owed.toFixed(2)}`).first()).toBeVisible()
    if (joinedOnline) {
      await openEntries(page, 'Join or renew')
      await moveEntry(entry(page, adult.first, adult.last).first(), 'Member created')
    }
  })

  const enrolled: { student: Student; course: Course; paid: number }[] = []
  const before = new Map<string, number>()
  for (const student of students) {
    const course = courseFor(rand, student.age, small)
    await test.step(`front desk enrolls ${student.first} in ${course.title}`, async () => {
      await openView(page, 'Enrollments by course')
      const taken = await groupCount(page, course.title) + enrolled.filter((e) => e.course === course).length
      if (!before.has(course.title)) before.set(course.title, await groupCount(page, course.title))
      const full = taken >= course.capacity
      const paid = Math.round(course.fee * (100 - plan.discount)) / 100
      await newRecord(page, 'enrollment', {
        Enrollment: `${student.full} – ${course.title}`,
        Course: { find: course.title }, Student: { find: student.last, pick: student.full },
        Member: { find: adult.last, pick: memberName }, Status: full ? 'Waitlist' : 'Enrolled',
        ...(full ? {} : { 'Discount applied': plan.discount, 'Paid amount': paid }),
      })
      if (full) return
      expect(await shown(page, 'Paid amount')).toContain(paid.toFixed(2))
      enrolled.push({ student, course, paid })
    })
  }

  if (enrolled.length) {
    await test.step('front desk records the class payment', async () => {
      const total = enrolled.reduce((sum, e) => sum + e.paid, 0)
      await newRecord(page, 'transaction', {
        Direction: 'Incoming', Amount: total, Stage: 'Received', Date: isoDate(today),
        Method: 'Card', Person: { find: adult.last, pick: adultName }, 'Revenue source': 'Class fees',
      })
    })
  }
  await signOut(page)

  await test.step('the education director sees the courses fill', async () => {
    await signIn(page, EDUCATION, PASSWORD)
    await openView(page, 'Enrollments by course')
    for (const [title, count] of before) {
      const added = enrolled.filter((e) => e.course.title === title).length
      expect(await groupCount(page, title), title).toBe(count + added)
    }
    await signOut(page)
  })
})
