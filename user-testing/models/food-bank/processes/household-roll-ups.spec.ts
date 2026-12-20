// Food bank process 7: first and last. A household gets food at three
// sites on three days, recorded out of date order. The household's page
// names the site of the earliest visit and the pounds of the latest one,
// two roll-ups that pick one visit instead of adding them up, next to
// the visits and pounds the year already counts. The admin fixes one
// visit dated a dozen days back by mistake, which moves both picks, and
// a household not served yet shows a dash where each pick would be,
// while its counts show 0.
//
// Varies each run: the household, which site is visited first, the
// three days and how far apart they are, and the pounds at each visit.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { isoDate, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { editRecord, newRecord, shown } from '../../../lib/ui/records.ts'
import { figure } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { SITES } from '../starter.ts'
import { aHousehold, poundsFor, registerHousehold, DEVELOPMENT, INTAKE, VOLUNTEER } from '../work.ts'

const DAY = 86_400_000
/** A first or a last with no visit to pick shows this, where a count shows 0. */
const blank = '—'

test('a household keeps its first site and last pounds', async ({ page, rand }) => {
  test.setTimeout(8 * 60_000)
  const today = new Date()
  const jan1 = new Date(Date.UTC(today.getUTCFullYear(), 0, 1))
  const daysIn = Math.floor((today.getTime() - jan1.getTime()) / DAY)
  // Three days this year, far enough apart that a date typed into the
  // wrong box could not quietly land on another visit's day.
  const gap = rand.int(6, Math.max(8, Math.floor(daysIn / 4)))
  const sites = rand.some(SITES, 3, 3)
  const h = aHousehold(rand)
  // Recorded in this order on purpose: the visit on the earliest day is
  // the last one entered, so neither end of the date range is the first
  // or the last record made.
  const visits = [
    { site: sites[1], date: new Date(today.getTime() - gap * DAY), pounds: poundsFor(rand, h) },
    { site: sites[2], date: new Date(today.getTime() - DAY), pounds: poundsFor(rand, h) },
    { site: sites[0], date: new Date(today.getTime() - gap * 2 * DAY), pounds: poundsFor(rand, h) },
  ]
  test.info().annotations.push({
    type: 'varies',
    description: `${h.name}: visits at ${sites.map((s) => s.name).join(', ')}, ${gap * 2} and ${gap} days back, the last one dated wrong`,
  })

  /** The household's page, read again until it shows what it should. A
   *  person would reload it. */
  async function householdShows(id: string, want: { firstSite: string; lastPounds: number; visits: number }) {
    await expect(async () => {
      await open(page, `/o/household/${id}`)
      expect(await shown(page, 'First site'), 'First site').toBe(want.firstSite)
      expect(figure(await shown(page, 'Last pounds')), 'Last pounds').toBe(want.lastPounds)
      expect(figure(await shown(page, 'Visits this year')), 'Visits this year').toBe(want.visits)
    }).toPass({ timeout: 15_000 })
  }

  let id = ''
  let waitingId = ''
  await test.step('intake registers the household and one not served yet', async () => {
    await signIn(page, INTAKE, PASSWORD)
    id = await registerHousehold(page, h, new Date(today.getTime() - 400 * DAY), false)
    waitingId = await registerHousehold(page, aHousehold(rand), new Date(today.getTime() - 20 * DAY), false)
    // Nothing to pick from, so both first and last show a dash, while
    // counting nothing gives 0.
    await open(page, `/o/household/${waitingId}`)
    expect(await shown(page, 'First site'), 'First site of a household with no visits').toBe(blank)
    expect(await shown(page, 'Last pounds'), 'Last pounds of a household with no visits').toBe(blank)
    expect(figure(await shown(page, 'Visits this year')), 'Visits this year').toBe(0)
    expect(figure(await shown(page, 'Pounds this year')), 'Pounds this year').toBe(0)
    await signOut(page)
  })

  const ids: string[] = []
  await test.step('a volunteer records the three visits, out of date order', async () => {
    await signIn(page, VOLUNTEER, PASSWORD)
    for (const v of visits) {
      ids.push(await newRecord(page, 'distribution', {
        Visit: `${h.name} ${isoDate(v.date)}`, 'Visit date': isoDate(v.date),
        Household: { find: h.name, pick: h.name }, Site: { find: v.site.name },
        Pounds: v.pounds, Items: rand.int(8, 20),
      }))
    }
    await signOut(page)
  })

  await test.step('the household page names the earliest site and the latest pounds', async () => {
    await signIn(page, INTAKE, PASSWORD)
    await householdShows(id, { firstSite: sites[0].name, lastPounds: visits[1].pounds, visits: 3 })
    await signOut(page)
  })

  await test.step('the admin fixes a visit dated too far back, and both picks follow', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    // The volunteer dated the last-entered visit two gaps back by
    // mistake; it happened today, so it becomes the newest visit instead.
    const late = today
    await editRecord(page, 'distribution', ids[2], {
      Visit: `${h.name} ${isoDate(late)}`, 'Visit date': isoDate(late),
      Household: { find: h.name, pick: h.name }, Site: { find: sites[0].name },
      Pounds: visits[2].pounds, Items: rand.int(8, 20),
    })
    await householdShows(id, { firstSite: sites[1].name, lastPounds: visits[2].pounds, visits: 3 })
    await signOut(page)
  })

  await test.step('development staff read the same two figures', async () => {
    await signIn(page, DEVELOPMENT, PASSWORD)
    await householdShows(id, { firstSite: sites[1].name, lastPounds: visits[2].pounds, visits: 3 })
    await signOut(page)
  })
})
