// Resetting a forgotten password with the code emailed to the person, read
// from the inbox of a server that keeps its email (lib/inbox.ts).
import { createBdd } from 'playwright-bdd'
import { expect, mailTest } from '../../lib/fixtures.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'
import { open, signIn } from '../../lib/ui/basics.ts'

const { When, Then } = createBdd(mailTest)

When('{word} {word} asks for a code to reset their password', async ({ page, model }, first: string, last: string) => {
  const { email } = model.staff(`${first} ${last}`)
  await page.context().clearCookies()
  await open(page, '/login')
  await page.getByRole('link', { name: 'Forgot your password?' }).click()
  await page.waitForURL(/\/reset-password$/)
  await checkA11y(page)
  await page.getByLabel('Email').fill(email)
  await page.getByRole('button', { name: 'Send a code' }).click()
  await expect(page.getByRole('status')).toContainText(email)
})

Then('the reset email to {word} {word} has a 6-digit code, and no password', async ({ inbox, model, notes }, first: string, last: string) => {
  const { email, password } = model.staff(`${first} ${last}`)
  const letter = await inbox.newestTo(email)
  // In the language of the page that asked, so only the app's name is sure.
  expect(letter.subject).toContain('MissionFlow')
  const code = /\b(\d{6})\b/.exec(letter.body)?.[1]
  expect(code, 'a code in the email').toBeTruthy()
  expect(letter.body).not.toContain(password)
  notes.keep('code', code!)
})

When('I type a wrong code', async ({ page, notes }) => {
  const wrong = String((Number(notes.text('{code}')) + 1) % 1_000_000).padStart(6, '0')
  await page.getByLabel('Code from the email').fill(wrong)
  await page.getByRole('button', { name: 'Continue' }).click()
})

Then('the reset page says {string}', async ({ page }, words: string) => {
  await expect(page.getByRole('alert')).toContainText(words)
  await checkA11y(page)
})

When('I type the code from the email, and choose a new password', async ({ page, notes }) => {
  await page.getByLabel('Code from the email').fill(notes.text('{code}'))
  await page.getByRole('button', { name: 'Continue' }).click()
  const password = `Fresh-start-${notes.text('{n}')}-pass`
  notes.keep('newPassword', password)
  await page.getByLabel('New password', { exact: true }).fill(password)
  await page.getByLabel('Password again', { exact: true }).fill(password)
  await page.getByRole('button', { name: 'Save new password' }).click()
  await expect(page.getByRole('status')).toContainText('Your password is changed')
  await checkA11y(page)
})

Then('{word} {word} signs in with the new password, and not the old one', async ({ page, model, notes }, first: string, last: string) => {
  const { email, password } = model.staff(`${first} ${last}`)
  await page.goto('/login')
  await page.locator('input[type=email]').fill(email)
  await page.locator('input[type=password]').fill(password)
  await page.locator('form button').click()
  await expect(page.locator('.alert-danger')).toBeVisible()
  await expect(page.locator('main.content')).toHaveCount(0)
  await signIn(page, email, notes.text('{newPassword}'))
  await expect(page.locator('main.content')).toBeVisible()
})
