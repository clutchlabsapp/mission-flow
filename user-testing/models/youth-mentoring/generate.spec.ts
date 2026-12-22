// The mentoring program's generator: recruitment, the program manager, two
// match support specialists, the admin and the public play out a month (or
// a year) of work side by side, each in their own browser. Then an admin
// checks every report against what was entered, and the result is saved
// for demos.
//
// Realism: mentors move through the pipeline a step a week, and some drop
// out or fail a check; most referrals come online, some by phone; matches
// pair the longest-waiting youth with the mentor who shares most of their
// interests; each match gets one check-in a month, by phone or the
// mentor's online report, and now and then nobody can be reached; a few
// check-ins raise a safety concern and the match goes on hold; some matches
// close; outcome scores tend to rise the longer a match runs.
import { join } from 'node:path'
import type { Page } from '@playwright/test'
import { RUN, Ledger, SIZE, dayOf, staffLane, together, visitorLane } from '../../lib/generate.ts'
import { expect, test } from '../../lib/fixtures.ts'
import type { Rand } from '../../lib/random.ts'
import { ADMIN, SNAPSHOTS } from '../../lib/server.ts'
import { signIn } from '../../lib/ui/basics.ts'
import { entry, moveEntry, openEntries } from '../../lib/ui/entries.ts'
import { openFromSearch } from '../../lib/ui/search.ts'
import { groupCount, openView, viewTotal } from '../../lib/ui/views.ts'
import { PASSWORD, youthMentoring as model } from './spec.ts'
import { MATCHES, MENTORS, SCHOOLS, YOUTH } from './starter.ts'
import {
  CHECKS, CLOSE_REASONS, type CheckIn, MANAGER, type Mentor, RECRUITER, SPECIALISTS, type Scores, type Timepoint, type Youth,
  aMentor, aYouth, applyOnline, approve, checkIn, closeMatch, decline, enrollYouth, handOver, holdForConcern,
  interviewAndRequestChecks, makeMatch, matchName, recordCheck, recordSurvey, referOnline, reportOnline, takeApplication,
} from './work.ts'

const CONCERNS = [
  'Youth mentioned being left alone at home for several days',
  'Mentor asked to take the youth on an overnight trip',
  'Guardian says the mentor has been texting late at night',
  'Youth said they feel unsafe walking home from school',
]

interface Applicant {
  m: Mentor
  fate: 'approve' | 'fail' | 'drop'
  stage: 'Applied' | 'Background check' | 'Approved' | 'Declined'
  appId?: string
  checks?: string[]
}
interface Free { m: Mentor; clearedUntil: Date }
interface Waiting { y: Youth; id?: string; since: Date }
interface Running {
  name: string; id?: string; youthId?: string; specialist: number; started: Date
  slot: number; surveyed: Set<Timepoint>; status: 'Active' | 'On hold' | 'Closed'
}

const DAY = 86_400_000
const shared = (a: string[], b: string[]) => a.filter((i) => b.includes(i)).length

/** Scores start low and tend to rise the longer a match runs. */
function scores(rand: Rand, t: Timepoint): Scores {
  const lift = { Start: 0, '6 months': 1, '12 months': 1 }[t]
  const one = () => Math.min(5, rand.int(1, 4) + (rand.chance(0.7) ? lift : 0))
  return { selfEsteem: one(), school: one(), trustedAdult: one() }
}

/** The program manager finds a waiting youth's profile from her view. */
async function waitingYouthId(page: Page, full: string): Promise<string> {
  await openView(page, 'Youth waiting to be matched')
  const link = page.locator('tbody tr').filter({ hasText: full }).first().locator('td').first().getByRole('link')
  return (await link.getAttribute('href'))!.split('/').pop()!
}

/** Finds a match by name with the search box. */
async function matchId(page: Page, name: string): Promise<string> {
  await openFromSearch(page, name, 'Matches', name)
  return page.url().split('/').pop()!
}

