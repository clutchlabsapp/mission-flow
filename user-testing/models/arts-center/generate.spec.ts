// The arts center's generator: staff and the public play out a month (or a
// year) of work side by side, each in their own browser, then an admin
// checks that every report has rows and that its totals match what was
// entered. The result is saved for demos and screenshots.
//
// Realism: dues and gifts skew small with a few large; class sign-ups
// triple in the two weeks before term; about 5% of people have no email
// and some have accents or apostrophes; staff mistype names and fix them;
// a few people send a form twice; a third of grants are declined; some
// members back-entered from paper have lapsed or end soon.
import { RUN, Ledger, SIZE, dayOf, staffLane, together, visitorLane } from '../../lib/generate.ts'
import { expect, test } from '../../lib/fixtures.ts'
import { someone } from '../../lib/people.ts'
import { join } from 'node:path'
import { ADMIN, SNAPSHOTS } from '../../lib/server.ts'
import { signIn } from '../../lib/ui/basics.ts'
import { cell, figure, groupCount, groupSum, openView, viewTotal } from '../../lib/ui/views.ts'
import { PASSWORD, artsCenter as model } from './spec.ts'
import { COURSES, PLANS } from './starter.ts'
import {
  type GrantPlan, type Joiner, type Registration, addDoorSales, addGift, countGrant, countJoiner, countRegistration,
  enroll, joinOnline, logCall, memberName, monthsAfter, registerOnline, sellTickets, signUpMember, trackGrant,
} from './work.ts'

