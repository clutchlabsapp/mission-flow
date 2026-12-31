// Views drawn as a kanban board, a calendar or an editable grid instead of
// a table.
import { type Locator, type Page, type Response } from '@playwright/test'
import { Given, Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { createView } from '../../lib/admin/reports.ts'
import { create, openRecord } from '../../lib/records.ts'
import { isoDate, open } from '../../lib/ui/basics.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'
import { shown } from '../../lib/ui/records.ts'

/** A kanban column by its heading. */
const column = (page: Page, heading: string): Locator =>
  page.locator('.kanban-column').filter({ has: page.locator('.kanban-heading', { hasText: new RegExp(`^\\s*${heading}\\b`) }) })

/** A card on the board by the name it shows. */
const kanbanCard = (page: Page, name: string): Locator => page.locator('.kanban-card').filter({ hasText: name })

Given('there is an open task {someone}', async ({ page, notes, model }, name: string) => {
  notes.keep(name, `Restock the shelves ${notes.text('{n}')}-${notes.rand.int(1000, 9999)}`)
  await create({ page, notes, model }, 'Task', { Subject: notes.text(`{${name}}`), Status: 'Open' })
})

When('I make a kanban view of {object} with columns from {string}, shared with {string}', async ({ page, notes, model }, label: string, field: string, profile: string) => {
  const object = model.object(label)
  const name = `${object.plural} by ${field} ${notes.rand.int(1000, 9999)}`
  notes.keep('board', name)
  const columns = label === 'Task' ? ['Subject', 'Priority'] : ['Site name', 'Address']
  await createView(page, { name, object: object.apiName, columns, layout: { as: 'Kanban board', field }, sharedWith: [profile] })
})

When('I open that {word}', async ({ page, notes }, kind: string) => {
  await open(page, '/views')
  await page.getByRole('main').getByRole('link', { name: notes.text('{board}'), exact: true }).click()
  await expect(page.locator({ board: '.kanban', calendar: '.calendar', grid: '.view-grid' }[kind]!)).toBeVisible()
  await page.waitForLoadState('networkidle')
  await checkA11y(page)
})

Then('the {someone} card is in the {string} column', async ({ page, notes }, name: string, heading: string) => {
  await expect(column(page, heading).locator('.kanban-card').filter({ hasText: notes.text(`{${name}}`) })).toBeVisible()
})

When('I drag the {someone} card to {string}', ({ page, notes }, name: string, heading: string) =>
  dragCard(page, notes.text(`{${name}}`), heading, (r) => r.request().method() === 'PATCH' && r.url().includes('/api/records/')))

When('I drag the card {string} to {string}', ({ page }, name: string, heading: string) =>
  dragCard(page, name, heading, (r) => r.request().method() === 'POST' && r.url().includes('/api/plugin-screens/')))

Then('the card {string} is in the {string} column', async ({ page }, name: string, heading: string) => {
  await expect(column(page, heading).locator('.kanban-card').filter({ hasText: name })).toBeVisible()
})

/** Moves a card, and waits for what saves it. */
async function dragCard(page: Page, name: string, heading: string, saves: (r: Response) => boolean) {
  const card = kanbanCard(page, name)
  const saved = page.waitForResponse(saves)
  // A pointer drags; a touch screen, which has no dragging, picks the
  // column from the card's own Move to list.
  if (await page.evaluate(() => navigator.maxTouchPoints > 0)) {
    await card.getByRole('combobox').selectOption({ label: heading })
  } else {
    await card.dragTo(column(page, heading))
  }
  expect((await saved).ok()).toBe(true)
}

Then('{someone} is saved with the status {string}', async ({ page, notes, model }, name: string, status: string) => {
  // The page asks before leaving changes that weren't saved.
  page.once('dialog', (d) => d.accept())
  await openRecord({ page, notes, model }, 'Task', notes.text(`{${name}}`))
  expect(await shown(page, 'Status')).toBe(status)
})

Then('the board shows the sites, and none of them can be moved', async ({ page }) => {
  await expect(page.locator('.kanban-card').first()).toBeVisible()
  await expect(page.locator('.kanban-card[draggable="true"]')).toHaveCount(0)
  await expect(page.locator('.kanban-card select')).toHaveCount(0)
})

// Calendars

Given('there is a shift {someone} at the main pantry {int} days from now', async ({ page, notes, model }, name: string, days: number) => {
  notes.keep(name, `Holiday sorting ${notes.rand.int(1000, 9999)}`)
  const day = isoDate(new Date(Date.now() + days * 86_400_000))
  notes.keep(`${name}Day`, day)
  await create({ page, notes, model }, 'Shift', {
    Shift: notes.text(`{${name}}`), Site: { find: 'Main pantry' }, 'Shift date': day, Role: 'Sorting', 'Slots needed': '3',
  })
})

When('I make a calendar view of {object} on {string}', async ({ page, notes, model }, label: string, field: string) => {
  const object = model.object(label)
  const name = `${object.plural} calendar ${notes.rand.int(1000, 9999)}`
  notes.keep('board', name)
  await createView(page, { name, object: object.apiName, columns: ['Shift', 'Role'], layout: { as: 'Calendar', field } })
})

When('I show the month of {someone}', async ({ page, notes }, name: string) => {
  await page.locator('.calendar-toolbar').getByRole('button', { name: 'Month' }).click()
  const [year, month] = notes.text(`{${name}Day}`).split('-').map(Number)
  const [nowYear, nowMonth] = isoDate(new Date()).split('-').map(Number)
  for (let i = 0; i < (year - nowYear) * 12 + month - nowMonth; i++) {
    await page.locator('.calendar-toolbar').getByRole('button', { name: 'Next' }).click()
  }
})

Then('{someone} is on its day', async ({ page, notes }, name: string) => {
  const day = page.locator(`.calendar-cell[data-day="${notes.text(`{${name}Day}`)}"]`)
  await expect(day.getByRole('link', { name: notes.text(`{${name}}`) })).toBeVisible()
})

When('I open the day of {someone}', async ({ page, notes }, name: string) => {
  await page.locator(`.calendar-cell[data-day="${notes.text(`{${name}Day}`)}"] .calendar-date`).click()
})

Then('the day shows {someone} all day', async ({ page, notes }, name: string) => {
  const day = page.locator(`.calendar-all-day[data-day="${notes.text(`{${name}Day}`)}"]`)
  await expect(page.locator('.calendar-all-day')).toHaveCount(1)
  await expect(day.getByRole('link', { name: notes.text(`{${name}}`) })).toBeVisible()
})

Then('this week does not show {someone}', async ({ page, notes }, name: string) => {
  await page.locator('.calendar-toolbar').getByRole('button', { name: 'Week' }).click()
  await expect(page.locator('.calendar-all-day')).toHaveCount(7)
  await expect(page.locator('.calendar').getByRole('link', { name: notes.text(`{${name}}`) })).toHaveCount(0)
})

// Editable grids

/** A grid row by the name its first box holds or its first cell shows. */
const gridRow = (page: Page, id: string): Locator => page.locator(`.view-grid-table tr[data-record="${id}"]`)

When('I make an editable grid of this run\'s tasks', async ({ page, notes, model }) => {
  const name = `Tasks to edit ${notes.rand.int(1000, 9999)}`
  notes.keep('board', name)
  await createView(page, {
    name, object: 'task', columns: ['Subject', 'Status'], layout: { as: 'Editable grid' },
    filters: [{ field: 'Subject', op: 'contains', value: notes.text('{n}') }],
  })
})

When('in the grid I set {someone}\'s {string} to {string}', async ({ page, notes, model }, name: string, field: string, value: string) => {
  const id = notes.idOf('Task', notes.text(`{${name}}`))!
  const cell = gridRow(page, id).locator('.grid-cell').nth(field === 'Subject' ? 0 : 1)
  const input = cell.locator('input, select').first()
  if (await input.evaluate((el) => el.tagName === 'SELECT')) await (input as Locator).selectOption({ label: value })
  else await input.fill(value)
})

When('I save all the changes', async ({ page }) => {
  // A changed row saves with PATCH; a row added with New is created with POST.
  const done = page.waitForResponse((r) => ['PATCH', 'POST'].includes(r.request().method()) && r.url().includes('/api/records/'))
  await page.locator('.view-grid-bar').getByRole('button', { name: 'Save all changes' }).click()
  await done
  await expect(page.locator('.view-grid-bar').getByRole('button', { name: /Saving/ })).toHaveCount(0)
})

Then('{someone}\'s row is highlighted as not saved', async ({ page, notes }, name: string) => {
  const id = notes.idOf('Task', notes.text(`{${name}}`))!
  await expect(gridRow(page, id)).toHaveClass(/grid-row-failed/)
  await expect(page.locator('.view-grid-bar .alert-danger')).toBeVisible()
})

Then('{someone}\'s row is saved', async ({ page, notes }, name: string) => {
  const id = notes.idOf('Task', notes.text(`{${name}}`))!
  await expect(gridRow(page, id)).not.toHaveClass(/grid-row-failed|grid-row-changed/)
  await expect(gridRow(page, id).locator('.grid-saved')).toBeVisible()
})

// The same layouts on a plugin's screen

Then('the calendar shows {string} today', async ({ page }, name: string) => {
  const today = page.locator(`.calendar [data-day="${isoDate(new Date())}"]`)
  await expect(today.getByRole('link', { name })).toBeVisible()
})

/** A grid row by the name in its first cell. */
const namedRow = (page: Page, name: string) => page.locator('.view-grid-table tbody tr[data-record]').filter({ hasText: name })

When('in the grid I set the {string} of {string} to {string}', async ({ page }, field: string, name: string, value: string) => {
  const at = (await page.locator('.view-grid-table thead th').allInnerTexts()).findIndex((h) => h.trim().toLowerCase() === field.toLowerCase())
  const box = namedRow(page, name).locator('td').nth(at).locator('input, select').first()
  if (await box.evaluate((el) => el.tagName === 'SELECT')) await box.selectOption({ label: value })
  else await box.fill(value)
})

When('I save all the changes on the screen', async ({ page }) => {
  const done = page.waitForResponse((r) => r.request().method() === 'POST' && r.url().includes('/api/plugin-screens/'))
  await page.locator('.view-grid-bar').getByRole('button', { name: 'Save all changes' }).click()
  await done
})

Then('the grid row {string} is highlighted with {string}', async ({ page }, name: string, why: string) => {
  await expect(namedRow(page, name)).toHaveClass(/grid-row-failed/)
  await expect(page.locator('.grid-row-error', { hasText: why })).toBeVisible()
})

Then('the grid row {string} is saved', async ({ page }, name: string) => {
  await expect(namedRow(page, name).locator('.grid-saved')).toBeVisible()
  await expect(namedRow(page, name)).not.toHaveClass(/grid-row-failed|grid-row-changed/)
})

// New rows in an editable grid

Given('there are {int} open tasks', async ({ page, notes, model }, count: number) => {
  for (let i = 1; i <= count; i++) {
    await create({ page, notes, model }, 'Task', { Subject: `Restock the shelves ${notes.text('{n}')}-${i}`, Status: 'Open' })
  }
})

/** The bar of buttons above the grid, and the one below it on a long grid. */
const topBar = (page: Page) => page.locator('.view-grid-bar')
const bottomBar = (page: Page) => page.locator('.view-grid .save-bar')
const newButton = (bar: Locator) => bar.getByRole('button', { name: /^New\b/ })

Then(/^the grid has New beside Save all at the top( only| and the bottom)$/, async ({ page }, where: string) => {
  for (const bar of where === ' only' ? [topBar(page)] : [topBar(page), bottomBar(page)]) {
    await expect(newButton(bar)).toBeVisible()
    await expect(bar.getByRole('button', { name: 'Save all changes' })).toBeVisible()
    const add = (await newButton(bar).boundingBox())!
    const save = (await bar.getByRole('button', { name: 'Save all changes' }).boundingBox())!
    // Side by side: on the same line, and close together.
    expect(Math.abs(add.y - save.y)).toBeLessThan(save.height / 2)
    expect(save.x - (add.x + add.width)).toBeLessThan(40)
  }
  if (where === ' only') await expect(bottomBar(page)).toHaveCount(0)
})

Then('New looks different from Save all', async ({ page }) => {
  const look = (button: Locator) => button.evaluate((el) => {
    const style = getComputedStyle(el)
    return `${style.backgroundColor} ${style.color}`
  })
  expect(await look(newButton(topBar(page)))).not.toBe(await look(topBar(page).getByRole('button', { name: 'Save all changes' })))
})

When(/^I click New at the (top|bottom) of the grid$/, async ({ page }, where: string) => {
  await newButton(where === 'top' ? topBar(page) : bottomBar(page)).click()
})

const gridRows = (page: Page) => page.locator('.view-grid-table tbody tr[data-record]')

Then(/^the grid's (first|last) row is new and empty$/, async ({ page }, which: string) => {
  const row = which === 'first' ? gridRows(page).first() : gridRows(page).last()
  await expect(row).toHaveClass(/grid-row-new/)
  await expect(row.locator('input').first()).toHaveValue('')
  await expect(row.getByRole('button', { name: 'Save the new row' })).toBeDisabled()
})

