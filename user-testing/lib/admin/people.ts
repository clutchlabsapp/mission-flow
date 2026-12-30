// Setup › Profiles and Setup › Users: what each kind of person may do, and
// the staff who sign in.
import { type Page, expect } from '@playwright/test'
import { box, escapeRegex, landed, open } from '../ui/basics.ts'
import type { ProfileSpec, UserSpec } from '../spec.ts'

const KEYS: Record<string, string> = { c: 'Create', r: 'Read', e: 'Edit', d: 'Delete', V: 'View all', M: 'Modify all' }

/** Opens a profile's permissions from the list on the page. */
export async function editProfile(page: Page, name: string) {
  await page.locator('tr', { has: page.getByRole('cell', { name, exact: true }) }).getByRole('button', { name: 'Edit permissions' }).click()
  await expect(page.locator('#profile-editor h1')).toHaveText(name)
}

export async function createProfile(page: Page, profile: ProfileSpec) {
  await open(page, '/admin/profiles')
  page.once('dialog', (dialog) => dialog.accept(profile.name))
  await page.getByRole('button', { name: 'New Profile' }).click()
  await editProfile(page, profile.name)
  await setAccess(page, profile)
}

/** Ticks exactly the permissions the spec gives on each object it names. */
export async function setAccess(page: Page, profile: ProfileSpec) {
  for (const [plural, access] of Object.entries(profile.objects)) {
    const object = page.locator('.card').filter({ has: page.locator('.section-title', { hasText: new RegExp(`^\\s*${escapeRegex(plural)}\\s*(\\?|$)`) }) })
    await expect(object, `the ${escapeRegex(plural)} card on ${profile.name}`).toHaveCount(1)
    for (const [letter, key] of Object.entries(KEYS)) {
      await object.locator('label', { hasText: new RegExp(`^\\s*${escapeRegex(key)}\\s*$`) }).locator('input').setChecked(access.includes(letter))
    }
  }
  await page.locator('.page-header').getByRole('button', { name: 'Save profile' }).click()
  await landed(page, () => expect(page.locator('.alert-primary')).toBeVisible())
}

export async function createUser(page: Page, user: UserSpec, password: string) {
  await open(page, '/admin/users')
  await page.getByRole('button', { name: 'New User' }).click()
  await box(page, 'Email').fill(user.email)
  await box(page, 'Name').fill(user.name)
  await box(page, 'Password').fill(password)
  await box(page, 'Profile').selectOption({ label: user.profile })
  await page.getByRole('button', { name: 'Create user' }).click()
  await landed(page, () => expect(page.getByRole('cell', { name: user.email })).toBeVisible())
}
