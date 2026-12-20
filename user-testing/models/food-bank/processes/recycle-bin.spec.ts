// Food bank process 6: a deleted food load comes back from the recycle bin.
// The warehouse lead logs two loads and the pounds show in the category view.
// The administrator deletes one of them by mistake, then finds it in the
// recycle bin and restores it, so its weight is counted again. To keep the
// bin tidy the administrator also purges the other load for good, which
// takes its page with it and leaves the restored one out of the bin.
//
// Varies each run: the two donors, the load names, their categories, and
// how heavy each one is.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { recycleBin, shown } from '../../../lib/ui/records.ts'
import { figure, groupCount, groupSum, openView, viewTotal } from '../../../lib/ui/views.ts'
import { open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { PASSWORD } from '../spec.ts'
import { RESCUE } from '../starter.ts'
import { CATEGORIES, WAREHOUSE, aDonor, donorName, logLoad, type Load } from '../work.ts'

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
  const [doomed, purge] = loads
  const categories = [...new Set(loads.map((l) => l.category))]
  const poundsOf = (list: Load[]) => list.reduce((sum, l) => sum + l.pounds, 0)
  test.info().annotations.push({
    type: 'varies',
    description: `${doomed.name} (${doomed.pounds} lb) is restored; ${purge.name} (${purge.pounds} lb) is purged`,
  })

  /** What the category view says while `live` of the two loads are on file. */
  const shows = async (live: Load[]) => {
    expect(await viewTotal(page), 'loads in the view').toBe(live.length)
    for (const category of categories) {
      const here = live.filter((l) => l.category === category)
      expect(await groupCount(page, category), `loads under ${category}`).toBe(here.length)
      if (here.length) expect(await groupSum(page, category), `pounds under ${category}`).toBe(poundsOf(here))
    }
  }

  let doomedId = '', purgeId = ''
  await test.step('the warehouse lead logs two loads', async () => {
    await signIn(page, WAREHOUSE.email, PASSWORD)
    doomedId = await logLoad(page, doomed)
    purgeId = await logLoad(page, purge)
    await openView(page, 'Food in by category')
    await shows(loads)
    await signOut(page)
  })

  await test.step('the administrator deletes one load by mistake', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, `/o/foodDonation/${doomedId}`)
    expect(await shown(page, 'Load'), 'the load on screen').toBe(doomed.name)
    expect(figure(await shown(page, 'Weight (lb)')), 'and its weight').toBe(doomed.pounds)
    page.once('dialog', (d) => d.accept())
    await page.getByRole('button', { name: 'Delete', exact: true }).click()
    // The record is gone from its own list, and its page is gone with it.
    await page.waitForURL((url) => !url.pathname.startsWith('/o/foodDonation/'))
    await open(page, `/o/foodDonation/${doomedId}`)
    await expect(page.locator('.alert.alert-danger'), 'the deleted load has no page').toHaveText('Record not found')
    await signOut(page)
  })

  await test.step('the bin lists both deletes, and the load comes back', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    const bin = await recycleBin(page)
    await expect(bin.filter({ hasText: doomed.name }), 'the mistaken delete').toHaveCount(1)
    await expect(bin.filter({ hasText: purge.name }), 'the load to purge later').toHaveCount(1)
    // The bin says who deleted it.
    await expect(bin.filter({ hasText: doomed.name }).first()).toContainText('Administrator')
    await bin.filter({ hasText: doomed.name }).first().getByRole('button', { name: 'Restore' }).click()
    page.once('dialog', (d) => d.accept())
    await expect(page.getByText('1 record restored.'), 'the restore notice').toBeVisible()
    // A restored record leaves the bin; the other delete stays on the list.
    await expect(bin.filter({ hasText: doomed.name }), 'the restored load').toHaveCount(0)
    await expect(bin.filter({ hasText: purge.name }), 'the load still in the bin').toHaveCount(1)
    // Its own page is there again, with the numbers it had.
    await open(page, `/o/foodDonation/${doomedId}`)
    expect(await shown(page, 'Load'), 'the restored load').toBe(doomed.name)
    expect(figure(await shown(page, 'Weight (lb)')), 'and its weight').toBe(doomed.pounds)
    expect(figure(await shown(page, 'Estimated value')), 'and its value').toBe(doomed.value)
    await signOut(page)
  })

  await test.step('the other load is purged for good', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    const bin = await recycleBin(page)
    await bin.filter({ hasText: purge.name }).first().getByRole('button', { name: 'Delete for good' }).click()
    page.once('dialog', (d) => d.accept())
    await expect(page.getByText('1 record deleted for good.'), 'the purge notice').toBeVisible()
    // The purged delete is gone from the bin, and so is the restored one.
    await expect(bin.filter({ hasText: purge.name }), 'the purged load').toHaveCount(0)
    await expect(bin.filter({ hasText: doomed.name }), 'the restored load').toHaveCount(0)
    // Its page is gone for good, too.
    await open(page, `/o/foodDonation/${purgeId}`)
    await expect(page.locator('.alert.alert-danger'), 'the purged load has no page').toHaveText('Record not found')
    await signOut(page)
  })

  await test.step('the pounds in the view are the restored load alone', async () => {
    await signIn(page, WAREHOUSE.email, PASSWORD)
    await openView(page, 'Food in by category')
    await shows([doomed])
    await signOut(page)
  })
})