When('in the new row I set {string} to a task {someone} and {string} to {string}', async ({ page, notes }, field: string, name: string, other: string, value: string) => {
  notes.keep(name, `Count the cans ${notes.text('{n}')}-${notes.rand.int(1000, 9999)}`)
  const row = page.locator('.view-grid-table tr.grid-row-new').first()
  const at = async (label: string) => (await page.locator('.view-grid-table thead th').allInnerTexts()).findIndex((h) => h.trim().toLowerCase() === label.toLowerCase())
  await row.locator('td').nth(await at(field)).locator('input').fill(notes.text(`{${name}}`))
  await row.locator('td').nth(await at(other)).locator('select').selectOption({ label: value })
  await expect(row).toHaveClass(/grid-row-changed/)
})

Then('the new row is saved as {someone}', async ({ page, notes }, name: string) => {
  const subject = notes.text(`{${name}}`)
  // The row that says Saved, holding the words typed into it.
  const row = gridRows(page).filter({ has: page.locator('.grid-saved') })
  await expect(row).toHaveCount(1)
  await expect(row.locator('input').first()).toHaveValue(subject)
  await expect(row).not.toHaveClass(/grid-row-new|grid-row-changed|grid-row-failed/)
  const id = await row.getAttribute('data-record')
  expect(id).toMatch(/^[0-9A-F-]{36}$/i)
  notes.remember('Task', subject, id!)
})
