// Who is at the keyboard, and getting from screen to screen.
import { Given, Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { logInAs } from '../../lib/session.ts'
import { fromMenu, open, settled, signOut } from '../../lib/ui/basics.ts'

Given(/^I (?:am logged in|log in) as (the [a-z ]+|\p{Lu}\p{L}+ \p{Lu}\p{L}+)$/u, ({ page, notes, model }, who: string) =>
  logInAs({ page, notes, model }, who))

When('I log out', async ({ page, notes }) => {
  await signOut(page)
  notes.signedIn = ''
})

When('I go to the {string} page from the menu', ({ page }, link: string) => fromMenu(page, link))

// A long editor repeats its Save button at its foot, in a .save-bar: the one
// at the top is the one meant.
When('I click {string}', ({ page }, button: string) => page.getByRole('main').getByRole('button', { name: button, exact: true })
  .and(page.locator(':not(.save-bar *)')).click())

When('I open the address {string}', ({ page, notes }, address: string) => open(page, notes.text(address)))

Then('I land on {string}', async ({ page }, path: string) => {
  await expect.poll(() => new URL(page.url()).pathname).toBe(path)
})

Then('I see {string}', async ({ page, notes }, text: string) => {
  await expect(page.getByRole('main').getByText(notes.text(text)).first()).toBeVisible()
})

Then("I don't see {string}", async ({ page, notes }, text: string) => {
  await page.waitForLoadState('networkidle')
  await expect(page.getByRole('main').getByText(notes.text(text))).toHaveCount(0)
})

/** A screen's own message about what went wrong. */
Then("I'm told {string}", async ({ page }, words: string) => {
  await expect(page.locator('.alert-danger, [role=alert]').first()).toContainText(words)
  await settled(page)
})

Then('the address {string} refuses me, without the heading {string}', async ({ page }, address: string, heading: string) => {
  await page.goto(address)
  await expect(page.locator('.alert-danger')).toBeVisible()
  await expect(page.getByRole('heading', { name: heading })).toHaveCount(0)
})

Then('I see the heading {string}', async ({ page, notes }, text: string) => {
  await expect(page.getByRole('heading', { name: notes.text(text) }).first()).toBeVisible()
  await settled(page)
})

Then("I don't see the heading {string}", async ({ page, notes }, text: string) => {
  await expect(page.getByRole('heading', { name: notes.text(text) })).toHaveCount(0)
})
