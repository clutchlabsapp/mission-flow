// Food bank process 6: first and last. A household is served at the pantry's
// sites, and the visits are entered in an order that has nothing to do with
// their dates. The household's page names the site of the earliest visit and
// the pounds of the latest one, two roll-ups that pick one visit instead of
// adding them up, next to the visits and pounds the year already counts.
// As more visits arrive, including one from a paper log dated earlier than
// any so far, both picks move, and a household not served yet shows a dash
// where each pick would be, while its counts show 0.
//
// Varies each run: the household, which sites are visited, the four days
// and how far apart they are, and the pounds at each visit.
import { expect, test } from '../../../lib/fixtures.ts'
import { isoDate, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { shown } from '../../../lib/ui/records.ts'
import { figure } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { SITES } from '../starter.ts'
import { aHousehold, giveFood, poundsFor, registerHousehold, DEVELOPMENT, INTAKE, VOLUNTEER } from '../work.ts'

const DAY = 86_400_000
/** A first or a last with nothing to pick shows this, where a count shows 0. */
const blank = '—'

test('a household keeps its first site and last pounds', async ({ page, rand }) => {
  test.setTimeout(8 * 60_000)
  const today = new Date()
  const jan1 = new Date(Date.UTC(today.getUTCFullYear(), 0, 1))
  const daysIn = Math.floor((today.getTime() - jan1.getTime()) / DAY)
  // Four days this year, far enough apart that a date typed into the
  // wrong box could not quietly land on another visit's day.
  const gap = rand.int(6, Math.max(8, Math.floor(daysIn / 4)))
  const sites = rand.some(SITES, 3, 3)
  const h = aHousehold(rand)
  const day = (back: number) => new Date(today.getTime() - back * DAY)
  // Entered in this order on purpose: the visit on the earlier of these
  // two days is the second one entered, so neither end of the date range
  // is the first or the last record made.
  const visits = [
    { site: sites[1].name, date: day(gap), pounds: poundsFor(rand, h) },
    { site: sites[0].name, date: day(gap * 2), pounds: poundsFor(rand, h) },
  ]
  // A visit today, and one copied in last from a paper log dated further
  // back than any visit so far.
  const newest = { site: sites[2].name, date: today, pounds: poundsFor(rand, h) }
  const oldest = { site: sites[2].name, date: day(gap * 3), pounds: poundsFor(rand, h) }
  test.info().annotations.push({
    type: 'varies',
    description: `${h.name}: visits at ${sites.map((s) => s.name).join(', ')}, ${gap} days apart, the paper log one ${gap * 3} back`,
  })

  // Early in January some of these days fall in last year, and "Visits
  // this year" only counts the ones that do not.
  const year = isoDate(today).slice(0, 4)
  const thisYear = (list: { date: Date }[]) => list.filter((v) => isoDate(v.date).slice(0, 4) === year).length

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
    id = await registerHousehold(page, h, day(400), false)
    waitingId = await registerHousehold(page, aHousehold(rand), day(20), false)
    // Nothing to pick from, so both first and last show a dash, while
    // counting nothing gives 0.
    await open(page, `/o/household/${waitingId}`)
    expect(await shown(page, 'First site'), 'First site of a household with no visits').toBe(blank)
    expect(await shown(page, 'Last pounds'), 'Last pounds of a household with no visits').toBe(blank)
    expect(figure(await shown(page, 'Visits this year')), 'Visits this year').toBe(0)
    expect(figure(await shown(page, 'Pounds this year')), 'Pounds this year').toBe(0)
    await signOut(page)
  })

  await test.step('a volunteer logs two visits, the older one second', async () => {
    await signIn(page, VOLUNTEER, PASSWORD)
    for (const v of visits) await giveFood(page, h, v.site, v.date, v.pounds, rand.int(8, 20))
    await signOut(page)
  })

  await test.step('the household page picks the earliest site and the latest pounds', async () => {
    await signIn(page, INTAKE, PASSWORD)
    await householdShows(id, { firstSite: sites[0].name, lastPounds: visits[0].pounds, visits: thisYear(visits) })
    await signOut(page)
  })

  await test.step('a visit today moves the last pounds', async () => {
    await signIn(page, VOLUNTEER, PASSWORD)
    await giveFood(page, h, newest.site, newest.date, newest.pounds, rand.int(8, 20))
    await signOut(page)
    await signIn(page, INTAKE, PASSWORD)
    await householdShows(id, { firstSite: sites[0].name, lastPounds: newest.pounds, visits: thisYear([...visits, newest]) })
    await signOut(page)
  })

  await test.step('a paper log visit from further back moves the first site', async () => {
    await signIn(page, VOLUNTEER, PASSWORD)
    await giveFood(page, h, oldest.site, oldest.date, oldest.pounds, rand.int(8, 20))
    await signOut(page)
    await signIn(page, INTAKE, PASSWORD)
    await householdShows(id, { firstSite: oldest.site, lastPounds: newest.pounds, visits: thisYear([...visits, newest, oldest]) })
    await signOut(page)
  })

  await test.step('development staff read the same two figures', async () => {
    await signIn(page, DEVELOPMENT, PASSWORD)
    await householdShows(id, { firstSite: oldest.site, lastPounds: newest.pounds, visits: thisYear([...visits, newest, oldest]) })
    await signOut(page)
  })
})