test(`the arts center's ${SIZE} run`, async ({ browser, baseURL, page, rand, org }) => {
  test.setTimeout(SIZE === 'full' ? 6 * 3_600_000 : 20 * 60_000)
  const ledger = new Ledger()
  const url = baseURL!
  const rosa = staffLane(browser, url, 'Rosa (front desk)', 'rosa@arts.example.org', PASSWORD)
  const sam = staffLane(browser, url, 'Sam (front desk)', 'sam@arts.example.org', PASSWORD)
  const tomas = staffLane(browser, url, 'Tomás (development)', 'tomas@arts.example.org', PASSWORD)
  const visitors = Array.from({ length: Math.max(1, RUN.browsers - 3) }, (_, i) => visitorLane(browser, url, rand.child(`visitors ${i}`), `visitors ${i + 1}`))
  const deskLanes = [rosa, sam]
  const method = () => rand.weighted({ Card: 6, Cash: 2, Check: 2 })

  const joiner = (start: Date, status: Joiner['status']): Joiner => {
    const name = rand.weighted({ Individual: 5, Family: 4, Patron: 1 })
    const plan = PLANS.find((p) => p.name === name)!
    const adult = someone(rand)
    const kids = plan.name === 'Family'
      ? Array.from({ length: rand.chance(0.35) ? 2 : 1 }, () => ({ ...someone(rand, adult.last), age: rand.int(6, 17) }))
      : []
    return { adult, kids, plan, start, status, autoRenew: rand.chance(0.4), method: method(), slip: rand.chance(0.05) }
  }

  // Places left in each course, so the week's plan knows who waits.
  const places = new Map(COURSES.map((c) => [c.title, c.capacity]))

  await test.step('week 0: the front desk types in members from the paper files', async () => {
    const back = SIZE === 'full' ? 40 : 12
    rosa.add('adding the door sales group', addDoorSales)
    for (let i = 0; i < back; i++) {
      // Most joined in the last year; some end within the month, the first
      // always; some lapsed long ago.
      const kind = i === 0 ? 'endingSoon' : i === 1 ? 'lapsed' : rand.weighted({ recent: 6, endingSoon: 2, lapsed: 2 })
      const monthsAgo = kind === 'recent' ? rand.int(1, 9) : rand.int(16, 24)
      const j = joiner(monthsAfter(new Date(), -monthsAgo), kind === 'lapsed' ? 'Lapsed' : 'Active')
      // Ending soon: joined a plan's length ago, give or take, so it ends in 5 to 25 days.
      if (kind === 'endingSoon') j.start = new Date(monthsAfter(new Date(), -j.plan.months).getTime() + rand.int(5, 25) * 86_400_000)
      countJoiner(ledger, j)
      deskLanes[i % 2].add(`back-entering ${memberName(j)}`, (p) => signUpMember(p, j, false))
    }
    await together(deskLanes)
  })

  const enrollments: { id: string; r: Registration }[] = []
  for (let w = RUN.weeks - 1; w >= 0; w--) {
    const week = RUN.weeks - w
    await test.step(`week ${week} of ${RUN.weeks}`, async () => {
      // Sign-ups triple in the two weeks before term (which starts in two weeks).
      const rush = w < 2 ? 3 : 1
      const joins = Array.from({ length: rand.int(1, 3) }, () => {
        const j = joiner(dayOf(w, rand.int(0, 6)), 'Active')
        if (!j.adult.email) j.adult.email = `member${rand.int(1, 99999)}@example.com`
        return j
      })
      const regs: Registration[] = Array.from({ length: rand.int(2, 4) * rush }, () => {
        const course = rand.pick(COURSES)
        const [min, max] = course.ageRange === 'Kids 6-12' ? [6, 12] : course.ageRange === 'Teens 13-17' ? [13, 17] : [18, 75]
        const student = { ...someone(rand), age: rand.int(min, max) }
        if (!student.email) student.email = `student${rand.int(1, 99999)}@example.com`
        const left = places.get(course.title)!
        places.set(course.title, left - 1)
        return { student, course: course.title, fee: course.fee, member: rand.chance(0.3), status: left > 0 ? 'Enrolled' : 'Waitlist', twice: rand.chance(0.03), date: dayOf(w, rand.int(0, 6)) }
      })
      // The week before term, late sign-ups for the smallest course run past
      // its places, so someone is always waiting when term starts.
      const smallest = COURSES.reduce((a, b) => (b.capacity < a.capacity ? b : a))
      while (w === 0 && !regs.some((r) => r.status === 'Waitlist') && !ledger.under('waitlist:').size) {
        const left = places.get(smallest.title)!
        places.set(smallest.title, left - 1)
        const student = { ...someone(rand), age: rand.int(13, 17) }
        if (!student.email) student.email = `student${rand.int(1, 99999)}@example.com`
        regs.push({ student, course: smallest.title, fee: smallest.fee, member: false, status: left > 0 ? 'Enrolled' : 'Waitlist', twice: false, date: dayOf(w, rand.int(0, 6)) })
      }
      joins.forEach((j) => countJoiner(ledger, j))
      regs.forEach((r) => countRegistration(ledger, r))

      // Morning: the public fills in forms; staff do their own work.
      joins.forEach((j, i) => visitors[i % visitors.length].add(`joining as ${j.adult.full}`, (p) => joinOnline(p, j)))
      regs.forEach((r, i) => {
        const lane = visitors[(i + joins.length) % visitors.length]
        lane.add(`registering ${r.student.full}`, (p) => registerOnline(p, r))
        if (r.twice) lane.add(`registering ${r.student.full} again`, (p) => registerOnline(p, r))
      })
      for (let t = rand.int(1, 3); t > 0; t--) {
        const amount = rand.pick([12, 15, 20, 24, 30, 45, 60])
        const m = method()
        ledger.add('revenue:Tickets', amount)
        ledger.add('revenue:Tickets:count')
        rosa.add('selling tickets', (p) => sellTickets(p, amount, dayOf(w, rand.int(0, 6)), m))
      }
      for (let g = rand.int(1, 3); g > 0; g--) {
        const donor = someone(rand)
        const amount = rand.skewed(25, 5000)
        const m = method()
        ledger.add('revenue:Gifts', amount)
        ledger.add('revenue:Gifts:count')
        tomas.add(`a gift from ${donor.full}`, (p) => addGift(p, donor, amount, dayOf(w, rand.int(0, 6)), m))
      }
      if (week % 2 === 1) {
        const funder = `${rand.faker.person.lastName()} ${rand.pick(['Foundation', 'Arts Fund', 'Community Trust'])} ${rand.int(10, 999)}`
        const declined = rand.chance(1 / 3)
        // The run's last grant is awarded if none was yet, so a report falls due.
        const mustAward = week >= RUN.weeks - 1 && !ledger.get('grants:Awarded')
        const g: GrantPlan = {
          name: `${rand.pick(['Youth ceramics', 'Teaching artists', 'Free family days', 'Gallery lights', 'Scholarships'])} – ${funder}`,
          funder, asked: rand.skewed(5, 80) * 1000,
          stages: mustAward ? ['Applied', 'Awarded']
            : rand.weighted({ prospect: 1, applied: 2, decided: 4 }) === 'decided' ? ['Applied', declined ? 'Declined' : 'Awarded'] : rand.chance(0.5) ? ['Applied'] : [],
          awarded: 0, reportIn: rand.int(10, 55),
        }
        g.awarded = Math.round(g.asked * rand.pick([1, 0.8, 0.5]))
        countGrant(ledger, g)
        tomas.add(`tracking ${g.name}`, (p) => trackGrant(p, g, rand))
      }
      await together([rosa, sam, tomas, ...visitors])

      // Afternoon: the front desk works through the new entries.
      joins.forEach((j, i) => deskLanes[i % 2].add(`signing up ${memberName(j)}`, (p) => signUpMember(p, j, true)))
      regs.forEach((r, i) => deskLanes[(i + 1) % 2].add(`enrolling ${r.student.full}`, async (p) => {
        enrollments.push({ id: await enroll(p, r), r })
      }))
      const called = enrollments.filter((e) => e.r.status === 'Waitlist')
      if (called.length) {
        const e = rand.pick(called)
        sam.add(`calling ${e.r.student.full} about the waitlist`, (p) =>
          logCall(p, `${e.r.student.first} ${e.r.student.last}`, e.r.student.last, `Waitlist for ${e.r.course}`, dayOf(w, 4)))
      }
      await together(deskLanes)
    })
  }

  await test.step(`the reports match what was entered\n${ledger}`, async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    for (const view of model.views) {
      await openView(page, view.name)
      expect.soft(await viewTotal(page), `${view.name} has rows`).toBeGreaterThan(0)
    }

    await openView(page, 'Members by plan and status')
    expect.soft(await viewTotal(page), 'every member').toBe(ledger.get('members'))
    // One group per plan and status, headed "Family · Active".
    for (const [key, count] of ledger.under('members:')) {
      const [plan, status] = key.split(':')
      if (status) expect.soft(await groupCount(page, `${plan} · ${status}`), `${plan} members, ${status}`).toBe(count)
    }

    await openView(page, 'Enrollments by course')
    const enrolled = ledger.under('enrolled:')
    expect.soft(await viewTotal(page), 'every enrollment').toBe([...enrolled.values()].reduce((a, b) => a + b, 0))
    for (const [course, count] of enrolled) expect.soft(await groupCount(page, course), course).toBe(count)

    await openView(page, 'Waitlisted students by course')
    expect.soft(await viewTotal(page), 'everyone waiting').toBe([...ledger.under('waitlist:').values()].reduce((a, b) => a + b, 0))

    // Each course counts its own students as roll-ups, which must agree
    // with the enrollments themselves.
    await openView(page, 'Course fill')
    for (const [course, count] of enrolled) expect.soft(figure(await cell(page, course, 'Enrolled')), `${course} enrolled`).toBe(count)
    for (const [course, count] of ledger.under('waitlist:')) {
      expect.soft(figure(await cell(page, course, 'Waitlisted')), `${course} waitlisted`).toBe(count)
    }

    await openView(page, 'Revenue by source')
    for (const source of ['Dues', 'Class fees', 'Tickets', 'Gifts', 'Grants']) {
      expect.soft(await groupCount(page, source), `${source} transactions`).toBe(ledger.get(`revenue:${source}:count`))
      expect.soft(await groupSum(page, source) ?? 0, `${source} total`).toBeCloseTo(ledger.get(`revenue:${source}`), 2)
    }

    await openView(page, 'Grant pipeline by stage')
    for (const stage of ['Prospect', 'Applied', 'Awarded', 'Declined']) {
      expect.soft(await groupCount(page, stage), `${stage} grants`).toBe(ledger.get(`grants:${stage}`))
    }
  })

  await org.snapshot(join(SNAPSHOTS, `arts-center-${SIZE}.sqlite`))
})
