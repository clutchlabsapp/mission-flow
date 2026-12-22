// Arts center process 10: the front desk starts the day. They sign in to
// their home page, sell a membership from the form on it, find the new
// member in the Members list, look at the reports, and check the help for
// something they have forgotten.
//
// Varies each run: the member, the plan and how long it runs, and what they
// look up in the help.
import { expect, test } from '../../../lib/fixtures.ts'
import { someone } from '../../../lib/people.ts'
import { fromMenu, isoDate, landed, open, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { fill, newRecord, shown } from '../../../lib/ui/records.ts'
import { PASSWORD } from '../spec.ts'
import { PLANS } from '../starter.ts'

const FRONT_DESK = 'rosa@arts.example.org'

test('the front desk starts the day', async ({ page, rand }) => {
  const adult = someone(rand)
  if (!adult.email) adult.email = `member${rand.int(1, 99999)}@example.com`
  const plan = rand.pick(PLANS)
  const today = new Date()
  const ends = isoDate(new Date(today.getTime() + rand.int(90, 360) * 86_400_000))
  const question = rand.pick(['dashboard', 'membership', 'files'])
  test.info().annotations.push({ type: 'varies', description: `${plan.name} until ${ends}; looks up "${question}"` })

  await test.step('the front desk signs in to their own home page', async () => {
    await signIn(page, FRONT_DESK, PASSWORD)
    await expect(page.getByRole('heading', { level: 1, name: 'Front desk' })).toBeVisible()
    for (const block of ['Waitlisted students by course', 'Memberships ending in the next 30 days']) {
      await expect(page.getByRole('heading', { level: 2, name: block })).toBeVisible()
    }
    await settled(page)
  })

  await test.step('they add a person, then sell them a membership from the home page', async () => {
    await newRecord(page, 'person', {
      'First Name': adult.first, 'Last Name': adult.last, Email: adult.email,
      ...(adult.phone ? { Phone: adult.phone } : {}), Type: 'Supporter',
    })
    await fromMenu(page, 'Home')
    const form = page.locator('.home-block form.record-form')
    await fill(page, form, {
      'Member name': adult.full,
      Person: { find: adult.last, pick: adult.full }, Plan: { find: plan.name },
      'Start date': isoDate(today), 'End date': ends, Status: 'Active',
    })
    await form.getByRole('button', { name: 'Save' }).click()
    await landed(page, () => expect(page.getByRole('status').filter({ hasText: `Saved ${adult.full}` })).toBeVisible())
    await settled(page)
  })

  await test.step('they find the new member in the Members list', async () => {
    await fromMenu(page, 'Members')
    await expect(page).toHaveURL(/\/o\/member$/)
    await expect(page.getByRole('heading', { level: 1, name: 'Members' })).toBeVisible()
    await page.getByRole('main').getByPlaceholder('Search…').fill(adult.full)
    await expect(page.getByText('1 record', { exact: true })).toBeVisible()
    await settled(page)
    await page.getByRole('main').getByRole('link', { name: adult.full }).first().click()
    await expect(page.getByRole('heading', { level: 1, name: adult.full })).toBeVisible()
    await settled(page)
    expect(await shown(page, 'End date')).toContain(ends)
    expect(await shown(page, 'Plan')).toContain(plan.name)
  })

  await test.step('an old bookmark to the reports still lands on Views', async () => {
    await open(page, '/reports')
    await expect(page).toHaveURL(/\/views$/)
    await expect(page.getByRole('main').getByRole('link', { name: 'Memberships ending in the next 30 days', exact: true })).toBeVisible()
  })

  await test.step(`they look up "${question}" in the help`, async () => {
    await open(page, '/help')
    await expect(page.getByRole('heading', { level: 1, name: 'Help' })).toBeVisible()
    await expect(page.locator('article.help-content')).not.toBeEmpty()
    // The pages about setting the system up are for administrators.
    await expect(page.getByRole('navigation', { name: 'Help pages' }).getByRole('link', { name: /Audit log/i })).toHaveCount(0)
    await page.getByLabel('Search help').fill(question)
    const result = page.locator('.help-nav .result').first()
    await expect(result).toBeVisible()
    await settled(page)
    const title = (await result.locator('strong').innerText()).trim()
    await result.click()
    await expect(page.locator('.help-main h2').first()).toHaveText(title)
    await expect(page).toHaveURL(/\/help\/.+/)
    await settled(page)
    await signOut(page)
  })
})
