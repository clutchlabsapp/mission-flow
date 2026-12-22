// Food bank process 7: groups share the heavy loads. Food donations are
// private, so a staff member reads only the loads they logged themselves.
// Two user groups, one inside the other, were set up in the model, and an
// access rule shares the loads of at least 200 lb with the outer one: the
// volunteer in the inner group reads a heavy load they did not log, as does
// the volunteer coordinator in the outer group, while a load under the line
// stays hidden from both. The intake coordinator, in the intake group and no
// drive group, reads neither, although their profile allows them to read
// food donations. Switch the rule off and the heavy load is hidden from
// the group members too.
//
// Varies each run: the two donors, the two weights either side of the 200
// lb line, and which of the two group members reads first.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { card, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { shown } from '../../../lib/ui/records.ts'
import { search } from '../../../lib/ui/search.ts'
import { figure } from '../../../lib/ui/views.ts'
import { HEAVY_LOAD, HEAVY_RULE, OUTER_GROUP, PASSWORD } from '../spec.ts'
import { RESCUE } from '../starter.ts'
import {
  CATEGORIES, aDonor, donorName, logLoad, type Load, COORDINATOR, INTAKE, VOLUNTEER, WAREHOUSE,
} from '../work.ts'

test('user groups share the heavy loads', async ({ page, rand }) => {
  test.setTimeout(8 * 60_000)
  const heavy = rand.int(HEAVY_LOAD + 5, HEAVY_LOAD + 150)
  const light = rand.int(40, HEAVY_LOAD - 20)
  const donors = [aDonor(rand), aDonor(rand)]
  const loads: Load[] = donors.map((donor, i) => ({
    name: `${donorName(donor)} load`,
    date: new Date(Date.now() - rand.int(1, 12) * 86_400_000),
    donor,
    category: rand.pick(CATEGORIES),
    pounds: [heavy, light][i],
    value: Math.round([heavy, light][i] * 1.9),
    source: donor.kind === 'person' ? 'Individual' : 'Food drive',
    drive: RESCUE,
  }))
  // The two group members read in a random order, so one of them reads the
  // load while the other has already read it.
  const readers = rand.pick([[COORDINATOR, VOLUNTEER], [VOLUNTEER, COORDINATOR]])
  test.info().annotations.push({
    type: 'varies',
    description: `loads of ${heavy} lb and ${light} lb for ${donors.map(donorName).join(' and ')}; ${readers[0]} reads first`,
  })

  /** A load the reader may open: its own page shows the weight on it. */
  async function showsLoad(load: Load, id: string) {
    await open(page, `/o/foodDonation/${id}`)
    expect(await shown(page, 'Load'), 'the load on screen').toBe(load.name)
    expect(figure(await shown(page, 'Weight (lb)')), `pounds of ${load.name}`).toBe(load.pounds)
  }

  /** A load the reader may not: no search row, and its address refuses. */
  async function hidesLoad(load: Load, id: string) {
    const rows = await search(page, load.name, 'Food Donations')
    expect(await rows.count(), `search finds no ${load.name}`).toBe(0)
    await open(page, `/o/foodDonation/${id}`)
    const alert = page.locator('.alert.alert-danger')
    await expect(alert, `${load.name} refuses to open`).toBeVisible()
    expect(await alert.innerText(), 'the reason on screen').toContain('You do not have access')
  }

  let ids: string[] = []
  await test.step('the warehouse lead logs a load over the line and one under it', async () => {
    await signIn(page, WAREHOUSE, PASSWORD)
    for (const load of loads) ids.push(await logLoad(page, load))
    await signOut(page)
  })

  await test.step('the group members read the heavy load and not the light one', async () => {
    for (const email of readers) {
      await signIn(page, email, PASSWORD)
      await showsLoad(loads[0], ids[0])
      await hidesLoad(loads[1], ids[1])
      await signOut(page)
    }
  })

  await test.step('the intake coordinator, in the intake group only, reads neither load', async () => {
    await signIn(page, INTAKE, PASSWORD)
    for (const [i, load] of loads.entries()) await hidesLoad(load, ids[i])
    await signOut(page)
  })

  await test.step('switching the rule off hides the heavy load from the groups', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, '/admin/objects/foodDonation')
    const rules = card(page, 'Access rules')
    const row = rules.locator('table tbody tr').first()
    await expect(row, 'the rule on food donations').toContainText(HEAVY_RULE)
    await expect(row, 'the rule shares the loads over the line').toContainText(`at least ${HEAVY_LOAD}`)
    await expect(row, 'the rule shares them with the drive helpers').toContainText(OUTER_GROUP)
    await row.getByRole('button', { name: 'Edit' }).click()
    const edit = card(page, 'Edit access rule')
    await expect(edit.locator('#access-rule-label'), 'the rule opens for editing').toHaveValue(HEAVY_RULE)
    await expect(
      edit.locator('.group-picks label.pick').filter({ hasText: OUTER_GROUP }),
      'shared with the drive helpers',
    ).toBeChecked()
    await edit.locator('.field').filter({ hasText: 'Active' }).locator('input[type=checkbox]').uncheck()
    await edit.getByRole('button', { name: 'Apply' }).click()
    await page.getByRole('button', { name: 'Save object' }).click()
    await expect(rules.locator('table tbody tr td').nth(4), 'the rule is now off').toHaveText('No')
    await signOut(page)
    // The crew lose the heavy load; the person who logged it still reads it.
    await signIn(page, readers[0], PASSWORD)
    await hidesLoad(loads[0], ids[0])
    await signOut(page)
    await signIn(page, WAREHOUSE, PASSWORD)
    await showsLoad(loads[0], ids[0])
    await signOut(page)
  })
})
