// Setup › Home pages and Setup › Sidebars: what each profile sees first,
// and the links down the left.
import { type Page, expect } from '@playwright/test'
import { escapeRegex, landed, open } from '../ui/basics.ts'
import type { HomePageSpec, SidebarSpec } from '../spec.ts'

export async function createHomePage(page: Page, home: HomePageSpec) {
  await open(page, '/admin/home-pages/new')
  await page.locator('#home-name').fill(home.name)
  await page.getByRole('radio', { name: home.layout }).click()
  for (const profile of home.profiles) await page.getByLabel(profile, { exact: true }).check()
  for (const [c, items] of home.columns.entries()) {
    for (const item of items) {
      await page.getByRole('button', { name: 'Add to this column' }).nth(c).click()
      const [type, ref] = 'view' in item ? ['View', item.view]
        : 'dashboard' in item ? ['Dashboard', item.dashboard]
        : 'form' in item ? ['Form', item.form]
        : ['New record', item.newRecord]
      await page.getByLabel('What to add').selectOption({ label: type })
      const which = page.getByLabel(`Which ${type.toLowerCase()}`)
      const option = which.locator('option', { hasText: new RegExp(`^\\s*${escapeRegex(ref)}(\\s|\\(|$)`) }).first()
      await which.selectOption(await option.getAttribute('value') ?? '')
      await page.getByRole('button', { name: 'Add', exact: true }).click()
    }
  }
  await page.locator('.page-header').getByRole('button', { name: 'Save', exact: true }).click()
  await landed(page, () => page.waitForURL(/\/admin\/home-pages\/[0-9A-Fa-f-]{36}$/))
}

export async function createSidebar(page: Page, sidebar: SidebarSpec) {
  await open(page, '/admin/sidebars/new')
  await page.locator('#sidebar-name').fill(sidebar.name)
  for (const profile of sidebar.profiles) await page.getByLabel(profile, { exact: true }).check()
  // A new sidebar starts as a copy of the standard one; clear it first.
  // Wait for the copy to be drawn, and for each group to go before the
  // next click: a group fades out, and a click on one leaving is lost.
  const remove = page.getByRole('button', { name: 'Remove group' })
  await expect(page.locator('.nav-group').first()).toBeVisible()
  for (let left = await remove.count(); left > 0; left--) {
    await remove.first().click()
    await expect(remove).toHaveCount(left - 1)
  }
  for (const [g, group] of sidebar.groups.entries()) {
    if ((await page.locator('.nav-group').count()) <= g) await page.getByRole('button', { name: 'Add a group' }).click()
    const block = page.locator('.nav-group').nth(g)
    await block.getByLabel(`Heading for group ${g + 1}`).fill(group.title)
    for (const item of group.items) {
      await block.getByRole('button', { name: 'Add a link' }).click()
      await block.getByLabel('What to add').selectOption({ label: item.type })
      const which = block.getByLabel(`Which ${item.type.toLowerCase()}`)
      await which.selectOption({ label: item.title })
      await block.getByRole('button', { name: 'Add', exact: true }).click()
    }
  }
  await page.locator('.page-header').getByRole('button', { name: 'Save', exact: true }).click()
  await landed(page, () => expect(page.locator('.alert', { hasText: 'Saved.' })).toBeVisible())
}
