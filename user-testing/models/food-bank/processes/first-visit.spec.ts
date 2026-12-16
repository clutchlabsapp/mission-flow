// Food bank process 1: a new household gets food on their first visit. The
// intake coordinator checks they aren't registered already and looks for
// their pre-registration, registers them, a pantry volunteer gives them
// food the same day, and intake sees them among this month's new
// households.
//
// Varies each run: household size, dietary needs, a contact already in
// Mission Flow (who must not be added twice), no phone or email, and
// whether they pre-registered online.
import { expect, test } from '../../../lib/fixtures.ts'
import { signIn, signOut } from '../../../lib/ui/basics.ts'
import { entry, openEntries } from '../../../lib/ui/entries.ts'
import { newRecord } from '../../../lib/ui/records.ts'
import { search } from '../../../lib/ui/search.ts'
import { openView } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { INTAKE, VOLUNTEER, aHousehold, giveFood, poundsFor, preRegister, registerHousehold, size } from '../work.ts'

test('a new household gets food on their first visit', async ({ page, browser, baseURL, rand }) => {
  const h = aHousehold(rand)
  const known = rand.chance(0.4)
  const online = rand.chance(0.6)
  test.info().annotations.push({
    type: 'varies',
    description: `${size(h)} people, ${h.diet.join(' and ') || 'no dietary needs'}${known ? ', contact already known' : ''}${online ? ', pre-registered' : ''}${h.phone ? '' : ', no phone'}`,
  })

  if (known) {
    await test.step('the contact is already in Mission Flow from a holiday drive last year', async () => {
      await signIn(page, INTAKE, PASSWORD)
      await newRecord(page, 'person', { 'First Name': h.first, 'Last Name': h.last, Type: 'Supporter' })
      await signOut(page)
    })
  }
  if (online) await test.step('they pre-register at /f/register', () => preRegister(browser, baseURL, rand, h))

  await test.step('intake checks for them, then registers the household', async () => {
    await signIn(page, INTAKE, PASSWORD)
    if (online) {
      await openEntries(page, 'Household pre-registration')
      await entry(page, h.first, h.last).getByRole('button', { name: 'View' }).click()
      await expect(page.locator('.answers')).toContainText(h.zip)
      await page.keyboard.press('Escape')
    }
    await registerHousehold(page, h, new Date(), online)
    // However they came in, the contact is in Mission Flow once.
    const people = await search(page, h.full, 'People')
    await expect(people.filter({ hasText: h.full })).toHaveCount(1)
    await signOut(page)
  })

  await test.step('a pantry volunteer finds them by name and gives them food', async () => {
    await signIn(page, VOLUNTEER, PASSWORD)
    await giveFood(page, h, 'Main pantry', new Date(), poundsFor(rand, h), rand.int(8, 20))
    await signOut(page)
  })

  await test.step('intake sees them among this month’s new households', async () => {
    await signIn(page, INTAKE, PASSWORD)
    await openView(page, 'New households this month')
    await expect(page.locator('tbody tr', { hasText: h.name })).toBeVisible()
  })
})
