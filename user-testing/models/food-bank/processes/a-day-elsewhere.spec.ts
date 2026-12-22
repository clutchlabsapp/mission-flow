// Food bank process 11: the organization's day starts at its own midnight.
// An admin logs two food loads, one received on today's date in UTC and one
// on today's date in a place where it is already, or still, another day. A
// view of the loads received today shows the first. They set the
// organization's time zone to that place, and the same view shows the
// second instead; set back to UTC, it shows the first again.
//
// Somewhere is always on another date from UTC: Kiritimati, 14 hours ahead,
// from 10:00 UTC, and Pago Pago, 11 hours behind, until 11:00.
//
// It runs on a server of its own: the time zone changes every report.
//
// Varies each run: the loads, and by the clock, which place.
import { expect, testAlone } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { createView } from '../../../lib/admin/reports.ts'
import { landed, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { newRecord } from '../../../lib/ui/records.ts'
import { viewTotal } from '../../../lib/ui/views.ts'

const test = testAlone('time-zone')

/** The date it is now in a time zone, as yyyy-mm-dd. */
const dateIn = (zone: string) => new Intl.DateTimeFormat('en-CA', { timeZone: zone, dateStyle: 'short' }).format(new Date())

test('today follows the organization’s time zone', async ({ page, rand }) => {
  // Too close to midnight UTC, the date would change under the test.
  const toMidnight = 86_400_000 - (Date.now() % 86_400_000)
  if (toMidnight < 5 * 60_000) {
    test.setTimeout(12 * 60_000)
    await new Promise((r) => setTimeout(r, toMidnight + 1_000))
  }
  const place = new Date().getUTCHours() >= 10 ? 'Pacific/Kiritimati' : 'Pacific/Pago_Pago'
  const n = rand.int(1000, 9999)
  const here = { name: `Bread run ${n}`, date: dateIn('UTC') }
  const there = { name: `Milk run ${n}`, date: dateIn(place) }
  expect(there.date, `${place} is on another date`).not.toBe(here.date)
  test.info().annotations.push({ type: 'varies', description: `${place}: ${there.date}; UTC: ${here.date}` })

  let view = ''
  const setZone = async (zone: string) => {
    await open(page, '/admin/jobs')
    await page.locator('#time-zone').selectOption(zone)
    await page.getByRole('button', { name: 'Save time zone' }).click()
    await landed(page, () => expect(page.locator('.alert-primary')).toContainText(`Dates and schedules now follow ${zone}.`))
  }
  const showsOnly = async (load: { name: string }, other: { name: string }) => {
    await open(page, view)
    await expect(page.locator('tbody tr', { hasText: load.name })).toBeVisible()
    await expect(page.locator('tbody tr', { hasText: other.name })).toHaveCount(0)
    expect(await viewTotal(page)).toBe(1)
  }

  await test.step('the admin logs two loads and makes a view of today’s', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    // A new organization follows UTC until someone says otherwise.
    await open(page, '/admin/jobs')
    await expect(page.locator('#time-zone')).toHaveValue('UTC')
    for (const load of [here, there]) {
      await newRecord(page, 'foodDonation', { Load: load.name, Received: load.date, Category: 'Bakery', 'Weight (lb)': rand.int(5, 80), Source: 'Grocery rescue' })
    }
    await createView(page, {
      name: `Loads today ${n}`, object: 'foodDonation', columns: ['Load', 'Received'],
      // Only these two: the snapshot may hold loads received today.
      filters: [{ field: 'Received', op: 'is today' }, { field: 'Load', op: 'contains', value: String(n) }],
    })
    view = new URL(page.url()).pathname.replace(/\/edit$/, '')
  })

  await test.step('in UTC, the view shows the load of today’s date there', () => showsOnly(here, there))

  await test.step(`the admin sets the time zone to ${place}, and the view follows`, async () => {
    await setZone(place)
    await showsOnly(there, here)
    await open(page, '/admin/jobs')
    await expect(page.locator('#time-zone'), 'the choice is kept').toHaveValue(place)
  })

  await test.step('set back to UTC, it shows the first again', async () => {
    await setZone('UTC')
    await showsOnly(here, there)
    await signOut(page)
  })
})
