// The food bank's generator: intake, the pantry floor, the volunteer desk,
// the warehouse and the public play out a month (or a year) of work side
// by side, each in their own browser. Then an admin checks every report
// against what was entered, and the result is saved for demos.
//
// Realism: most visits are returning households; some households
// pre-register and some walk in; a few contacts have no phone or email and
// are marked Do Not Contact; volunteers come back week after week, about
// one in five signups is a no-show, and now and then someone signs up
// twice; most food is grocery rescue, with a drive running alongside;
// household names carry accents and apostrophes.
import { join } from 'node:path'
import { RUN, Ledger, SIZE, dayOf, staffLane, together, visitorLane } from '../../lib/generate.ts'
import { expect, test } from '../../lib/fixtures.ts'
import type { Someone } from '../../lib/people.ts'
import { ADMIN, SNAPSHOTS } from '../../lib/server.ts'
import { isoDate, signIn } from '../../lib/ui/basics.ts'
import { newRecord, shown } from '../../lib/ui/records.ts'
import { openFromSearch } from '../../lib/ui/search.ts'
import { figure, groupCount, groupSum, openView, viewTotal } from '../../lib/ui/views.ts'
import { PASSWORD, foodBank as model } from './spec.ts'
import { RESCUE, type Shift, addShifts } from './starter.ts'
import {
  CATEGORIES, COORDINATOR, DIRECTOR, type Household, INTAKE, type Load, VOLUNTEER, WAREHOUSE, aDonor, aHousehold,
  aVolunteer, giveFood, logLoad, markAttendance, poundsFor, preRegister, registerHousehold, takeSignupEntry, volunteerOnline,
} from './work.ts'

const SITES = { 'Main pantry': 6, 'Mobile pantry': 2, 'Grace Fellowship pantry': 2 }
const ROLES = [
  { role: 'Sorting', starts: '9:00', ends: '12:00' },
  { role: 'Distribution', starts: '13:00', ends: '17:00' },
  { role: 'Driver', starts: '8:00', ends: '14:00' },
  { role: 'Intake', starts: '9:00', ends: '13:00' },
] as const

