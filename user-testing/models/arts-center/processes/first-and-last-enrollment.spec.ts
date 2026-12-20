// Arts center process 7: a course keeps its first and last enrollment. The
// education director adds sign-ups, typing the date each one was made, and
// the course page names the first student to enroll and shows what the most
// recent enrollment paid. An enrollment with no date there is passed over,
// and when two share a date the one made earlier wins for "first" while the
// one made later wins for "last". A course nobody has taken yet shows a dash
// where those two figures go, while its counts show 0.
//
// Varies each run: the course, the fee, and the gap between the dates.
import { expect, test } from '../../../lib/fixtures.ts'
import { type Someone, someone } from '../../../lib/people.ts'
import { isoDate, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { newRecord, shown } from '../../../lib/ui/records.ts'
import { figure } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { TERM } from '../starter.ts'
import { addPerson } from '../work.ts'

const EDUCATION = 'priya@arts.example.org'
const FRONT_DESK = 'rosa@arts.example.org'
/** A first or last with no record to pick shows this, where a count shows 0. */
const blank = '—'

const today = new Date()
const day = (offset: number) => isoDate(new Date(today.getFullYear(), today.getMonth(), today.getDate() + offset))

interface Seat { who: Someone; on?: string; paid: number; id: string }

test('a course keeps its first and last enrollment', async ({ page, rand }) => {
  test.setTimeout(8 * 60_000)
  const title = `Glass blowing ${rand.int(100, 999)}`
  const fee = rand.pick([80, 95, 120, 150])
  // Three dates, oldest to newest, far enough apart that a date typed into
  // the wrong box could not quietly land on the same day as another.
  const gap = rand.int(4, 10)
  const oldest = day(-gap * 6)
  const middle = day(-gap * 3)
  const newest = day(0)
  // Made in this order on purpose: the newest date first, so a roll-up that
  // simply took the newest record would name the wrong student.
  const seats: Seat[] = [
    { who: someone(rand), on: middle, paid: fee, id: '' },
    { who: someone(rand), on: newest, paid: fee + 11, id: '' },
    { who: someone(rand), on: oldest, paid: fee + 23, id: '' },
  ]
  const undated = { who: someone(rand), paid: fee + 37, id: '' }
  const tiedOldest = { who: someone(rand), paid: fee + 41, id: '' }
  const tiedNewest = { who: someone(rand), paid: fee + 53, id: '' }
  test.info().annotations.push({
    type: 'varies',
    description: `${title} at $${fee}, dates ${gap} days apart, first paid $${fee + 11}`,
  })

  /** The course page, read again until it shows what it should. A person
   *  would reload it. `first` and `paid` are the dash when there is no
   *  enrollment to pick from, and a number otherwise. */
  async function courseShows(id: string, want: { first: string; paid: number | string; enrolled: number }) {
    await expect(async () => {
      await open(page, `/o/course/${id}`)
      expect(await shown(page, 'First enrollment'), 'First enrollment').toBe(want.first)
      const paid = await shown(page, 'Last enrollment paid')
      if (typeof want.paid === 'string') expect(paid, 'Last enrollment paid').toBe(want.paid)
      else expect(figure(paid), 'Last enrollment paid').toBeCloseTo(want.paid, 2)
      expect(figure(await shown(page, 'Enrolled')), 'Enrolled').toBe(want.enrolled)
    }).toPass({ timeout: 15_000 })
  }

  /** The front desk adds a person and their enrollment, with its date. */
  async function enroll(seat: Seat, on: string | undefined, status = 'Enrolled'): Promise<Seat> {
    const name = await addPerson(page, seat.who, 'Program Participant')
    seat.id = await newRecord(page, 'enrollment', {
      Enrollment: `${name} – ${title}`,
      Course: { find: title.slice(0, 8), pick: title },
      Student: { find: seat.who.last, pick: name },
      Status: status,
      'Paid amount': seat.paid,
      ...(on ? { 'Enrolled on': on } : {}),
    })
    return seat
  }

  await signIn(page, EDUCATION, PASSWORD)

  let courseId = ''
  await test.step('education director opens a course nobody has taken', async () => {
    const artist = await addPerson(page, someone(rand), 'Program Participant')
    courseId = await newRecord(page, 'course', {
      'Course title': title, Term: { find: TERM }, 'Teaching artist': { find: artist },
      Room: 'Painting studio', Sessions: 4, Capacity: rand.int(4, 8), 'Day and time': 'Fri 3:30pm',
      'Age range': 'Adults', Fee: fee,
    })
    await courseShows(courseId, { first: blank, paid: blank, enrolled: 0 })
    // A count or a sum of nothing is 0; a first or a last of nothing has no
    // record to pick, so it shows a dash instead.
    expect(figure(await shown(page, 'Fees collected')), 'Fees collected').toBe(0)
  })

  await test.step('three people enroll, out of date order', async () => {
    for (const seat of seats) await enroll(seat, seat.on)
    // The oldest enrollment was made last of the three, and the newest one
    // second, so neither end of the date range is the newest record.
    await courseShows(courseId, { first: seats[2].who.full, paid: seats[1].paid, enrolled: 3 })
  })

  await test.step('an enrollment with no date is passed over', async () => {
    await enroll(undated, undefined)
    await courseShows(courseId, { first: seats[2].who.full, paid: seats[1].paid, enrolled: 4 })
  })

  await test.step('two enrollments share the oldest date: the one made first stays first', async () => {
    await enroll(tiedOldest, oldest)
    await courseShows(courseId, { first: seats[2].who.full, paid: seats[1].paid, enrolled: 5 })
  })

  await test.step('two share the newest date: the one made later becomes last', async () => {
    await enroll(tiedNewest, newest)
    await courseShows(courseId, { first: seats[2].who.full, paid: tiedNewest.paid, enrolled: 6 })
  })

  await test.step('the front desk reads the same two figures', async () => {
    await signOut(page)
    await signIn(page, FRONT_DESK, PASSWORD)
    await open(page, `/o/course/${courseId}`)
    expect(await shown(page, 'First enrollment'), 'the front desk sees the same first student').toBe(seats[2].who.full)
    expect(figure(await shown(page, 'Last enrollment paid')), 'and the same last fee').toBeCloseTo(tiedNewest.paid, 2)
    await signOut(page)
  })
})
