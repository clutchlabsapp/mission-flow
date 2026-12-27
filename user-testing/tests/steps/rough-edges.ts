// Rough edges smoothed over: help bubbles on a phone, Copy without https,
// asking before turning someone off, Save at the foot of every editor, the
// first group's wording, My account on a phone, the unsaved bar in Setup ›
// Objects, Loading on a slow list, and a sign-in code box a password manager
// can fill.
import { type Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { Given, Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import type { Model } from '../../lib/models.ts'
import { createUser } from '../../lib/admin/people.ts'
import { box, landed, open, settled } from '../../lib/ui/basics.ts'

/** Where the menu is a drawer behind ☰, as on a phone. */
const narrow = (page: Page) => (page.viewportSize()?.width ?? 1280) <= 860

/** A tap on a touch screen, a click elsewhere. */
async function tapOn(page: Page, x: number, y: number) {
  const touch = await page.evaluate(() => navigator.maxTouchPoints > 0)
  if (touch) await page.touchscreen.tap(x, y)
  else await page.mouse.click(x, y)
}

// Help bubbles

When('I open the help for views on the {object} list', async ({ page, model }, label: string) => {
  await open(page, `/o/${model.object(label).apiName}`)
  const help = page.getByRole('button', { name: 'Help for views' })
  const at = (await help.boundingBox())!
  await tapOn(page, at.x + at.width / 2, at.y + at.height / 2)
  await expect(page.getByRole('tooltip')).toBeVisible()
})

When("I tap the page's heading", async ({ page }) => {
  const at = (await page.getByRole('heading', { level: 1 }).first().boundingBox())!
  await tapOn(page, at.x + 4, at.y + at.height / 2)
})

Then('no help bubble is open', async ({ page }) => {
  await expect(page.getByRole('tooltip')).toHaveCount(0)
})

// Copy

When('I start a new Office 365 email account on a page without clipboard access', async ({ page }) => {
  // As a page served over plain http, where browsers withhold the clipboard.
  await page.addInitScript(() => Object.defineProperty(window, 'isSecureContext', { value: false }))
  await page.context().grantPermissions(['clipboard-read', 'clipboard-write'])
  await open(page, '/admin/email')
  await page.getByRole('button', { name: 'New Account' }).click()
  await box(page, 'Provider').selectOption({ label: 'Office 365' })
})

When('I copy the redirect address', async ({ page }) => {
  // Something else on the clipboard first, so the check below proves a copy.
  await page.evaluate(() => navigator.clipboard.writeText('nothing copied yet'))
  await page.locator('.redirect-row').getByRole('button', { name: 'Copy' }).click()
})

Then('the screen says it copied the redirect address, and the clipboard holds it', async ({ page }) => {
  await expect(page.locator('.alert-success', { hasText: 'Copied the redirect address.' })).toBeVisible()
  const address = await page.locator('.redirect-row input').inputValue()
  expect(address).toMatch(/^https?:\/\//)
  await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toBe(address)
})

// Turning someone off

Given('there is a user {someone}', async ({ page, notes, model }, someone: string) => {
  notes.newPerson(someone)
  const person = notes.person(someone)
  const profile = model.spec.users[0].profile
  await createUser(page, { role: 'Temporary', name: person.full, email: person.email, profile }, 'Turn-me-off-1!')
})

const activeBox = (page: Page, name: string) => page.getByRole('checkbox', { name: `${name} is active` })

When('I untick Active for {someone} and {word}', async ({ page, notes }, someone: string, answer: string) => {
  const name = notes.person(someone).full
  await open(page, '/admin/users')
  const asked: string[] = []
  page.once('dialog', async (dialog) => {
    asked.push(dialog.message())
    if (answer === 'confirm') await dialog.accept()
    else await dialog.dismiss()
  })
  const saved = answer === 'confirm' ? page.waitForResponse((r) => r.request().method() === 'PATCH' && r.url().includes('/admin/users/')) : null
  await activeBox(page, name).click()
  await saved
  await page.waitForLoadState('networkidle')
  expect(asked, 'it asked before turning them off').toHaveLength(1)
})

Then('{someone} is still active', async ({ page, notes }, someone: string) => {
  await open(page, '/admin/users')
  await expect(activeBox(page, notes.person(someone).full)).toBeChecked()
})

Then('{someone} is turned off', async ({ page, notes }, someone: string) => {
  await open(page, '/admin/users')
  await expect(activeBox(page, notes.person(someone).full)).not.toBeChecked()
})

// Save at the top and the bottom

const household = (model: Model) => model.object('Household').apiName

/** Each editor, opened ready to edit. */
const editors: Record<string, (page: Page, model: Model) => Promise<void>> = {
  Profiles: async (page) => {
    await open(page, '/admin/profiles')
    await page.getByRole('button', { name: 'Edit permissions' }).first().click()
    await expect(page.locator('#profile-editor')).toBeVisible()
  },
  Objects: (page, model) => open(page, `/admin/objects/${household(model)}`),
  Layouts: (page, model) => open(page, `/admin/objects/${household(model)}/layout`),
  Views: (page, model) => open(page, `/views/new?object=${household(model)}`),
  Dashboards: (page) => open(page, '/dashboards/new'),
  Forms: (page) => open(page, '/admin/forms/new'),
  'Home pages': (page) => open(page, '/admin/home-pages/new'),
  Sidebars: (page) => open(page, '/admin/sidebars/new'),
  Groups: async (page) => {
    await open(page, '/admin/groups')
    await page.getByRole('button', { name: 'New group' }).click()
    await expect(page.locator('#group-editor')).toBeVisible()
  },
  Branding: (page) => open(page, '/admin/branding'),
  Languages: (page) => open(page, '/admin/languages'),
  // Without a language picked there is nothing to translate, so no Save.
  Translations: (page) => open(page, '/admin/translations/es'),
  'Record edit': (page, model) => open(page, `/o/${household(model)}/new`),
}

Then('each of these editors has its Save button at the top and at the bottom:', async ({ page, model }, table: DataTable) => {
  for (const [name] of table.raw()) {
    const reach = editors[name]
    expect(reach, `a way to open the ${name} editor`).toBeTruthy()
    await reach(page, model)
    const top = page.locator('.page-header .btn-primary').last()
    const bottom = page.locator('.save-bar .btn-primary')
    await expect(bottom, `${name} has Save at the bottom`).toHaveCount(1)
    await expect(bottom).toHaveText((await top.innerText()).trim())
    const [above, below] = [(await top.boundingBox())!, (await bottom.boundingBox())!]
    expect(below.y, `${name}'s bottom Save comes after the top one`).toBeGreaterThan(above.y + above.height)
  }
})

When("I save a profile with the Save button at its foot", async ({ page }) => {
  await editors.Profiles(page, undefined as unknown as Model)
  const bottom = page.locator('.save-bar .btn-primary')
  await bottom.scrollIntoViewIfNeeded()
  await bottom.click()
})

Then('the foot of the profile says it saved', async ({ page }) => {
  await landed(page, () => expect(page.locator('.save-bar-done')).toBeVisible())
})

// The first group

When('I start the first group, before there are any others', async ({ page }) => {
  // The model's groups are made in setup, so the list comes back empty here.
  await page.route('**/api/admin/groups', (route) =>
    route.request().method() === 'GET' ? route.fulfill({ json: [] }) : route.fallback())
  await open(page, '/admin/groups')
  await page.getByRole('button', { name: 'New group' }).click()
  await expect(page.locator('#group-editor')).toBeVisible()
})

Then('it says there are no other groups yet, rather than that none can go inside', async ({ page }) => {
  await expect(page.getByText('There are no other groups yet. Once there are, you can put them inside this one.')).toBeVisible()
  await expect(page.getByText('No other groups can go inside this one.')).toHaveCount(0)
})

// My account

When('I open My account', async ({ page }) => {
  await open(page, '/')
  if (narrow(page)) {
    await expect(page.locator('.topbar .account-link'), 'the top bar has no room for it').toBeHidden()
    await page.getByRole('button', { name: 'Menu', exact: true }).click()
    await page.locator('nav.sidebar').getByRole('link', { name: 'My account' }).click()
  } else {
    await expect(page.locator('nav.sidebar .account-menu-link'), 'the menu leaves it to the top bar').toBeHidden()
    await page.locator('.topbar .account-link').click()
  }
  await page.waitForURL((url) => url.pathname === '/account')
  await settled(page)
})

Then('I am on My account', async ({ page }) => {
  await expect(page.getByRole('heading', { level: 1, name: 'My account' })).toBeVisible()
})

// The unsaved bar in Setup › Objects

When('I change the label of {string} on the {string} object and apply it', async ({ page, model }, field: string, label: string) => {
  await open(page, `/admin/objects/${model.object(label).apiName}`)
  await expect(page.locator('.unsaved-bar'), 'nothing to save yet').toHaveCount(0)
  const row = page.locator('tr', { hasText: field }).first()
  await row.getByRole('button', { name: 'Edit' }).click()
  const editor = page.locator('#field-editor')
  await expect(page.locator('.unsaved-bar'), 'only opening a field changes nothing').toHaveCount(0)
  await box(editor, 'Label').fill(`${field} (draft)`)
  await editor.getByRole('button', { name: 'Apply' }).click()
  await expect(editor).toHaveCount(0)
})

Then("a bar stays in view saying the object's changes aren't saved yet", async ({ page }) => {
  const bar = page.locator('.unsaved-bar')
  await expect(bar).toContainText('Changes not saved yet')
  await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))
  await expect(bar).toBeInViewport()
})

When('I discard the changes from that bar', async ({ page }) => {
  page.once('dialog', (dialog) => dialog.accept())
  await page.locator('.unsaved-bar').getByRole('button', { name: 'Discard changes' }).click()
})

Then('the bar is gone and {string} has its old label', async ({ page }, field: string) => {
  await expect(page.locator('.unsaved-bar')).toHaveCount(0)
  await expect(page.locator('tr', { hasText: `${field} (draft)` })).toHaveCount(0)
  await expect(page.locator('tr', { hasText: field }).first()).toBeVisible()
})

// Loading

When('the {object} list is slow to load', async ({ page, model }, label: string) => {
  const object = model.object(label)
  await page.route('**/api/views/*/run*', async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 1500))
    await route.fallback()
  })
  // Not `open`: it waits for the page to finish, and this checks it before then.
  await page.goto(`/o/${object.apiName}`)
})

Then('it says Loading until the list arrives', async ({ page }) => {
  const loading = page.getByRole('status').filter({ hasText: 'Loading…' })
  await expect(loading).toBeVisible()
  // The list's own words: its rows, or that none matched.
  await expect(page.locator('.card .table, .card .empty').first()).toBeVisible({ timeout: 10_000 })
  await expect(loading).toHaveCount(0)
})

// The sign-in code box

When('I reach the step that asks for the code from my authenticator', async ({ page }) => {
  // How the app comes back from an outside sign-in with two-step still to do.
  await page.goto('/login#mfa=code&ticket=not-a-real-ticket')
  await expect(box(page, 'Code from your authenticator app')).toBeVisible()
})

Then('the code box is one a password manager such as Bitwarden can fill', async ({ page }) => {
  const code = box(page, 'Code from your authenticator app')
  await expect(code).toHaveAttribute('autocomplete', 'one-time-code')
  await expect(code).toHaveAttribute('name', 'totp')
  // Recovery codes go in the same box, and they have letters.
  await expect(code).not.toHaveAttribute('inputmode', 'numeric')
})
