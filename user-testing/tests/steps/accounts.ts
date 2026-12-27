// People's accounts: their own details, and the Users page in Setup.
import type { Page } from '@playwright/test'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import type { Notes } from '../../lib/notes.ts'
import { box, landed, open, settled, signIn, signOut } from '../../lib/ui/basics.ts'

When('I choose {string} as my pronouns, and enter how to say my name', async ({ page }, pronouns: string) => {
  await open(page, '/account')
  await page.locator('#account-pronouns').selectOption(pronouns)
  await page.locator('#account-pronunciation').fill('TESS (rhymes with “less”)')
  await page.getByRole('button', { name: 'Save details' }).click()
  await expect(page.getByText('Saved.')).toBeVisible()
})

Then(/^the Users page shows "([^"]+)" for (.+)$/, async ({ page, model }, text: string, name: string) => {
  await open(page, '/admin/users')
  await expect(page.locator('tr', { hasText: model.staff(name).email }).getByText(text)).toBeVisible()
})

// ---------- a new user, and how long a password can be ----------

const newUser = (notes: Notes) => ({ name: notes.text('{userName}'), email: `new-user-${notes.text('{n}')}@example.org` })
const row = (page: Page, notes: Notes) => page.locator('tbody tr', { hasText: newUser(notes).email })
const passwordOf = (notes: Notes, length: number) => `Long-pass-${notes.text('{n}')}-`.padEnd(length, 'x')

When('I fill in a new user, {string}, with a password of {int} characters', async ({ page, notes }, name: string, length: number) => {
  notes.keep('userName', notes.text(name))
  await open(page, '/admin/users')
  await page.getByRole('button', { name: 'New User' }).click()
  await box(page, 'Email').fill(newUser(notes).email)
  await box(page, 'Name').fill(newUser(notes).name)
  await box(page, 'Profile').selectOption({ label: 'Recruitment' })
  await box(page, 'Password').fill(passwordOf(notes, length))
})

When(/^I enter a password of (\d+) (characters|accented letters) for the new user$/, async ({ page, notes }, length: string, kind: string) => {
  await box(page, 'Password').fill(kind === 'characters' ? passwordOf(notes, Number(length)) : 'é'.repeat(Number(length)))
})

Then("the new user's form keeps what I typed, and nobody was added", async ({ page, notes }) => {
  await expect(box(page, 'Email')).toHaveValue(newUser(notes).email)
  await expect(row(page, notes)).toHaveCount(0)
})

Then('the Users page lists the new user, with no error', async ({ page, notes }) => {
  await expect(row(page, notes)).toBeVisible()
  await expect(page.locator('.alert-danger')).toHaveCount(0)
})

When("I choose a password of {int} characters when I reset the new user's", async ({ page, notes }, length: number) => {
  page.once('dialog', (dialog) => dialog.accept(passwordOf(notes, length)))
  await row(page, notes).getByRole('button', { name: 'Reset password' }).click()
})

Then('the new user can sign in with all {int} characters', async ({ page, notes }, length: number) => {
  await signIn(page, newUser(notes).email, passwordOf(notes, length))
  await signOut(page)
})

const active = (page: Page, notes: Notes) => page.getByLabel(`${newUser(notes).name} is active`)

When("I click the new user's account off", async ({ page, notes }) => {
  await open(page, '/admin/users')
  // The app asks first, since they can't sign in until turned back on.
  page.once('dialog', (dialog) => dialog.accept())
  await active(page, notes).click()
  await landed(page, () => expect(active(page, notes)).not.toBeChecked())
})

Then("the new user's account is off", async ({ page, notes }) => {
  await open(page, '/admin/users')
  await expect(active(page, notes)).not.toBeChecked()
  await settled(page)
})
