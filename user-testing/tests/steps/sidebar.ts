// Sidebars: changed in Setup, and read as the menu each person gets.
import type { Page } from '@playwright/test'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { says } from '../../lib/language.ts'
import type { Model } from '../../lib/models.ts'
import { fromMenu, landed, settled } from '../../lib/ui/basics.ts'

const groups = (page: Page) => page.locator('.nav-group')

const sidebarOf = (model: Model, name: string) => model.spec.sidebars.find((s) => s.name === name)!

async function edit(page: Page, name: string) {
  await fromMenu(page, 'Sidebars')
  await page.getByRole('main').getByRole('link', { name, exact: true }).click()
  await expect(page.locator('#sidebar-name')).toHaveValue(name)
  await expect(groups(page).first()).toBeVisible()
  await settled(page)
}

async function save(page: Page) {
  await page.locator('.page-header').getByRole('button', { name: 'Save', exact: true }).click()
  await landed(page, () => expect(page.locator('.alert', { hasText: 'Saved.' })).toBeVisible())
  await settled(page)
}

/** What the signed-in person's menu links to, in order. */
const menu = async (page: Page) =>
  (await page.locator('nav.sidebar > a:not(.brand):not(.account-menu-link)').allTextContents()).map((t) => t.replace('↗', '').trim())

/** The menu has these links and no others, in this order. */
async function menuIs(page: Page, links: string[]) {
  await expect.poll(async () => {
    const shown = await menu(page)
    return shown.length === links.length && shown.every((one, i) => says(one, links[i]))
  }, `the menu is ${links.join(', ')}`).toBe(true)
}

const usual = (model: Model, name: string) => sidebarOf(model, name).groups.flatMap((g) => g.items.map((i) => i.title))

When('I add a group {string} to the {string} sidebar, with the link {string} to {string}', async ({ page, notes, model }, heading: string, name: string, title: string, address: string) => {
  const before = sidebarOf(model, name).groups.length
  await edit(page, name)
  await expect(groups(page)).toHaveCount(before)
  await page.getByRole('button', { name: 'Add a group' }).click()
  const group = groups(page).nth(before)
  await group.getByLabel(/^Heading for group/).fill(heading)
  await group.getByRole('button', { name: 'Add a link' }).click()
  await group.getByLabel('What to add').selectOption('link')
  await group.getByLabel('Link title').fill(notes.text(title))
  await group.getByLabel('Web address').fill(address)
  await settled(page)
  await group.getByRole('button', { name: 'Add', exact: true }).click()
  await expect(group.locator('.nav-row')).toHaveCount(1)
  await save(page)
})

When('I remove the newest group from the {string} sidebar', async ({ page, model }, name: string) => {
  await edit(page, name)
  await groups(page).last().getByRole('button', { name: 'Remove group' }).click()
  await expect(groups(page)).toHaveCount(sidebarOf(model, name).groups.length)
  await save(page)
})

Then("my menu has the {string} sidebar's usual links, then {string} under {string}", async ({ page, notes, model }, name: string, title: string, heading: string) => {
  await menuIs(page, [...usual(model, name), notes.text(title)])
  await expect(page.locator('nav.sidebar .section', { hasText: heading })).toHaveCount(1)
})

Then("my menu has only the {string} sidebar's usual links", ({ page, model }, name: string) => menuIs(page, usual(model, name)))

Then("my menu doesn't have {string}", async ({ page, notes }, title: string) => {
  await expect.poll(async () => (await menu(page)).length).toBeGreaterThan(0)
  expect(await menu(page)).not.toContain(notes.text(title))
})

Then('the menu link {string} leads to {string} in a new tab', async ({ page, notes }, title: string, address: string) => {
  const link = page.locator('nav.sidebar a', { hasText: notes.text(title) })
  await expect(link).toHaveAttribute('href', address)
  await expect(link).toHaveAttribute('target', '_blank')
})
