// Food bank process 2: a volunteer shift from signup to hours. The
// volunteer coordinator puts up next week's shifts at two sites, people
// sign up online, the coordinator turns each sign-up into a Shift Signup,
// calls volunteers to fill the gaps, and after the shifts marks who came.
// The executive director then sees the hours.
//
// Varies each run: slots per shift, how many sign up, who doesn't show, a
// volunteer who signs up twice for the same shift.
//
// The plan's "Unfilled shifts" report needs each shift's count of signups,
// which Mission Flow cannot work out (no roll-up fields; see the bug log),
// so the coordinator counts them on each shift's page instead.
import { expect, test } from '../../../lib/fixtures.ts'
import type { Someone } from '../../../lib/people.ts'
import { signIn, signOut } from '../../../lib/ui/basics.ts'
import { newRecord, related } from '../../../lib/ui/records.ts'
import { openFromSearch } from '../../../lib/ui/search.ts'
import { groupSum, openView } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { type Shift, addShifts } from '../starter.ts'
import { COORDINATOR, DIRECTOR, type ShiftRef, aVolunteer, markAttendance, signUp, takeSignupEntry, volunteerOnline } from '../work.ts'

const hoursOf = (s: Shift) => Number(s.ends.split(':')[0]) - Number(s.starts.split(':')[0])

test('a volunteer shift from signup to hours', async ({ page, browser, baseURL, rand }) => {
  test.setTimeout(10 * 60_000)
  const tag = `#${rand.int(100, 999)}`
  const shifts: Shift[] = [
    { name: `Sorting ${tag}`, site: 'Main pantry', inDays: 7, starts: '9:00', ends: '12:00', role: 'Sorting', slots: rand.int(2, 3) },
    { name: `Distribution ${tag}`, site: 'Main pantry', inDays: 9, starts: '13:00', ends: '17:00', role: 'Distribution', slots: rand.int(2, 4) },
    { name: `Mobile driver ${tag}`, site: 'Mobile pantry', inDays: 8, starts: '8:00', ends: '14:00', role: 'Driver', slots: rand.int(1, 2) },
  ]
  const refs: ShiftRef[] = shifts.map((s) => ({ name: s.name, hours: hoursOf(s) }))
  // Each shift gets from none to all of its slots filled online.
  const online: { v: Someone; shift: number; first: boolean }[] = []
  for (const [i, s] of shifts.entries()) {
    for (let n = rand.int(0, s.slots); n > 0; n--) online.push({ v: aVolunteer(rand), shift: i, first: rand.chance(0.4) })
  }
  const twice = online.length && rand.chance(0.5) ? rand.pick(online) : null
  test.info().annotations.push({
    type: 'varies',
    description: `slots ${shifts.map((s) => s.slots).join('/')}, ${online.length} sign up online${twice ? ', one twice' : ''}`,
  })

  let before = 0
  await test.step('the director notes the volunteer hours so far', async () => {
    await signIn(page, DIRECTOR, PASSWORD)
    await openView(page, 'Volunteer hours by status')
    before = (await groupSum(page, 'Attended')) ?? 0
    await signOut(page)
  })

  await test.step('the coordinator puts up next week’s shifts', async () => {
    await signIn(page, COORDINATOR, PASSWORD)
    await addShifts(page, shifts)
    await signOut(page)
  })

  await test.step(`${online.length} volunteers sign up at /f/volunteer`, async () => {
    for (const o of online) await volunteerOnline(browser, baseURL, rand, o.v, refs[o.shift], o.first)
    if (twice) await volunteerOnline(browser, baseURL, rand, twice.v, refs[twice.shift], false)
  })

  const signups: { id: string; v: Someone; shift: number }[] = []
  await test.step('the coordinator turns each sign-up into a Shift Signup', async () => {
    await signIn(page, COORDINATOR, PASSWORD)
    for (const o of [...online, ...(twice ? [twice] : [])]) {
      const id = await takeSignupEntry(page, o.v, refs[o.shift])
      if (id) signups.push({ id, v: o.v, shift: o.shift })
    }
    // The second sign-up was spotted on the shift's page, not added again.
    expect(signups).toHaveLength(online.length)
  })

  await test.step('the coordinator calls volunteers to fill each short shift', async () => {
    for (const [i, ref] of refs.entries()) {
      const asked = new Set<string>()
      await openFromSearch(page, ref.name, 'Shifts', ref.name)
      const short = shifts[i].slots - (await (await related(page, 'Shift Signups')).count())
      expect(short).toBe(shifts[i].slots - signups.filter((s) => s.shift === i).length)
      for (let n = 0; n < short; n++) {
        // Someone who volunteered before, or a name from the coordinator's list.
        const v = signups.find((s) => !asked.has(s.v.full) && !signups.some((t) => t.shift === i && t.v.full === s.v.full))?.v ?? aVolunteer(rand)
        asked.add(v.full)
        const yes = rand.chance(0.6)
        await newRecord(page, 'interaction', {
          Subject: `Asked to cover ${ref.name}: ${yes ? 'yes' : 'no'}`, Type: 'Call',
          Date: new Date().toISOString().slice(0, 10), ...(signups.some((s) => s.v.full === v.full) ? { Person: { find: v.full, pick: v.full } } : {}),
        })
        if (!yes) continue
        const id = await signUp(page, v, ref)
        if (id) signups.push({ id, v, shift: i })
      }
    }
  })

  let hours = 0
  await test.step('after the shifts the coordinator marks who came', async () => {
    for (const s of signups) {
      const came = rand.chance(0.8)
      if (came) hours += refs[s.shift].hours
      await markAttendance(page, s.id, came, refs[s.shift].hours)
    }
    await signOut(page)
  })

  await test.step('the director sees the hours', async () => {
    await signIn(page, DIRECTOR, PASSWORD)
    await openView(page, 'Volunteer hours by status')
    expect(((await groupSum(page, 'Attended')) ?? 0) - before).toBe(hours)
  })
})
