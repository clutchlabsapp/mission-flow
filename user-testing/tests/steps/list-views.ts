// The views on an object's list: which one it opens on, and the buttons
// beside the picker. Also the order of a record's related lists, which an
// admin sets in the object's layout.
import { type Locator, type Page } from '@playwright/test'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { createView } from '../../lib/admin/reports.ts'
import { logInAs } from '../../lib/session.ts'
import { escapeRegex, landed, open } from '../../lib/ui/basics.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'
import { said } from '../../lib/language.ts'

const picker = (page: Page) => page.locator('.view-picker')
const pin = (page: Page) => picker(page).locator('.view-pin')

When('I make a table view of {object} called {someone}', async ({ page, notes, model }, label: string, name: string) => {
  notes.keep(name, `${model.object(label).plural} ${name} ${notes.text('{n}')}-${notes.rand.int(1000, 9999)}`)
  await createView(page, { name: notes.text(`{${name}}`), object: model.object(label).apiName, columns: ['Subject', 'Status'] })
})

/** Opens a list as following a link to it would, without naming a view. */
async function openList(page: Page, apiName: string) {
  await open(page, `/o/${apiName}`)
  await expect(picker(page)).toBeVisible()
  await page.waitForLoadState('networkidle')
}

When(/^I open the (\p{Lu}[\w ]*) list( again)?$/u, async ({ page, model }, label: string) => {
  await openList(page, model.object(label).apiName)
  await checkA11y(page)
})

Then('Edit view and New view sit beside the view picker', async ({ page }) => {
  await expect(picker(page).getByRole('link', { name: 'Edit view' })).toBeVisible()
  await expect(picker(page).getByRole('link', { name: 'New view' })).toBeVisible()
  // On the same line as the picker itself, wherever the screen is wide
  // enough to hold them; a phone may wrap them below.
  const select = (await picker(page).locator('select').boundingBox())!
  const edit = (await picker(page).getByRole('link', { name: 'Edit view' }).boundingBox())!
  if ((page.viewportSize()?.width ?? 0) >= 720) {
    expect(Math.abs(edit.y + edit.height / 2 - (select.y + select.height / 2))).toBeLessThan(select.height / 2)
  }
  expect(edit.x + edit.width).toBeLessThanOrEqual((page.viewportSize()?.width ?? 0) + 1)
})

When('I choose the view {someone}', async ({ page, notes }, name: string) => {
  const loaded = page.waitForResponse((r) => r.url().includes('/run?') && r.ok())
  await picker(page).locator('select').selectOption({ label: notes.text(`{${name}}`) })
  await loaded
})

When(/^I (pin|unpin) the view$/, async ({ page }, which: string) => {
  const saved = page.waitForResponse((r) => r.url().endsWith('/pin') && r.ok())
  await pin(page).click()
  await saved
  await expect(pin(page)).toHaveAttribute('aria-pressed', which === 'pin' ? 'true' : 'false')
})

Then(/^the list shows the view \{(\w+)\}, (pinned|not pinned)$/, async ({ page, notes }, name: string, state: string) => {
  await expect(picker(page).locator('select option:checked')).toHaveText(notes.text(`{${name}}`))
  await expect(pin(page)).toHaveAttribute('aria-pressed', state === 'pinned' ? 'true' : 'false')
  await expect(pin(page)).toHaveAccessibleName(said(state === 'pinned' ? 'Unpin this view' : 'Pin this view, so this list opens on it', true))
})

When('I sign in again on a new browser as {word} {word}', async ({ page, notes, model }, the: string, who: string) => {
  // A new browser knows nothing of what this one remembered.
  await page.evaluate(() => localStorage.clear())
  await page.context().clearCookies()
  notes.signedIn = ''
  await logInAs({ page, notes, model }, `${the} ${who}`)
})

// Related lists

const listEditors = (page: Page) => page.locator('.related-list-editor')

/** What each related list in the layout builder is, in order: its label,
 *  or the child object it lists. */
async function editorNames(page: Page): Promise<string[]> {
  const names: string[] = []
  for (const editor of await listEditors(page).all()) {
    const label = (await editor.getByLabel('List label').inputValue()).trim()
    names.push(label || (await editor.locator('select').first().locator('option:checked').innerText()).trim())
  }
  return names
}

When('I open the layout of {object}', async ({ page, model }, label: string) => {
  await open(page, `/admin/objects/${model.object(label).apiName}/layout`)
  await expect(page.locator('.page-header').getByRole('button', { name: 'Save layout' })).toBeVisible()
  await expect(listEditors(page).first()).toBeVisible()
  await checkA11y(page)
})

Then("the first related list can't move up, and the last can't move down", async ({ page }) => {
  const names = await editorNames(page)
  expect(names.length).toBeGreaterThan(1)
  await expect(listEditors(page).first().getByRole('button', { name: /related list up$/ })).toBeDisabled()
  await expect(listEditors(page).first().getByRole('button', { name: /related list down$/ })).toBeEnabled()
  await expect(listEditors(page).last().getByRole('button', { name: /related list down$/ })).toBeDisabled()
  await expect(listEditors(page).last().getByRole('button', { name: /related list up$/ })).toBeEnabled()
})

When('I move the {string} related list above {string}', async ({ page }, moving: string, other: string) => {
  let names = await editorNames(page)
  expect(names).toContain(moving)
  expect(names).toContain(other)
  while (names.indexOf(moving) > names.indexOf(other)) {
    await page.getByRole('button', { name: `Move the ${moving} related list up`, exact: true }).click()
    const before = names
    await expect.poll(() => editorNames(page)).not.toEqual(before)
    names = await editorNames(page)
  }
  expect(names.indexOf(moving)).toBeLessThan(names.indexOf(other))
})

When('I save the layout', async ({ page }) => {
  await page.locator('.page-header').getByRole('button', { name: 'Save layout' }).click()
  await landed(page, () => expect(page.locator('.alert-primary', { hasText: /saved/i })).toBeVisible())
})

/** A related list's heading on a record's page, such as "Shifts (3)". */
const relatedTitle = (page: Page, label: string): Locator =>
  page.locator('.section-title', { hasText: new RegExp(`^\\s*${escapeRegex(label)} \\(\\d+\\)`) })

Then('its related lists show {string} before {string}', async ({ page }, first: string, second: string) => {
  await expect(relatedTitle(page, first)).toBeVisible()
  await expect(relatedTitle(page, second)).toBeVisible()
  const a = (await relatedTitle(page, first).boundingBox())!
  const b = (await relatedTitle(page, second).boundingBox())!
  expect(a.y).toBeLessThan(b.y)
})
