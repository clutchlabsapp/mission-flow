// Views and dashboards, read the way staff read them.
import type { Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { says } from '../../lib/language.ts'
import type { Groups, Notes } from '../../lib/notes.ts'
import { dashboardNames, openDashboard, tile, tileComplaint, tileFigure, tileMeasure, tileTitles } from '../../lib/ui/dashboards.ts'
import { cell, figure, group, groupCount, groupSum, openView, viewTotal } from '../../lib/ui/views.ts'

async function groupsOf(page: Page): Promise<Groups> {
  const groups = new Map<string, { count: number; sum: number }>()
  for (const heading of await page.locator('.view-group-header > strong').allInnerTexts()) {
    groups.set(heading.trim(), { count: await groupCount(page, heading.trim()), sum: await groupSum(page, heading.trim()) ?? 0 })
  }
  return { total: await viewTotal(page), groups }
}

/** Opens a view, and keeps what it held the first time. Scenarios share a
 *  database, so what one adds is told by the difference. */
async function read(page: Page, notes: Notes, name: string): Promise<Groups> {
  await openView(page, notes.text(name))
  const now = await groupsOf(page)
  if (!notes.views.has(name)) notes.views.set(name, now)
  return now
}

When('I open the {string} view', async ({ page, notes }, name: string) => { await read(page, notes, name) })

Then('the view lists {string}', async ({ page, notes }, text: string) => {
  await expect(page.locator('tbody tr', { hasText: notes.text(text) }).first()).toBeVisible()
})

Then('the view starts with {string}', async ({ page, notes }, text: string) => {
  await expect(page.locator('tbody tr').first()).toContainText(notes.text(text))
})

Then('the view lists only {string}', async ({ page, notes }, text: string) => {
  await expect(page.locator('tbody tr', { hasText: notes.text(text) })).toHaveCount(1)
  expect(await viewTotal(page)).toBe(1)
})

Then("the view doesn't list {string}", async ({ page, notes }, text: string) => {
  await expect(page.locator('tbody tr', { hasText: notes.text(text) })).toHaveCount(0)
})

Then('the view lists every one of these:', async ({ page, notes }, table: DataTable) => {
  for (const [text] of table.raw()) await expect(page.locator('tbody tr', { hasText: notes.text(text) }).first()).toBeVisible()
})

Then('the view lists none of these:', async ({ page, notes }, table: DataTable) => {
  for (const [text] of table.raw()) await expect(page.locator('tbody tr', { hasText: notes.text(text) })).toHaveCount(0)
})

Then('the view lists {string} under {string}', async ({ page, notes }, text: string, heading: string) => {
  await expect(group(page, notes.text(heading)).getByText(notes.text(text)).first()).toBeVisible()
})

Then('the view shows for {string}:', async ({ page, notes }, row: string, table: DataTable) => {
  for (const [column, value] of Object.entries(notes.values(table))) {
    expect(figure(await cell(page, notes.text(row), column)), column).toBeCloseTo(Number(value), 2)
  }
})

/** The table has Group and Records columns, and Total when the view adds
 *  something up. A group not on screen holds nothing. Everything is all
 *  the view's records. */
Then('the {string} view has changed since I first opened it:', async ({ page, notes }, name: string, table: DataTable) => {
  const before = notes.views.get(name)
  expect(before, `the scenario opened "${name}" earlier`).toBeTruthy()
  const now = await read(page, notes, name)
  const held = (from: Groups, heading: string) => from.groups.get(heading) ?? { count: 0, sum: 0 }
  for (const row of notes.rows(table)) {
    if (row.Group === 'Everything') {
      expect(now.total - before!.total, 'records in all').toBe(Number(row.Records))
      continue
    }
    expect(held(now, row.Group).count - held(before!, row.Group).count, `${row.Group} records`).toBe(Number(row.Records))
    if (row.Total) expect(held(now, row.Group).sum - held(before!, row.Group).sum, `${row.Group} total`).toBeCloseTo(Number(row.Total), 2)
  }
})

// ---------- dashboards ----------

Then('I am offered only the {string} and {string} dashboards', async ({ page }, one: string, other: string) => {
  expect((await dashboardNames(page)).sort()).toEqual([one, other].sort())
})

When('I open the {string} dashboard', ({ page, notes }, name: string) => openDashboard(page, notes.text(name)))

Then('its tiles are {string}', async ({ page }, titles: string) => { expect(await tileTitles(page)).toEqual(titles.split(', ')) })

Then('the {string} tile counts at least {int}', async ({ page }, title: string, least: number) => {
  expect(await tileFigure(page, title)).toBeGreaterThanOrEqual(least)
})

/** Leaves the dashboard open again, for the next check. */
Then('the {string} tile on the {string} dashboard counts what the {string} view does', async ({ page, notes }, title: string, dashboard: string, view: string) => {
  await openView(page, notes.text(view))
  const total = await viewTotal(page)
  await openDashboard(page, notes.text(dashboard))
  expect(await tileFigure(page, title)).toBe(total)
})

Then('the {string} tile measures {string}', async ({ page }, title: string, measure: string) => {
  expect(await tileComplaint(page, title)).toBe('')
  const text = await tileMeasure(page, title)
  expect(says(text, measure), `it says "${text}"`).toBe(true)
})

Then('the {string} tile is a chart, with no figure of its own', async ({ page }, title: string) => {
  await expect(tile(page, title)).toHaveCount(1)
  await expect(tile(page, title).locator('.tile-metric')).toHaveCount(0)
})

Then('the {string} tile says {string}', async ({ page }, title: string, words: string) => {
  await expect(tile(page, title).locator('.alert-danger').first()).toHaveText(words)
})
