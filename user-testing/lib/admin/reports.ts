// Views and Dashboards, built the way an admin builds them: pick the
// columns, filters, groupings and totals, then share with profiles.
import { type Locator, type Page, expect } from '@playwright/test'
import { box, card, escapeRegex, landed, open } from '../ui/basics.ts'
import type { DashboardSpec, ViewSpec } from '../spec.ts'
import { worded } from '../language.ts'

async function shareWith(page: Page, scope: Locator, profiles: string[] | undefined) {
  if (!profiles?.length) return
  await box(scope, 'Who can see it').selectOption('profiles')
  const list = scope.locator('.field', { has: page.locator('xpath=./label').filter({ hasText: /^\s*Profiles\s*$/ }) })
  for (const profile of profiles) {
    await list.locator('label', { hasText: new RegExp(`^\\s*${escapeRegex(profile)}\\s*$`) }).locator('input').check()
  }
}

/** Picks an option in a list by the words it shows. */
async function choose(select: Locator, label: string) {
  await select.selectOption({ label })
}

export async function createView(page: Page, view: ViewSpec): Promise<string> {
  await open(page, `/views/new?object=${view.object}`)
  await expect(page.locator('#view-source')).toBeVisible()
  await page.locator('#view-source').selectOption(view.object)
  await box(page, 'View name').fill(view.name)
  await shareWith(page, page.locator('.card').first(), view.sharedWith)

  const columns = card(page, 'Columns')
  for (const token of await columns.locator(`.field-token button${worded('title', 'Remove')}`).all().then((all) => all.reverse())) {
    await token.click()
  }
  for (const column of view.columns) {
    const search = columns.locator('input[type=search]')
    await search.fill(column)
    await columns.locator('.lookup-results > div', { hasText: new RegExp(`^\\s*${escapeRegex(column)}\\s*$`) }).first().click()
  }
  await columns.locator('input[type=search]').blur()

  if (view.layout) {
    const layout = card(page, 'Layout')
    await choose(box(layout, 'Show records as'), view.layout.as)
    if (view.layout.field) await choose(layout.locator('#view-layout-field'), view.layout.field)
    if (view.layout.end) await choose(box(layout, 'End field'), view.layout.end)
  }

  const filters = card(page, 'Filters')
  for (const [i, filter] of (view.filters ?? []).entries()) {
    await filters.getByRole('button', { name: 'Add filter' }).click()
    const row = filters.locator('.toolbar').nth(i)
    await choose(row.locator('select').nth(0), filter.field)
    await choose(row.locator('select').nth(1), filter.op)
    if (filter.value !== undefined) {
      // Picked from the list for a field with choices, such as a picklist,
      // and typed for any other.
      const value = row.locator('input').or(row.locator('select').nth(2))
      await value.waitFor()
      if (await value.evaluate((el) => el.tagName === 'SELECT')) await value.selectOption(filter.value)
      else await value.fill(filter.value)
    }
  }

  const summarize = card(page, 'Summarize')
  for (const [i, field] of (view.groupBy ?? []).entries()) {
    await summarize.getByRole('button', { name: 'Add grouping' }).click()
    await choose(summarize.locator('.toolbar').nth(i).locator('select'), field)
  }
  for (const [i, total] of (view.totals ?? []).entries()) {
    await summarize.getByRole('button', { name: 'Add total' }).click()
    const row = summarize.locator('.toolbar').nth((view.groupBy?.length ?? 0) + i)
    await row.locator('select').nth(0).selectOption(total.fn)
    await choose(row.locator('select').nth(1), total.field)
  }

  if (view.sort) {
    const sorts = card(page, 'Sort')
    await sorts.getByRole('button', { name: 'Add sort' }).click()
    const row = sorts.locator('.toolbar').first()
    await choose(row.locator('select').nth(0), view.sort.field)
    await row.locator('select').nth(1).selectOption(view.sort.direction)
  }

  await page.locator('.page-header').getByRole('button', { name: 'Save', exact: true }).click()
  await landed(page, () => page.waitForURL(/\/views\/[0-9A-Fa-f-]{36}$/))
  await expect(page.getByRole('heading', { level: 1, name: view.name })).toBeVisible()
  return page.url().split('/').pop()!
}

export async function createDashboard(page: Page, dashboard: DashboardSpec) {
  await open(page, '/dashboards/new')
  await box(page, 'Dashboard name').fill(dashboard.name)
  await shareWith(page, page.locator('.card').first(), dashboard.sharedWith)
  for (const tile of dashboard.tiles) {
    await page.getByRole('button', { name: 'Add tile' }).click()
    const block = page.locator('.tile-editor').last()
    await choose(box(block, 'View'), tile.view)
    await choose(box(block, 'Draw it as'), tile.drawAs)
    if (tile.figure) await box(block, 'Figure').selectOption(tile.figure)
    if (tile.title) await box(block, 'Title').fill(tile.title)
  }
  await page.locator('.page-header').getByRole('button', { name: 'Save', exact: true }).click()
  await landed(page, () => page.waitForURL(/\/dashboards\/[0-9A-Fa-f-]{36}$/))
}
