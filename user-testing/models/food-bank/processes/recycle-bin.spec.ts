// Food bank process 5: the recycle bin. The warehouse lead logs two loads
// and their pounds show in the category view. The lead can edit a load but
// not delete one, so it is the administrator who takes both off the record
// pages, one of them by mistake; only an administrator can reach the Recycle
// Bin either, so the administrator puts the mistaken one back and throws the
// other away for good. The restored load is counted again, the purged one is
// gone from its page and from the view, and neither delete is left in the
// bin.
//
// Other tests in the same worker share the database, and may have logged
// loads or deleted records already, so the view and the bin are counted
// first and every check is against those counts.
//
// Varies each run: the two donors, the load names, their categories, and
// how heavy each one is.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { recycleBin, recycleBinSize, shown } from '../../../lib/ui/records.ts'
import { figure, groupCount, groupSum, openView, viewTotal } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { RESCUE } from '../starter.ts'
import { CATEGORIES, type Load, WAREHOUSE, aDonor, donorName, logLoad } from '../work.ts'

test('a deleted food load comes back from the recycle bin', async ({ page, rand }) => {
  const donors = [aDonor(rand), aDonor(rand)]
  const loads: Load[] = donors.map((donor, i) => {
    const pounds = rand.skewed(40, 400)
    return {
      name: `${donorName(donor)} ${i === 0 ? 'first' : 'second'}`, date: new Date(),
      donor, category: rand.pick(CATEGORIES), pounds, value: Math.round(pounds * 1.9),
      source: donor.kind === 'person' ? 'Individual' : 'Grocery rescue', drive: RESCUE,
    } satisfies Load
  })
  const [mistaken, purged] = loads
  const categories = [...new Set(loads.map((l) => l.category))]
  const poundsOf = (list: Load[]) => list.reduce((sum, l) => sum + l.pounds, 0)
  test.info().annotations.push({
    type: 'varies',
    description: `${mistaken.name} (${mistaken.pounds} lb) is restored; ${purged.name} (${purged.pounds} lb) is purged`,
  })

  /** What the category view held before this test logged anything. */
  const before = { total: 0, count: new Map<string, number>(), pounds: new Map<string, number>() }
  /** What the category view says while `live` of the two loads are on file. */
  const shows = async (live: Load[]) => {
    expect(await viewTotal(page), 'loads in the view').toBe(before.total + live.length)
    for (const category of categories) {
      const here = live.filter((l) => l.category === category)
      expect(await groupCount(page, category), `loads under ${category}`).toBe(before.count.get(category)! + here.length)
      expect((await groupSum(page, category)) ?? 0, `pounds under ${category}`).toBe(before.pounds.get(category)! + poundsOf(here))
    }
  }

  let binBefore = 0
  await test.step('the view and the bin are counted before anything is logged', async () => {
    await signIn(page, WAREHOUSE, PASSWORD)
    await openView(page, 'Food in by category')
    before.total = await viewTotal(page)
    for (const category of categories) {
      before.count.set(category, await groupCount(page, category))
      before.pounds.set(category, (await groupSum(page, category)) ?? 0)
    }
    await signOut(page)
    await signIn(page, ADMIN.email, ADMIN.password)
    binBefore = await recycleBinSize(page)
    await signOut(page)
  })

  let mistakenId = '', purgedId = ''
  await test.step('the view before the lead logs their loads', async () => {
    await signIn(page, WAREHOUSE, PASSWORD)
    await openView(page, 'Food in by category')
    baseTotal = await viewTotal(page)
    for (const category of categories) {
      baseCount.set(category, await groupCount(page, category))
      basePounds.set(category, (await groupSum(page, category)) ?? 0)
    }
    await signOut(page)
  })

  await test.step('the warehouse lead logs two loads', async () => {
    await signIn(page, WAREHOUSE, PASSWORD)
    mistakenId = await logLoad(page, mistaken)
    purgedId = await logLoad(page, purged)
    await openView(page, 'Food in by category')
    await shows(loads)
    await signOut(page)
  })

  // The Warehouse profile creates, edits and sees every Food Donation, but
  // never deletes one, so its record page offers the Edit link and no Delete
  // button. An administrator has every permission, so confirming a delete
  // there takes the person to the list of Food Donations.
  await test.step('the warehouse lead can edit a load but not delete it', async () => {
    await signIn(page, WAREHOUSE, PASSWORD)
    await open(page, `/o/foodDonation/${mistakenId}`)
    expect(await shown(page, 'Load'), 'the load on screen').toBe(mistaken.name)
    await expect(page.getByRole('link', { name: 'Edit' }), 'the lead can edit it').toBeVisible()
    await expect(page.getByRole('button', { name: 'Delete', exact: true }), 'but not delete it').toHaveCount(0)
    await signOut(page)
  })

  await test.step('the administrator deletes both loads, one of them by mistake', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    for (const [load, id] of [[mistaken, mistakenId], [purged, purgedId]] as const) {
      await open(page, `/o/foodDonation/${id}`)
      expect(await shown(page, 'Load'), 'the load on screen').toBe(load.name)
      page.once('dialog', (d) => d.accept())
      await page.getByRole('button', { name: 'Delete', exact: true }).click()
      await page.waitForURL((url) => !url.pathname.startsWith('/o/foodDonation/'))
    }
    // A deleted record has no page of its own any more.
    await open(page, `/o/foodDonation/${mistakenId}`)
    await expect(page.locator('.alert.alert-danger'), 'the deleted load has no page').toHaveText('Record not found')
    await signOut(page)
  })

  await test.step('the bin lists both deletes, newest first', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    const bin = await recycleBin(page)
    const gone = bin.filter({ hasText: mistaken.name })
    const goneForGood = bin.filter({ hasText: purged.name })
    await expect(gone, 'the mistaken delete').toHaveCount(1)
    await expect(goneForGood, 'the load to throw away').toHaveCount(1)
    // The bin names the record, its object, and who deleted it.
    await expect(gone.locator('td[data-label="Record"]')).toHaveText(mistaken.name)
    await expect(gone.locator('td[data-label="Object"]')).toHaveText('Food Donation')
    await expect(gone.locator('td[data-label="By"]'), 'the person who deleted it').toHaveText('Administrator')
    // The newest delete is on top, so the load deleted second comes first.
    const rows = await bin.allInnerTexts()
    expect(rows[0], 'the newest delete').toContain(purged.name)
  })

  await test.step('the administrator restores the mistaken load', async () => {
    const bin = await recycleBin(page)
    const gone = bin.filter({ hasText: mistaken.name })
    page.once('dialog', (d) => d.accept())
    await gone.getByRole('button', { name: 'Restore' }).click()
    await expect(page.getByText('1 record restored.'), 'the restore notice').toBeVisible()
    // The bin only holds deletes that are still waiting, so a restored
    // load leaves it; the other delete stays on the list.
    await expect(bin.filter({ hasText: mistaken.name }), 'the restored load').toHaveCount(0)
    await expect(bin.filter({ hasText: purged.name }), 'the load still in the bin').toHaveCount(1)
    // Its own page is there again, with the numbers it had.
    await open(page, `/o/foodDonation/${mistakenId}`)
    expect(await shown(page, 'Load'), 'the restored load').toBe(mistaken.name)
    expect(figure(await shown(page, 'Weight (lb)')), 'and its weight').toBe(mistaken.pounds)
    expect(figure(await shown(page, 'Estimated value')), 'and its value').toBe(mistaken.value)
  })

  await test.step('the other load is thrown away for good', async () => {
    const bin = await recycleBin(page)
    page.once('dialog', (d) => d.accept())
    await bin.filter({ hasText: purged.name }).getByRole('button', { name: 'Delete for good' }).click()
    await expect(page.getByText('1 record deleted for good.'), 'the purge notice').toBeVisible()
    // Both deletes are settled, so the bin holds just what it held before.
    await expect(bin.filter({ hasText: purged.name }), 'the purged load').toHaveCount(0)
    expect(await recycleBinSize(page), 'the bin as it was before this test').toBe(binBefore)
    // Its page is gone for good, too.
    await open(page, `/o/foodDonation/${purgedId}`)
    await expect(page.locator('.alert.alert-danger'), 'the purged load has no page').toHaveText('Record not found')
    await signOut(page)
  })

  await test.step('the pounds in the view are the restored load alone', async () => {
    await signIn(page, WAREHOUSE, PASSWORD)
    await openView(page, 'Food in by category')
    await shows([mistaken])
    await signOut(page)
  })
})
