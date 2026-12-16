// Arts center process 2: building and filling a term. The education
// director sets up next term's courses, the public registers online, the
// front desk turns each registration into an enrollment, and the director
// moves waitlisted students in when someone cancels.
//
// Varies each run: number of courses, their capacities, how many cancel,
// and a course nobody signs up for, which gets cancelled.
import { expect, test } from '../../../lib/fixtures.ts'
import { someone } from '../../../lib/people.ts'
import { isoDate, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { entry, moveEntry, openEntries } from '../../../lib/ui/entries.ts'
import { visitor } from '../../../lib/ui/visitor.ts'
import { editRecord, emailFromRecord, newRecord, sendForm, shown } from '../../../lib/ui/records.ts'
import { PASSWORD } from '../spec.ts'
import { ARTISTS, COURSES } from '../starter.ts'

const FRONT_DESK = 'sam@arts.example.org'
const EDUCATION = 'priya@arts.example.org'
const day = (offset: number) => isoDate(new Date(Date.now() + offset * 86_400_000))

interface Registration { first: string; last: string; email: string; age: number; member: boolean; course: number }
interface Enrolled { reg: Registration; id: string; personId: string; status: 'Enrolled' | 'Waitlist' }

test('building and filling a term', async ({ page, browser, baseURL, rand }) => {
  test.setTimeout(10 * 60_000)
  const season = `${rand.pick(['Summer', 'Fall', 'Winter'])} ${rand.int(2027, 2030)} #${rand.int(100, 999)}`
  const term = `${season} term`
  // Next term repeats some of this term's courses, under the new term's name.
  const courses = rand.some(COURSES, 2, 4).map((c) => ({ ...c, title: `${c.title} (${season})`, capacity: rand.int(2, 3) }))
  const empty = courses.length > 2 && rand.chance(0.4) ? courses.length - 1 : -1
  test.info().annotations.push({ type: 'varies', description: `${courses.length} courses, capacities ${courses.map((c) => c.capacity).join('/')}${empty >= 0 ? ', one with no sign-ups' : ''}` })

  await test.step('the education director sets up the term and its courses', async () => {
    await signIn(page, EDUCATION, PASSWORD)
    await newRecord(page, 'initiative', { Name: term, Type: 'Other', Status: 'Planned', 'Start Date': day(60), 'End Date': day(150) })
    for (const c of courses) {
      const artist = ARTISTS[c.artist]
      await newRecord(page, 'course', {
        'Course title': c.title, Term: { find: season, pick: term }, 'Teaching artist': { find: artist.last, pick: `${artist.first} ${artist.last}` },
        Room: c.room, 'Day and time': c.dayAndTime, Sessions: c.sessions, Capacity: c.capacity, Fee: c.fee, 'Age range': c.ageRange,
      })
    }
    await signOut(page)
  })

  // Everyone who registers, with a course for their age. Each open course
  // gets one more sign-up than it has places, so someone waits.
  const regs: Registration[] = []
  for (const [i, c] of courses.entries()) {
    if (i === empty) continue
    const [min, max] = c.ageRange === 'Kids 6-12' ? [6, 12] : c.ageRange === 'Teens 13-17' ? [13, 17] : [18, 75]
    for (let n = 0; n < c.capacity + rand.int(1, 2); n++) {
      const p = someone(rand)
      regs.push({ first: p.first, last: p.last, email: p.email || `student${rand.int(1, 99999)}@example.com`, age: rand.int(min, max), member: rand.chance(0.3), course: i })
    }
  }

  await test.step(`${regs.length} people register at /f/classes`, async () => {
    for (const r of regs) {
      const device = await visitor(browser, baseURL, rand)
      const title = courses[r.course].title
      // People type the start of a class's name, then pick this term's.
      await sendForm(await device.newPage(), 'classes', {
        "Student's first name": r.first, "Student's last name": r.last, "Student's age": r.age,
        'Email for updates': r.email, Class: { find: title.slice(0, rand.int(4, 10)), pick: title }, 'I am a member': r.member,
      })
      await device.close()
    }
  })

  const done: Enrolled[] = []
  await test.step('the front desk turns each registration into an enrollment', async () => {
    await signIn(page, FRONT_DESK, PASSWORD)
    for (const r of regs) {
      const c = courses[r.course]
      const full = done.filter((d) => d.reg.course === r.course && d.status === 'Enrolled').length >= c.capacity
      const paid = Math.round(c.fee * (r.member ? 90 : 100)) / 100
      await openEntries(page, 'Class registration')
      await entry(page, r.first, r.last).getByRole('button', { name: 'View' }).click()
      await expect(page.locator('.answers')).toContainText(r.email)
      const personId = await newRecord(page, 'person', {
        'First Name': r.first, 'Last Name': r.last, Email: r.email, Type: 'Program Participant',
      })
      const student = await page.getByRole('heading', { level: 1 }).innerText()
      const id = await newRecord(page, 'enrollment', {
        Enrollment: `${student} – ${c.title}`, Course: { find: c.title }, Student: { find: r.last, pick: student },
        Status: full ? 'Waitlist' : 'Enrolled',
        ...(full ? {} : { 'Discount applied': r.member ? 10 : 0, 'Paid amount': paid }),
      })
      if (!full) {
        await newRecord(page, 'transaction', {
          Direction: 'Incoming', Amount: paid, Stage: 'Received', Date: isoDate(new Date()), Method: 'Card',
          Person: { find: r.last, pick: student }, 'Revenue source': 'Class fees',
        })
      }
      await openEntries(page, 'Class registration')
      await moveEntry(entry(page, r.first, r.last), full ? 'Waitlisted' : 'Enrolled')
      done.push({ reg: r, id, personId, status: full ? 'Waitlist' : 'Enrolled' })
    }
  })

  // Someone cancels in every course that has a waitlist; a few more may too.
  const cancels = done.filter((d) => d.status === 'Enrolled' && (
    done.some((w) => w.status === 'Waitlist' && w.reg.course === d.reg.course) || rand.chance(0.1)))
  const cancelling = cancels.filter((d, i) => cancels.findIndex((x) => x.reg.course === d.reg.course) === i)
  await test.step(`the front desk withdraws ${cancelling.length} who cancelled`, async () => {
    for (const d of cancelling) {
      await editRecord(page, 'enrollment', d.id, { Status: 'Withdrawn' })
      expect(await shown(page, 'Status')).toBe('Withdrawn')
    }
    await signOut(page)
  })

  await test.step('the education director moves the first waitlisted student in and emails them', async () => {
    await signIn(page, EDUCATION, PASSWORD)
    for (const d of cancelling) {
      const next = done.find((w) => w.status === 'Waitlist' && w.reg.course === d.reg.course)
      if (!next) continue
      const c = courses[next.reg.course]
      await editRecord(page, 'enrollment', next.id, { Status: 'Enrolled' })
      next.status = 'Enrolled'
      await open(page, `/o/person/${next.personId}`)
      await emailFromRecord(page, `A place opened in ${c.title}`,
        `Hi ${next.reg.first},\n\nA place opened up in ${c.title} (${c.dayAndTime}). You're in! The fee is $${c.fee}.\n\nSee you soon.`)
    }
    if (empty >= 0) {
      await test.step('and cancels the course nobody signed up for', async () => {
        await open(page, '/o/course')
        await page.getByRole('link', { name: courses[empty].title }).click()
        page.once('dialog', (d) => d.accept())
        await page.getByRole('button', { name: 'Delete' }).click()
        await page.waitForURL(/\/o\/course$/)
        await expect(page.getByRole('link', { name: courses[empty].title })).toHaveCount(0)
      })
    }
    await signOut(page)
  })
})
