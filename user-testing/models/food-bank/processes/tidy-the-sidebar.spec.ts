// Food bank process 9: an admin tidies a staff sidebar. The warehouse asks
// for the food safety guide in their menu. The admin adds it to their
// sidebar in a group of its own; the warehouse lead sees it at their next
// sign-in and intake does not. Then the guide moves, and it comes off.
//
// Varies each run: the group's heading and the link's title.
import { says } from '../../../lib/language.ts'
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { type Page } from '@playwright/test'
import { fromMenu, landed, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { PASSWORD, foodBank } from '../spec.ts'
import { INTAKE, WAREHOUSE } from '../work.ts'

const SIDEBAR = foodBank.sidebars!.find((s) => s.profiles.includes('Warehouse'))!
const URL = 'https://example.org/food-safety'

test('an admin tidies the warehouse’s sidebar', async ({ page, rand }) => {
  const heading = rand.pick(['Guides', 'Reference', 'Food safety'])
  const title = `${rand.pick(['Food safety guide', 'Cold storage rules', 'Recall checklist'])} ${rand.int(10, 99)}`
  test.info().annotations.push({ type: 'varies', description: `"${title}" under ${heading}` })

  const groups = page.locator('.nav-group')
  const editSidebar = async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await fromMenu(page, 'Sidebars')
    await page.getByRole('main').getByRole('link', { name: SIDEBAR.name, exact: true }).click()
    await expect(page.locator('#sidebar-name')).toHaveValue(SIDEBAR.name)
    await expect(groups.first()).toBeVisible()
    await settled(page)
  }
  const save = async () => {
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await landed(page, () => expect(page.getByText('Saved.')).toBeVisible())
  }
  /** What the signed-in person's menu links to, in order. */
  const menu = async (p: Page) => (await p.locator('nav.sidebar > a:not(.brand)').allTextContents()).map((t) => t.replace('↗', '').trim())
  /** Whether a menu holds these links and no others, in this order. */
  const holds = (shown: string[], links: string[]) => shown.length === links.length && shown.every((one, i) => says(one, links[i]))
  const usual = SIDEBAR.groups.flatMap((g) => g.items.map((i) => i.title))

  await test.step('the admin adds the guide to the warehouse’s sidebar', async () => {
    await editSidebar()
    await expect(groups).toHaveCount(SIDEBAR.groups.length)
    await page.getByRole('button', { name: 'Add a group' }).click()
    const group = groups.nth(SIDEBAR.groups.length)
    await group.getByLabel(/^Heading for group/).fill(heading)
    await group.getByRole('button', { name: 'Add a link' }).click()
    await group.getByLabel('What to add').selectOption('link')
    await group.getByLabel('Link title').fill(title)
    await group.getByLabel('Web address').fill(URL)
    await settled(page)
    await group.getByRole('button', { name: 'Add', exact: true }).click()
    await expect(group.locator('.nav-row')).toHaveCount(1)
    await save()
    await settled(page)
    await signOut(page)
  })

  await test.step('the warehouse lead has the guide in their menu, and intake does not', async () => {
    await signIn(page, WAREHOUSE, PASSWORD)
    await expect.poll(async () => holds(await menu(page), [...usual, title]), `the menu is ${[...usual, title].join(', ')}`).toBe(true)
    const link = page.locator('nav.sidebar a', { hasText: title })
    await expect(link).toHaveAttribute('href', URL)
    await expect(link).toHaveAttribute('target', '_blank')
    await expect(page.locator('nav.sidebar .section', { hasText: heading })).toHaveCount(1)
    await signOut(page)
    await signIn(page, INTAKE, PASSWORD)
    await expect.poll(async () => (await menu(page)).length).toBeGreaterThan(0)
    expect(await menu(page)).not.toContain(title)
    await signOut(page)
  })

  await test.step('the guide moves, and the admin takes it off again', async () => {
    await editSidebar()
    await groups.nth(SIDEBAR.groups.length).getByRole('button', { name: 'Remove group' }).click()
    await expect(groups).toHaveCount(SIDEBAR.groups.length)
    await save()
    await signOut(page)
    await signIn(page, WAREHOUSE, PASSWORD)
    await expect.poll(async () => holds(await menu(page), usual), `the menu is ${usual.join(', ')} again`).toBe(true)
    await signOut(page)
  })
})
