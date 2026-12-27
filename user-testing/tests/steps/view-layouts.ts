// Views drawn as a kanban board, a calendar or an editable grid instead of
// a table.
import { type Locator, type Page } from '@playwright/test'
import { Given, Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { createView } from '../../lib/admin/reports.ts'
import { create, openRecord } from '../../lib/records.ts'
import { isoDate, open } from '../../lib/ui/basics.ts'
import { shown } from '../../lib/ui/records.ts'

/** A kanban column by its heading. */
const column = (page: Page, heading: string): Locator =>
  page.locator('.kanban-column').filter({ has: page.locator('.kanban-heading', { hasText: new RegExp(`^\\s*${heading}\\b`) }) })

/** A card on the board by the name it shows. */
const kanbanCard = (page: Page, name: string): Locator => page.locator('.kanban-card').filter({ hasText: name })

Given('there is an open task {someone}', async ({ page, notes, model }, name: string) => {
  notes.keep(name, `Restock the shelves ${notes.rand.int(1000, 9999)}`)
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
  await expect(page.locator(kind === 'board' ? '.kanban' : '.calendar')).toBeVisible()
})

Then('the {someone} card is in the {string} column', async ({ page, notes }, name: string, heading: string) => {
  await expect(column(page, heading).locator('.kanban-card').filter({ hasText: notes.text(`{${name}}`) })).toBeVisible()
})

When('I drag the {someone} card to {string}', async ({ page, notes }, name: string, heading: string) => {
  const card = kanbanCard(page, notes.text(`{${name}}`))
  const saved = page.waitForResponse((r) => r.request().method() === 'PATCH' && r.url().includes('/api/records/'))
  // A pointer drags; a touch screen, which has no dragging, picks the
  // column from the card's own Move to list.
  if (await page.evaluate(() => navigator.maxTouchPoints > 0)) {
    await card.getByRole('combobox').selectOption({ label: heading })
  } else {
    await card.dragTo(column(page, heading))
  }
  expect((await saved).ok()).toBe(true)
})

Then('{someone} is saved with the status {string}', async ({ page, notes, model }, name: string, status: string) => {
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
