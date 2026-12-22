// Dashboards: the list of them, and the tiles on one. A tile draws a figure
// from a view, run as whoever is looking, so a test can compare a tile's
// figure with the same figure read from the view itself.
import { type Locator, type Page, expect } from '@playwright/test'
import { escapeRegex, open } from './basics.ts'
import { checkA11y } from './accessibility.ts'
import { amount } from './views.ts'

/** Opens the list of dashboards. */
export async function openDashboards(page: Page) {
  await open(page, '/dashboards')
  await expect(page.locator('h1')).toHaveText('Dashboards')
}

/** The rows of the dashboards list: only the list links to a dashboard, so
 *  these rows are the dashboards this person can see. A dashboard missing
 *  here is one they may not open. */
export function dashboardRows(page: Page): Locator {
  return page.locator('table tbody tr').filter({ has: page.locator('a[href^="/dashboards/"]') })
}

/** The dashboards the signed-in person can see, as their names. Opens the
 *  list first, so a test can ask the question straight after signing in. */
export async function dashboardNames(page: Page): Promise<string[]> {
  await openDashboards(page)
  const rows = dashboardRows(page)
  await expect(rows.first(), 'the dashboards list').toHaveCount(1)
  const names: string[] = []
  for (let i = 0; i < (await rows.count()); i++) {
    names.push(((await rows.nth(i).locator('a').textContent()) ?? '').trim())
  }
  return names
}

/** Opens one dashboard by name from the list and leaves it on screen, with
 *  its tiles filled in. The page draws the tiles first and their results a
 *  moment later, all at once; until then a figure tile shows 0 and no tile
 *  shows its error. A tile gets its "Open view" link, or its error, only
 *  with its result, so the first of those on screen means every tile has
 *  its result. */
export async function openDashboard(page: Page, name: string) {
  await openDashboards(page)
  await page.getByRole('link', { name, exact: true }).first().click()
  await expect(page.locator('h1')).toHaveText(name)
  const filled = page.locator('.card.tile').filter({ has: page.locator('.alert-danger, a[href^="/views/"]') })
  await expect(filled.first(), `the results on the ${name} dashboard`).toBeVisible()
  await checkA11y(page)
}

/** The tiles of the dashboard on screen, by the title written on them. */
export async function tileTitles(page: Page): Promise<string[]> {
  const tiles = page.locator('.card.tile')
  await expect(tiles.first(), 'the tiles of the dashboard').toHaveCount(1)
  const titles: string[] = []
  for (let i = 0; i < (await tiles.count()); i++) {
    titles.push(((await tiles.nth(i).locator('.tile-header > strong').textContent()) ?? '').trim())
  }
  return titles
}

/** One tile, found by its title. */
export function tile(page: Page, title: string): Locator {
  return page
    .locator('.card.tile')
    .filter({ has: page.locator('.tile-header > strong', { hasText: new RegExp(`^\\s*${escapeRegex(title)}\\s*$`) }) })
}

/** What a tile says it measures: `records` for a count, otherwise
 *  `<function> of <label>`, such as `sum of amount`. A tile that cannot
 *  reach its view has no such line. */
export async function tileMeasure(page: Page, title: string): Promise<string> {
  const line = tile(page, title).locator('.tile-measure, .tile-metric + .muted').first()
  await expect(line, `what the ${escapeRegex(title)} tile measures`).toBeVisible()
  return (await line.innerText()).trim()
}

/** The number a big-number tile shows. Fails, naming the tile's own
 *  complaint, if the tile shows an error instead of a figure. */
export async function tileFigure(page: Page, title: string): Promise<number> {
  const card = tile(page, title)
  await expect(card, `the ${escapeRegex(title)} tile`).toHaveCount(1)
  const complaint = card.locator('.alert-danger').first()
  if (await complaint.count()) {
    throw new Error(`the ${title} tile said: ${await complaint.innerText()}`)
  }
  const number = card.locator('.tile-metric').first()
  await expect(number, `the figure on the ${escapeRegex(title)} tile`).toBeVisible()
  return amount(await number.innerText())
}

/** The message a tile shows in place of its figure, such as a view it
 *  may not run. Empty when the tile drew its figure. */
export async function tileComplaint(page: Page, title: string): Promise<string> {
  const complaint = tile(page, title).locator('.alert-danger').first()
  return (await complaint.count()) ? (await complaint.innerText()).trim() : ''
}

/** A tile's words when its view matched nothing to draw. */
export async function tileNotice(page: Page, title: string, notice: string | RegExp) {
  await expect(tile(page, title).locator('.empty').filter({ hasText: notice }).first()).toBeVisible()
}
