// A profile that opens parts of Setup: the admin works at `page`, and the
// helper who has the profile at `otherDesk`.
import type { Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { createProfile, createUser } from '../../lib/admin/people.ts'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { ADMIN } from '../../lib/server.ts'
import { card, landed, open, settled, signIn } from '../../lib/ui/basics.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'

const HELPER = { role: 'Helper', name: '', email: 'helper@arts.example.org', profile: '' }

const types = (admin: Page) => card(admin, 'Admin permission types').locator('label.admin-type')
const at = (page: Page) => new URL(page.url()).pathname

/** Opens the helper's profile, unless it is open. */
async function openProfile(admin: Page, profile: string) {
  if (await types(admin).count()) return
  await open(admin, '/admin/profiles')
  await admin.locator('tr', { has: admin.getByRole('cell', { name: profile, exact: true }) }).getByRole('button', { name: 'Edit permissions' }).click()
  await expect(types(admin).first()).toBeVisible()
}

/** Gives the profile one admin permission type, or none, and saves it. */
async function giveOnly(admin: Page, profile: string, type?: string) {
  await openProfile(admin, profile)
  for (const other of await types(admin).locator('input:checked').all()) await other.uncheck()
  if (type) {
    const name = admin.locator('span').filter({ hasText: new RegExp(`^\\s*${type}(\\s|$)`) })
    await types(admin).filter({ has: name }).locator('input').check()
  }
  const saving = admin.waitForResponse((r) => r.request().method() === 'PUT' && r.url().includes('/admin/profiles/'))
  await admin.locator('.page-header').getByRole('button', { name: 'Save profile' }).click()
  expect((await saving).ok()).toBe(true)
  await landed(admin, () => expect(admin.locator('.alert-primary')).toContainText('Profile saved.'))
}

async function menuOf(helper: Page): Promise<string[]> {
  await helper.goto('/')
  await helper.waitForLoadState('networkidle')
  return helper.locator('nav.sidebar a[href^="/admin"]').evaluateAll((all) => all.map((a) => a.getAttribute('href')!))
}

When('I create a new profile {string} that opens nothing', ({ page }, name: string) => createProfile(page, { name, objects: {} }))

When('I create a new user, {string}, with the profile {string}', async ({ page, model, notes }, name: string, profile: string) => {
  await createUser(page, { ...HELPER, name, profile }, model.password)
  notes.keep('helperProfile', profile)
})

Then('every admin permission type opens only its own pages for the helper:', async ({ page: admin, otherDesk: helper, notes, model }, table: DataTable) => {
  const given = table.hashes().map((row) => ({ type: row.Type, pages: row.Pages.split(', ') }))
  const everything = [...new Set(given.flatMap((g) => g.pages))]
  const profile = notes.text('{helperProfile}')
  await openProfile(admin, profile)
  await expect(types(admin), 'the table has all of them').toHaveCount(given.length)
  for (const [i, { type, pages }] of given.entries()) {
    await giveOnly(admin, profile, type)
    // The first time, they set up two-step sign-in, as administrators do.
    if (!i) await signIn(helper, HELPER.email, model.password)
    expect((await menuOf(helper)).sort(), `${type}'s menu`).toEqual([...pages].sort())
    for (const path of pages) {
      await open(helper, path)
      // Translations goes on to the first language there is to translate.
      expect(at(helper) === path || (path === '/admin/translations' && at(helper).startsWith(`${path}/`)), `${path} opens, not ${at(helper)}`).toBe(true)
      await expect(helper.getByRole('heading', { level: 1 }).first()).toBeVisible()
      await expect(helper.locator('.alert-danger'), `${path} has no error`).toHaveCount(0)
    }
    for (const path of everything.filter((p) => !pages.includes(p))) {
      await helper.goto(path)
      await expect.poll(() => at(helper), { message: `${path} is not theirs with ${type}` }).not.toBe(path)
      // Setup's own address goes to the first page they do have.
      expect(path === '/admin' ? pages : ['/']).toContain(at(helper))
    }
  }
})

When('I choose only the {string} type for the helper', ({ page, notes }, type: string) => giveOnly(page, notes.text('{helperProfile}'), type))

When('I clear the {string} type for the helper', ({ page, notes }, _type: string) => giveOnly(page, notes.text('{helperProfile}')))

Then("the helper can't change an administrator, or give out a profile that opens Setup", async ({ otherDesk: helper, model, notes }) => {
  await open(helper, '/admin/users')
  const boss = helper.locator('tbody tr', { hasText: ADMIN.email })
  await expect(boss).toContainText('Needs the Profiles type to change')
  await expect(boss.getByLabel(/^Profile for/)).toBeDisabled()
  await expect(boss.getByLabel(/^Language for/)).toBeDisabled()
  await expect(boss.locator('input[type=checkbox]')).toBeDisabled()
  await expect(boss.getByRole('button')).toHaveCount(0)
  await expect(helper.locator('tbody tr', { hasText: model.staff('front desk').email }).getByRole('button', { name: 'Reset password' })).toBeVisible()
  await helper.getByRole('button', { name: 'New User' }).click()
  const offered = await helper.locator('#user-profile option').allInnerTexts()
  expect(offered).toContain('Front Desk')
  expect(offered).not.toContain('Admin')
  expect(offered).not.toContain(notes.text('{helperProfile}'))
  await settled(helper)
})

Then("the helper can read a plugin's log, but not turn it on or add one", async ({ otherDesk: helper }) => {
  await open(helper, '/admin/plugins')
  const square = helper.locator('tbody tr', { hasText: 'Square' }).first()
  await expect(square.getByRole('button', { name: 'Log' })).toBeVisible()
  await expect(square.getByRole('button', { name: /^Turn / })).toHaveCount(0)
  await expect(helper.locator('#plugin-repository-address')).toHaveCount(0)
})

Then('the helper sees no records', async ({ otherDesk: helper }) => {
  await helper.goto('/')
  await helper.waitForLoadState('networkidle')
  await expect(helper.locator('nav.sidebar a[href^="/o/"]')).toHaveCount(0)
  await helper.goto('/o/member')
  await expect(helper.locator('.alert-danger').first()).toBeVisible()
  await expect(helper.locator('tbody tr a[href^="/o/member/"]')).toHaveCount(0)
})

Then("the helper's Setup is gone", async ({ otherDesk: helper }) => {
  expect(await menuOf(helper)).toEqual([])
  await helper.goto('/admin/users')
  await expect.poll(() => at(helper)).toBe('/')
})

/** A profile's description, written in its editor, shows in the list. */
When('I describe the profile {string} as {string}', async ({ page, notes }, profile: string, words: string) => {
  await open(page, '/admin/profiles')
  await page.locator('tr', { has: page.getByRole('cell', { name: profile, exact: true }) }).getByRole('button', { name: 'Edit permissions' }).click()
  await expect(page.locator('#profile-editor h1')).toHaveText(profile)
  await page.getByLabel('Description').fill(notes.text(words))
  await page.locator('#profile-editor').getByRole('button', { name: 'Save profile' }).first().click()
  await landed(page, () => expect(page.getByText('Profile saved.').first()).toBeVisible())
})

Then('the list of profiles says {string} is for {string}', async ({ page, notes }, profile: string, words: string) => {
  await open(page, '/admin/profiles')
  await expect(page.locator('tr', { has: page.getByRole('cell', { name: profile, exact: true }) })).toContainText(notes.text(words))
  await checkA11y(page)
})
