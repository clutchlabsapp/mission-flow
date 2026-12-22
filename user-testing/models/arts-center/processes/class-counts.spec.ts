// Arts center process 4: a new course fills, someone drops out, and the
// waitlist moves up. The course's own numbers (enrolled, waitlisted, fees
// collected and places left) are roll-ups and a formula on them, so they
// must follow every change without anyone typing them in.
//
// Varies each run: the course's size and fee, which students are members,
// who drops out, and whether they are marked Withdrawn or their
// enrollment is deleted outright by the admin.
import { expect, test } from '../../../lib/fixtures.ts'
import { type Someone, someone } from '../../../lib/people.ts'
import { ADMIN } from '../../../lib/server.ts'
import { open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { editRecord, newRecord, shown } from '../../../lib/ui/records.ts'
import { cell, figure, openView } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { ARTISTS, TERM } from '../starter.ts'
import { addPerson } from '../work.ts'

const FRONT_DESK = 'rosa@arts.example.org'
const EDUCATION = 'priya@arts.example.org'

interface Seat { who: Someone; name: string; member: boolean; id: string; status: 'Enrolled' | 'Waitlist' }

test('a course fills, one drops out and the waitlist moves up', async ({ page, rand }) => {
  test.setTimeout(8 * 60_000)
  const capacity = rand.int(2, 4)
  const fee = rand.pick([80, 95, 120, 150])
  const title = `Raku firing ${rand.int(100, 999)}`
  const paid = (s: Seat) => (s.member ? fee * 0.9 : fee)
  const seats: Seat[] = Array.from({ length: capacity + 1 }, (_, i) => ({
    who: someone(rand), name: '', member: rand.chance(0.4), id: '', status: i < capacity ? 'Enrolled' : 'Waitlist',
  }))
  const leaving = rand.int(0, capacity - 1)
  const deleted = rand.chance(0.5)
  test.info().annotations.push({
    type: 'varies',
    description: `${capacity} places at $${fee}; student ${leaving + 1} ${deleted ? 'has their enrollment deleted' : 'withdraws'}`,
  })

  /** The course page, read again until it shows what it should. A person
   *  would reload it. Counts and sums of nothing show 0, not a blank. */
  async function courseShows(id: string, want: { enrolled: number; waitlisted: number; fees: number }) {
    await expect(async () => {
      await open(page, `/o/course/${id}`)
      expect(figure(await shown(page, 'Enrolled')), 'Enrolled').toBe(want.enrolled)
      expect(figure(await shown(page, 'Waitlisted')), 'Waitlisted').toBe(want.waitlisted)
      expect(figure(await shown(page, 'Fees collected')), 'Fees collected').toBeCloseTo(want.fees, 2)
      expect(figure(await shown(page, 'Places left')), 'Places left').toBe(capacity - want.enrolled)
    }).toPass({ timeout: 15_000 })
  }
  const totals = () => {
    const enrolled = seats.filter((s) => s.status === 'Enrolled')
    return {
      enrolled: enrolled.length,
      waitlisted: seats.filter((s) => s.status === 'Waitlist').length,
      fees: enrolled.reduce((sum, s) => sum + paid(s), 0),
    }
  }

  let courseId = ''
  await test.step('the education director adds the course', async () => {
    await signIn(page, EDUCATION, PASSWORD)
    const artist = ARTISTS[rand.int(0, ARTISTS.length - 1)]
    courseId = await newRecord(page, 'course', {
      'Course title': title, Term: { find: TERM }, 'Teaching artist': { find: artist.last, pick: `${artist.first} ${artist.last}` },
      Room: 'Ceramics studio', 'Day and time': 'Sun 2–5pm', Sessions: 4, Capacity: capacity, Fee: fee, 'Age range': 'Adults',
    })
    await courseShows(courseId, { enrolled: 0, waitlisted: 0, fees: 0 })
    await signOut(page)
  })

  await test.step('front desk fills it and starts a waitlist', async () => {
    await signIn(page, FRONT_DESK, PASSWORD)
    for (const s of seats) {
      s.name = await addPerson(page, s.who, 'Program Participant')
      s.id = await newRecord(page, 'enrollment', {
        Enrollment: `${s.name} – ${title}`, Course: { find: title.slice(0, 8), pick: title },
        Student: { find: s.who.last, pick: s.name }, Status: s.status,
        ...(s.status === 'Enrolled' ? { 'Discount applied': s.member ? 10 : 0, 'Paid amount': paid(s) } : {}),
      })
    }
    await courseShows(courseId, totals())
  })

  await test.step(`student ${leaving + 1} drops out`, async () => {
    const s = seats[leaving]
    if (deleted) {
      await signOut(page)
      await signIn(page, ADMIN.email, ADMIN.password)
      await open(page, `/o/enrollment/${s.id}`)
      page.once('dialog', (d) => d.accept())
      await page.getByRole('button', { name: 'Delete', exact: true }).click()
      await page.waitForURL((u) => !u.pathname.endsWith(s.id))
      seats.splice(leaving, 1)
      await signOut(page)
      await signIn(page, FRONT_DESK, PASSWORD)
    } else {
      await editRecord(page, 'enrollment', s.id, { Status: 'Withdrawn' })
      ;(s as { status: string }).status = 'Withdrawn'
    }
    await courseShows(courseId, totals())
  })

  await test.step('the first on the waitlist takes the place', async () => {
    const s = seats.find((x) => x.status === 'Waitlist')!
    s.status = 'Enrolled'
    await editRecord(page, 'enrollment', s.id, { Status: 'Enrolled', 'Discount applied': s.member ? 10 : 0, 'Paid amount': paid(s) })
    await courseShows(courseId, totals())
    await signOut(page)
  })

  await test.step('the education director sees it full in Course fill', async () => {
    await signIn(page, EDUCATION, PASSWORD)
    await openView(page, 'Course fill')
    const want = totals()
    expect(figure(await cell(page, title, 'Enrolled'))).toBe(want.enrolled)
    expect(figure(await cell(page, title, 'Places left'))).toBe(0)
    expect(figure(await cell(page, title, 'Waitlisted'))).toBe(0)
    expect(figure(await cell(page, title, 'Fees collected'))).toBeCloseTo(want.fees, 2)
  })
})