test(`the mentoring program's ${SIZE} run`, async ({ browser, baseURL, page, rand, org }) => {
  test.setTimeout(SIZE === 'full' ? 6 * 3_600_000 : 25 * 60_000)
  const ledger = new Ledger()
  const url = baseURL!
  const tess = staffLane(browser, url, 'Tess (recruitment)', RECRUITER, PASSWORD)
  const nadia = staffLane(browser, url, 'Nadia (program manager)', MANAGER, PASSWORD)
  const admin = staffLane(browser, url, 'the admin', ADMIN.email, ADMIN.password)
  const support = SPECIALISTS.map((s) => staffLane(browser, url, `${s.name} (match support)`, s.email, PASSWORD))
  const visitors = Array.from({ length: Math.max(1, RUN.browsers - 3) }, (_, i) => visitorLane(browser, url, rand.child(`visitors ${i}`), `visitors ${i + 1}`))

  // Where the starter data left things: Rosa and Wei cleared and free, Kai
  // expired, four youth waiting, two matches running.
  const applicants: Applicant[] = []
  const free: Free[] = [0, 3].map((i) => ({ m: MENTORS[i], clearedUntil: new Date(Date.now() + MENTORS[i].clearedUntil * DAY) }))
  const waiting: Waiting[] = YOUTH.slice(0, 4).map((y) => ({ y, since: new Date(Date.now() - y.enrolledDaysAgo * DAY) }))
  const running: Running[] = MATCHES.map((m, i) => ({
    name: matchName(MENTORS[m.mentor], YOUTH[m.youth]), specialist: SPECIALISTS.findIndex((s) => s.name === m.specialist),
    started: new Date(Date.now() - m.startedDaysAgo * DAY), slot: i, surveyed: new Set<Timepoint>(['Start']), status: 'Active' as const,
  }))
  // Grace and Hannah's family stops answering for the last five weeks of
  // any run, so "no check-in this month" has a match to show. They are
  // never put on hold or closed, so they stay active.
  const quiet = running[0]
  ledger.add('active', running.length)
  ledger.add('waiting', waiting.length)
  ledger.add('stage:Approved', MENTORS.length)

  for (let w = RUN.weeks - 1; w >= 0; w--) {
    const week = RUN.weeks - w
    const when = () => dayOf(w, -rand.int(0, 5))
    await test.step(`week ${week} of ${RUN.weeks}`, async () => {
      // Morning: the public applies, refers and reports; recruitment moves
      // last week's applicants on; specialists make their calls.
      const newcomers = Array.from({ length: rand.int(1, 3) }, () => aMentor(rand))
      newcomers.forEach((m, i) => visitors[i % visitors.length].add(`${m.full} applying to mentor`, () => applyOnline(browser, url, rand.child(`device ${m.full}`), m)))
      const referrals = Array.from({ length: rand.int(1, 2) }, () => ({ y: aYouth(rand, SCHOOLS), online: rand.chance(0.7) }))
      referrals.filter((r) => r.online).forEach((r, i) => visitors[(i + newcomers.length) % visitors.length].add(`${r.y.full} being referred`, () =>
        referOnline(browser, url, rand.child(`device ${r.y.full}`), r.y)))

      for (const a of applicants.filter((x) => x.stage === 'Applied')) {
        a.stage = 'Background check'
        tess.add(`interviewing ${a.m.full}`, async (p) => { a.checks = await interviewAndRequestChecks(p, a.appId!, a.m, when()) })
      }
      for (const a of applicants.filter((x) => x.stage === 'Background check' && x.checks)) {
        const on = when()
        if (a.fate === 'drop') {
          a.stage = 'Declined'
          tess.add(`declining ${a.m.full}, who stopped answering`, (p) => decline(p, a.appId!))
        } else if (a.fate === 'fail') {
          a.stage = 'Declined'
          const failing = rand.int(0, CHECKS.length - 1)
          tess.add(`declining ${a.m.full} on a failed check`, async (p) => {
            await recordCheck(p, a.checks![failing], 'Failed', on)
            await decline(p, a.appId!)
          })
        } else {
          a.stage = 'Approved'
          const until = new Date(on.getTime() + 730 * DAY)
          free.push({ m: a.m, clearedUntil: until })
          tess.add(`approving ${a.m.full}`, async (p) => {
            for (const id of a.checks!) await recordCheck(p, id, 'Clear', on, until)
            await approve(p, a.appId!, on, until)
          })
        }
      }

      const due = running.filter((r) => r.status === 'Active' && r.slot === week % 4 && !(r === quiet && w < 5))
      // At least one concern in a run, so its report has something to show.
      // In the last week that takes a call to someone, due one or not.
      const worry = w === 0 && !ledger.get('concerns') ? due.find((r) => r !== quiet) ?? running.find((r) => r.status === 'Active' && r !== quiet) : undefined
      if (worry && !due.includes(worry)) due.push(worry)
      const reported: { r: Running; c: CheckIn }[] = []
      const flagged: { r: Running; c: CheckIn }[] = []
      for (const r of due) {
        if (rand.chance(0.1) && r !== worry) continue // nobody could be reached this month
        const c: CheckIn = {
          date: when(), spokeWith: rand.pick(['Mentor', 'Youth', 'Guardian']), meetings: rand.int(0, 4), hours: rand.int(0, 10),
          concern: r !== quiet && (rand.chance(0.08) || r === worry) ? rand.pick(CONCERNS) : undefined,
        }
        ledger.add('check-ins')
        if (c.concern) {
          ledger.add('concerns')
          flagged.push({ r, c })
        }
        if (rand.chance(0.3)) {
          c.spokeWith = 'Mentor'
          reported.push({ r, c })
          visitors[reported.length % visitors.length].add(`${r.name}'s mentor reporting`, () => reportOnline(browser, url, rand.child(`report ${r.name} ${week}`), r.name, c))
        } else {
          support[r.specialist].add(`calling ${r.name}`, async (p) => {
            r.id ||= await matchId(p, r.name)
            await checkIn(p, r.id, r.name, c)
          })
        }
      }
      await together([tess, ...support, ...visitors])

      // Afternoon: recruitment takes the new applications; the program
      // manager enrolls the referrals and makes matches; specialists log
      // the mentors' reports and enter surveys that are due.
      for (const m of newcomers) {
        const a: Applicant = { m, fate: rand.weighted({ approve: 7, fail: 1, drop: 2 }), stage: 'Applied' }
        applicants.push(a)
        tess.add(`taking ${m.full}'s application`, async (p) => { a.appId = await takeApplication(p, m, when(), true) })
      }
      for (const r of referrals) {
        const wy: Waiting = { y: r.y, since: when() }
        waiting.push(wy)
        ledger.add('waiting')
        nadia.add(`enrolling ${r.y.full}`, async (p) => { wy.id = await enrollYouth(p, r.y, wy.since, r.online) })
      }
      const made: Running[] = []
      waiting.sort((a, b) => a.since.getTime() - b.since.getTime())
      for (let n = rand.int(1, 2); n > 0; n--) {
        const mentors = free.filter((f) => f.clearedUntil.getTime() > Date.now())
        const y = waiting[0]
        if (!y || !mentors.length) break
        const best = mentors.reduce((a, b) => (shared(b.m.interests, y.y.interests) > shared(a.m.interests, y.y.interests) ? b : a))
        waiting.shift()
        free.splice(free.indexOf(best), 1)
        ledger.add('waiting', -1)
        ledger.add('active')
        const load = SPECIALISTS.map((_, i) => running.filter((r) => r.specialist === i && r.status === 'Active').length)
        const r: Running = {
          name: matchName(best.m, y.y), specialist: load[0] <= load[1] ? 0 : 1, started: when(), slot: rand.int(0, 3),
          surveyed: new Set(['Start']), status: 'Active',
        }
        running.push(r)
        made.push(r)
        nadia.add(`matching ${r.name}`, async (p) => {
          y.id ||= await waitingYouthId(p, y.y.full)
          r.youthId = y.id
          r.id = await makeMatch(p, y.y, y.id, best.m, r.started)
        })
      }
      // Surveys fall due at six months and a year.
      for (const r of running.filter((x) => x.status === 'Active')) {
        const months = (dayOf(w).getTime() - r.started.getTime()) / DAY / 30.4
        const t: Timepoint | undefined = months >= 12 && !r.surveyed.has('12 months') ? '12 months' : months >= 6 && !r.surveyed.has('6 months') ? '6 months' : undefined
        if (!t) continue
        r.surveyed.add(t)
        const s = scores(rand, t)
        ledger.add(`surveys:${t}`)
        support[r.specialist].add(`entering ${r.name}'s ${t} survey`, (p) => recordSurvey(p, r.name, t, s))
      }
      for (const { r, c } of reported) {
        support[r.specialist].add(`logging ${r.name}'s report`, async (p) => {
          r.id ||= await matchId(p, r.name)
          await openEntries(p, 'Monthly mentor report', 'New')
          const row = entry(p, r.name).first()
          await checkIn(p, r.id, r.name, c)
          await openEntries(p, 'Monthly mentor report', 'New')
          await moveEntry(row, 'Logged')
        })
      }
      await together([tess, nadia, ...support])

      // Evening: the admin hands new matches to their specialists; the
      // program manager follows up concerns and closes matches that end.
      for (const r of made) {
        admin.add(`handing ${r.name} to ${SPECIALISTS[r.specialist].name}`, (p) =>
          handOver(p, r.id!, r.name, SPECIALISTS[r.specialist].name, new Date(r.started.getTime() + 7 * DAY)))
      }
      for (const { r, c } of flagged) {
        r.status = 'On hold'
        ledger.add('active', -1)
        nadia.add(`following up the concern on ${r.name}`, async (p) => {
          r.id ||= await matchId(p, r.name)
          await holdForConcern(p, r.id, r.name, c.concern!, c.date)
        })
      }
      // Now and then a match ends; at least one in a run, so the closures
      // report has something to show.
      const closable = running.filter((r) => r.status === 'Active' && r.youthId && !made.includes(r) && r !== quiet)
      if (closable.length && (rand.chance(0.3) || (w === 0 && !ledger.under('closed:').size))) {
        const r = rand.pick(closable)
        const months = (Date.now() - r.started.getTime()) / DAY / 30.4
        const reason = months >= 12 ? 'Completed' : rand.pick(CLOSE_REASONS.filter((x) => x !== 'Completed'))
        r.status = 'Closed'
        ledger.add('active', -1)
        ledger.add(`closed:${reason}`)
        nadia.add(`closing ${r.name}: ${reason}`, (p) => closeMatch(p, r.id!, r.youthId!, reason))
      }
      await together([admin, nadia])

      // Once a new match is theirs, its specialist enters the youth's
      // starting survey.
      for (const r of made) {
        const s = scores(rand, 'Start')
        ledger.add('surveys:Start')
        support[r.specialist].add(`entering ${r.name}'s first survey`, (p) => recordSurvey(p, r.name, 'Start', s))
      }
      await together(support)
    })
  }

  await test.step(`the reports match what was entered\n${ledger}`, async () => {
    for (const a of applicants) ledger.add(`stage:${a.stage}`)
    await signIn(page, ADMIN.email, ADMIN.password)
    for (const view of model.views) {
      await openView(page, view.name)
      expect.soft(await viewTotal(page), `${view.name} has rows`).toBeGreaterThan(0)
    }

    await openView(page, 'Mentor pipeline by stage')
    for (const [stage, count] of ledger.under('stage:')) expect.soft(await groupCount(page, stage), `${stage} applications`).toBe(count)

    await openView(page, 'Active matches')
    expect.soft(await viewTotal(page), 'active matches').toBe(ledger.get('active'))
    await openView(page, 'Youth waiting to be matched')
    expect.soft(await viewTotal(page), 'youth waiting').toBe(ledger.get('waiting'))
    await openView(page, 'Check-ins flagged with a safety concern')
    expect.soft(await viewTotal(page), 'safety concerns').toBe(ledger.get('concerns'))

    await openView(page, 'Match closures by reason')
    for (const [reason, count] of ledger.under('closed:')) expect.soft(await groupCount(page, reason), `closed: ${reason}`).toBe(count)

    await openView(page, 'Outcome scores by timepoint')
    for (const [t, count] of ledger.under('surveys:')) {
      expect.soft(await groupCount(page, t), `${t} surveys`).toBe(count)
    }
  })

  await org.snapshot(join(SNAPSHOTS, `youth-mentoring-${SIZE}.sqlite`))
})
