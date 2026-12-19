// Food bank process 3: a holiday food drive. The executive director sets
// up the drive with a goal in pounds, the warehouse lead logs every load
// under it (moving one that went to the wrong program), development staff
// email a thank-you to each large donor, and the director checks the total
// against the goal. The drive counts its own pounds as a roll-up, which
// must follow the load that moves to it.
//
// Varies each run: number of loads, the donor mix (people, businesses,
// schools), which load is logged to the wrong program.
import { expect, test } from '../../../lib/fixtures.ts'
import { isoDate, signIn, signOut } from '../../../lib/ui/basics.ts'
import { editRecord, emailFromRecord, newRecord, shown } from '../../../lib/ui/records.ts'
import { openFromSearch, search } from '../../../lib/ui/search.ts'
import { figure, groupSum, openView } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { RESCUE } from '../starter.ts'
import { CATEGORIES, DEVELOPMENT, DIRECTOR, type Load, WAREHOUSE, aDonor, donorName, logLoad } from '../work.ts'

const LARGE = 200

test('a holiday food drive', async ({ page, rand }) => {
  test.setTimeout(10 * 60_000)
  const drive = `Holiday food drive #${rand.int(100, 999)}`
  const goal = rand.pick([1500, 2000, 3000])
  const donors = Array.from({ length: rand.int(3, 5) }, () => aDonor(rand))
  // A load or two from each donor; the first donor always gives a lot.
  const loads: Load[] = donors.flatMap((donor, i) => Array.from({ length: rand.int(1, 2) }, (_, n) => {
    const pounds = i === 0 && n === 0 ? rand.int(LARGE, 600) : rand.skewed(20, 500)
    return {
      name: `${donorName(donor)} ${n + 1}`, date: new Date(Date.now() - rand.int(0, 20) * 86_400_000), donor,
      category: rand.pick(CATEGORIES), pounds, value: Math.round(pounds * 1.9),
      source: donor.kind === 'person' ? 'Individual' : 'Food drive', drive,
    } satisfies Load
  }))
  const wrong = rand.int(0, loads.length - 1)
  const total = loads.reduce((sum, l) => sum + l.pounds, 0)
  test.info().annotations.push({
    type: 'varies',
    description: `${loads.length} loads from ${donors.map((d) => d.kind === 'person' ? 'a person' : `a ${d.type.toLowerCase()}`).join(', ')}; ${total} lb against ${goal}`,
  })

  await test.step('the director sets up the drive with a goal', async () => {
    await signIn(page, DIRECTOR, PASSWORD)
    await newRecord(page, 'initiative', {
      Name: drive, Type: 'Event', Status: 'Active', 'Start Date': isoDate(new Date(Date.now() - 21 * 86_400_000)), 'Goal (lb)': goal,
    })
    await signOut(page)
  })

  await test.step(`the warehouse lead logs ${loads.length} loads`, async () => {
    await signIn(page, WAREHOUSE, PASSWORD)
    const ids: string[] = []
    for (const [i, load] of loads.entries()) ids.push(await logLoad(page, i === wrong ? { ...load, drive: RESCUE } : load))
    // Spotted on the drive's page: its Pounds collected (a roll-up) is
    // short by one load, so that load is moved.
    await openFromSearch(page, drive, 'Initiatives', drive)
    expect(figure(await shown(page, 'Pounds collected')), 'pounds before the move').toBe(total - loads[wrong].pounds)
    await editRecord(page, 'foodDonation', ids[wrong], { Drive: { find: drive, pick: drive } })
    expect(await shown(page, 'Drive')).toBe(drive)
    await openFromSearch(page, drive, 'Initiatives', drive)
    expect(figure(await shown(page, 'Pounds collected')), 'pounds after the move').toBe(total)
    await signOut(page)
  })

  const large = donors.filter((d) => d.kind === 'person' && loads.some((l) => l.donor === d && l.pounds >= LARGE))
  await test.step(`development thanks ${large.length} large donors by email`, async () => {
    await signIn(page, DEVELOPMENT, PASSWORD)
    for (const d of large) {
      const name = donorName(d)
      await openFromSearch(page, name, 'People', name)
      await emailFromRecord(page, `Thank you for giving to the ${drive}`, `Dear ${name.split(' ')[0]},\n\nYour food will reach families this month. Thank you.`)
      // The email is kept on their record as an Interaction.
      await expect(async () => {
        await expect(await search(page, `Thank you for giving to the ${drive}`, 'Interactions')).not.toHaveCount(0)
      }).toPass({ timeout: 30_000 })
    }
    await signOut(page)
  })

  await test.step('the director checks the total against the goal', async () => {
    await signIn(page, DIRECTOR, PASSWORD)
    await openFromSearch(page, drive, 'Initiatives', drive)
    expect(Number((await shown(page, 'Goal (lb)')).replace(/,/g, ''))).toBe(goal)
    expect(figure(await shown(page, 'Pounds collected'))).toBe(total)
    await openView(page, 'Food in by drive')
    expect(await groupSum(page, drive)).toBe(total)
  })
})
