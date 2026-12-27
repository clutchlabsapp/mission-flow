// Setup › User groups: the sets of people, and of other groups, that an
// access rule on a private object shares that object's records with.
import { type Page, expect } from '@playwright/test'
import { escapeRegex, landed, open } from '../ui/basics.ts'
import type { GroupSpec } from '../spec.ts'

/** The card listing the people who could join the group being edited. */
const PEOPLE = (page: Page) =>
  page.locator('.card').filter({ has: page.locator('.section-title', { hasText: /^People \(/ }) })
/** The card listing the groups that could go inside the one being edited.
 *  Its title spans several lines in the page, so it is matched without an
 *  anchor at the start. */
const INSIDE = (page: Page) =>
  page.locator('.card').filter({ has: page.locator('.section-title', { hasText: /Groups inside this one/ }) })

export async function createGroup(page: Page, group: GroupSpec) {
  await open(page, '/admin/groups')
  await page.getByRole('button', { name: 'New group' }).click()
  await expect(page.locator('#group-editor h1')).toHaveText('New group')
  await page.locator('#group-name').fill(group.name)
  if (group.description) await page.locator('#group-description').fill(group.description)
  for (const member of group.members ?? []) await addPerson(page, member)
  for (const inner of group.groups ?? []) await addGroupInside(page, inner)
  await page.locator('.page-header').getByRole('button', { name: 'Save group' }).click()
  await landed(page, () => expect(page.locator('.alert-primary', { hasText: /saved/i })).toBeVisible())
}

/** Opens a saved group's editor by clicking Edit in its row of the list. */
export async function editGroup(page: Page, name: string) {
  await open(page, '/admin/groups')
  await page.locator('tr', { hasText: escapeRegex(name) }).getByRole('button', { name: 'Edit' }).click()
  await expect(page.locator('#group-editor h1')).toHaveText(name)
}

/**
 * Ticks a person in the people list. The list holds every signed-in person,
 * so the search box narrows it first; the group's own people sort to the top.
 */
async function addPerson(page: Page, name: string) {
  const card = PEOPLE(page)
  await card.getByLabel('Find a person').fill(name)
  const pick = card.locator('label.pick').filter({ hasText: escapeRegex(name) })
  await expect(pick).toHaveText(new RegExp(escapeRegex(name)))
  await pick.locator('input').check()
  // Clear the search again, so the next person can be found in the whole list.
  await card.getByLabel('Find a person').fill('')
}

/** Ticks a group in the list of groups that can go inside the one being edited. */
async function addGroupInside(page: Page, name: string) {
  const card = INSIDE(page)
  const pick = card.locator('label.pick').filter({ hasText: escapeRegex(name) })
  await expect(pick).toHaveText(new RegExp(escapeRegex(name)))
  await pick.locator('input').check()
}