test(`the food bank's ${SIZE} run`, async ({ browser, baseURL, page, rand, org }) => {
  test.setTimeout(SIZE === 'full' ? 6 * 3_600_000 : 25 * 60_000)
  const ledger = new Ledger()
  const url = baseURL!
  const grace = staffLane(browser, url, 'Grace (intake)', INTAKE, PASSWORD)
  const luis = staffLane(browser, url, 'Luis (pantry volunteer)', VOLUNTEER, PASSWORD)
  const dana = staffLane(browser, url, 'Dana (volunteer desk)', COORDINATOR, PASSWORD)
  const marcus = staffLane(browser, url, 'Marcus (warehouse)', WAREHOUSE, PASSWORD)
  const helen = staffLane(browser, url, 'Helen (director)', DIRECTOR, PASSWORD)
  const visitors = Array.from({ length: Math.max(1, RUN.browsers - 4) }, (_, i) => visitorLane(browser, url, rand.child(`visitors ${i}`), `visitors ${i + 1}`))
  const drive = `Fall food drive ${rand.int(2026, 2030)}`

  const served: Household[] = []
  const volunteers: Someone[] = []
  const visit = (h: Household, date: Date) => {
    const site = rand.weighted(SITES)
    const pounds = poundsFor(rand, h)
    ledger.add('visits')
    ledger.add(`visits:${site}`)
    ledger.add('out', pounds)
    luis.add(`giving food to ${h.name}`, (p) => giveFood(p, h, site, date, pounds, rand.int(8, 20)))
  }
  const shiftsFor = (weeksAgo: number, week: number): Shift[] => rand.some(ROLES, 2, 3).map((r) => {
    const day = rand.int(0, 6)
    return { name: `${r.role} · week ${week}`, site: r.role === 'Driver' ? 'Mobile pantry' : 'Main pantry', inDays: day - weeksAgo * 7, starts: r.starts, ends: r.ends, role: r.role, slots: rand.int(2, 4) }
  })
  const hoursOf = (s: Shift) => Number(s.ends.split(':')[0]) - Number(s.starts.split(':')[0])

  let shifts = shiftsFor(RUN.weeks - 1, 1)
  await test.step('week 0: households from the paper files, a drive, and the first shifts', async () => {
    const back = SIZE === 'full' ? 40 : 10
    for (let i = 0; i < back; i++) {
      const h = aHousehold(rand)
      // Most were found eligible in the last year; some are due to re-certify.
      const monthsAgo = rand.weighted({ recent: 7, due: 3 }) === 'recent' ? rand.int(1, 11) : rand.int(12, 16)
      ledger.add('households')
      grace.add(`back-entering ${h.name}`, async (p) => { await registerHousehold(p, h, dayOf(Math.round(monthsAgo * 4.3)), false) })
      served.push(h)
    }
    helen.add(`setting up the ${drive}`, async (p) => {
      await newRecord(p, 'initiative', { Name: drive, Type: 'Event', Status: 'Active', 'Start Date': isoDate(dayOf(RUN.weeks)), 'Goal (lb)': 2000 })
    })
    dana.add('putting up week 1’s shifts', (p) => addShifts(p, shifts))
    await together([grace, helen, dana])
  })

  for (let w = RUN.weeks - 1; w >= 0; w--) {
    const week = RUN.weeks - w
    await test.step(`week ${week} of ${RUN.weeks}`, async () => {
      const fresh = Array.from({ length: rand.int(2, 4) }, () => ({ h: aHousehold(rand), online: rand.chance(0.5) }))
      const returning = rand.some(served, 3, 8)
      const signups = shifts.flatMap((s) => Array.from({ length: rand.int(1, s.slots) }, () => {
        const back = volunteers.length > 3 && rand.chance(0.6)
        const v = back ? rand.pick(volunteers) : aVolunteer(rand)
        if (!back) volunteers.push(v)
        return { v, shift: s, twice: rand.chance(0.05) }
      })).filter((s, i, all) => all.findIndex((t) => t.v.full === s.v.full && t.shift === s.shift) === i)
      const loads: Load[] = Array.from({ length: rand.int(2, 4) }, (_, i) => {
        const donor = aDonor(rand)
        const source = rand.weighted({ 'Grocery rescue': 5, 'Food drive': 3, Individual: 2, Purchase: 1 })
        const pounds = source === 'Grocery rescue' ? rand.int(150, 900) : rand.skewed(15, 600)
        return {
          name: `Week ${week} load ${i + 1}`, date: dayOf(w, rand.int(0, 6)), donor, category: rand.pick(CATEGORIES), pounds,
          value: Math.round(pounds * 1.9), source, drive: source === 'Food drive' ? drive : RESCUE,
        }
      })

      // Morning: the public fills in forms; returning households get food;
      // the warehouse weighs in loads.
      fresh.filter((f) => f.online).forEach((f, i) => visitors[i % visitors.length].add(`${f.h.full} pre-registering`, () =>
        preRegister(browser, url, rand.child(`device ${f.h.full}`), f.h)))
      signups.forEach((s, i) => {
        const lane = visitors[(i + fresh.length) % visitors.length]
        const ref = { name: s.shift.name, hours: hoursOf(s.shift) }
        lane.add(`${s.v.full} signing up for ${s.shift.name}`, () => volunteerOnline(browser, url, rand.child(`device ${s.v.full}`), s.v, ref, false))
        if (s.twice) lane.add(`${s.v.full} signing up again`, () => volunteerOnline(browser, url, rand.child(`again ${s.v.full}`), s.v, ref, false))
      })
      returning.forEach((h) => visit(h, dayOf(w, rand.int(0, 6))))
      for (const l of loads) {
        ledger.add('in', l.pounds)
        ledger.add(`in:${l.category}`, l.pounds)
        ledger.add(`in:${l.category}:count`)
        ledger.add(`drive:${l.drive}`, l.pounds)
        marcus.add(`logging ${l.name}`, async (p) => { await logLoad(p, l) })
      }
      await together([luis, marcus, ...visitors])

      // Afternoon: intake registers the new households; the volunteer desk
      // turns sign-ups into signups.
      for (const f of fresh) {
        ledger.add('households')
        grace.add(`registering ${f.h.name}`, async (p) => { await registerHousehold(p, f.h, dayOf(w, rand.int(0, 6)), f.online) })
      }
      const taken: { id: string; shift: Shift }[] = []
      for (const s of signups) {
        const ref = { name: s.shift.name, hours: hoursOf(s.shift) }
        dana.add(`taking ${s.v.full}'s sign-up`, async (p) => {
          const id = await takeSignupEntry(p, s.v, ref)
          if (id) taken.push({ id, shift: s.shift })
        })
        if (s.twice) dana.add(`spotting ${s.v.full}'s second sign-up`, async (p) => { expect(await takeSignupEntry(p, s.v, ref)).toBeNull() })
      }
      await together([grace, dana])

      // Evening: the new households get food; after the shifts the desk
      // marks who came and puts up next week's.
      for (const f of fresh) {
        visit(f.h, dayOf(w, 6))
        served.push(f.h)
      }
      dana.add('marking who came', async (p) => {
        for (const t of taken) {
          // Someone always misses their first shift, so the no-show
          // report has a row to check in every run.
          const came = ledger.get('signups:Attended') + ledger.get('signups:No-show') > 0 && rand.chance(0.8)
          ledger.add(came ? 'signups:Attended' : 'signups:No-show')
          if (came) ledger.add('hours', hoursOf(t.shift))
          await markAttendance(p, t.id, came, hoursOf(t.shift))
        }
      })
      const next = shiftsFor(w - 1, week + 1)
      dana.add(`putting up week ${week + 1}'s shifts`, (p) => addShifts(p, next))
      await together([luis, dana])
      shifts = next
    })
  }

  await test.step(`the reports match what was entered\n${ledger}`, async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    for (const view of model.views) {
      await openView(page, view.name)
      expect.soft(await viewTotal(page), `${view.name} has rows`).toBeGreaterThan(0)
    }

    await openView(page, 'Households served by site')
    expect.soft(await viewTotal(page), 'every visit').toBe(ledger.get('visits'))
    for (const [site, count] of ledger.under('visits:')) expect.soft(await groupCount(page, site), `visits at ${site}`).toBe(count)

    await openView(page, 'Food in by category')
    for (const category of CATEGORIES) {
      expect.soft(await groupCount(page, category), `${category} loads`).toBe(ledger.get(`in:${category}:count`))
      expect.soft(await groupSum(page, category) ?? 0, `${category} pounds`).toBe(ledger.get(`in:${category}`))
    }

    await openView(page, 'Food in by drive')
    for (const name of [drive, RESCUE]) expect.soft(await groupSum(page, name) ?? 0, `pounds for ${name}`).toBe(ledger.get(`drive:${name}`))
    // Each drive also keeps its own total as a roll-up.
    for (const name of [drive, RESCUE]) {
      await openFromSearch(page, name, 'Initiatives', name)
      expect.soft(figure(await shown(page, 'Pounds collected')), `${name}'s Pounds collected`).toBe(ledger.get(`drive:${name}`))
    }

    await openView(page, 'Volunteer hours by status')
    expect.soft(await groupSum(page, 'Attended') ?? 0, 'volunteer hours').toBe(ledger.get('hours'))
    for (const status of ['Attended', 'No-show']) {
      expect.soft(await groupCount(page, status), `${status} signups`).toBe(ledger.get(`signups:${status}`))
    }
  })

  await org.snapshot(join(SNAPSHOTS, `food-bank-${SIZE}.sqlite`))
})
