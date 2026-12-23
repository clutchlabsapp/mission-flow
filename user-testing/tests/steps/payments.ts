// Taking payments through Square and giving them back. A scenario uses
// Square's own sandbox or the stand-in on this machine; the app can't tell
// which, so only the customer's side differs.
import type { Page } from '@playwright/test'
import { createBdd } from 'playwright-bdd'
import { Given, Then, When } from '../../lib/bdd.ts'
import { expect, squareTest } from '../../lib/fixtures.ts'
import { said } from '../../lib/language.ts'
import { slugFor } from '../../lib/notes.ts'
import { ADMIN } from '../../lib/server.ts'
import { landed, open, settled } from '../../lib/ui/basics.ts'
import { entry, openEntries } from '../../lib/ui/entries.ts'
import { fill } from '../../lib/ui/records.ts'
import { connectSquare, payOnSquare, squareKeys, turnOnTwoStep } from '../../lib/ui/square.ts'
import { visitor } from '../../lib/ui/visitor.ts'

const payment = (page: Page) => page.locator('.payment').first()

/** Back on the form, which asks Square how the payment went. */
async function paidFor(tab: Page, timeout: number) {
  const paid = tab.getByRole('heading', { name: 'Paid, thank you' })
  const again = tab.getByRole('button', { name: 'Check again' })
  await expect(async () => {
    if (await again.isVisible()) await again.click()
    await expect(paid).toBeVisible({ timeout: 5_000 })
  }).toPass({ timeout })
}

Given("an access token for Square's sandbox", ({ notes, $testInfo }) => {
  const keys = squareKeys()
  $testInfo.skip(!keys, 'Set SQUARE_SANDBOX_TOKEN to a Square sandbox access token to take the payment')
  notes.keep('squareToken', keys!.token)
  notes.keep('squareLocation', keys!.location ?? '')
})

/** Saving payment keys needs two-step sign-in. */
When('I connect Square', async ({ page, notes }) => {
  await turnOnTwoStep(page, ADMIN.email, ADMIN.password)
  const location = notes.has('squareLocation') ? notes.text('{squareLocation}') : ''
  await connectSquare(page, ADMIN.email, ADMIN.password, { token: notes.text('{squareToken}'), location: location || undefined })
})

When('I order {int} of {string} on the {string} form as {someone}, and pay {} on Square', async ({ asVisitor, notes }, count: number, item: string, form: string, name: string, total: string) => {
  const customer = notes.person(name)
  await asVisitor(async (tab) => {
    await open(tab, `/f/${slugFor(notes.text(form))}`)
    const order = tab.locator('form.card')
    await fill(tab, order, { 'Your name': customer.full, Email: customer.email, Item: notes.text(item), 'How many': count })
    await expect(order).toContainText(total)
    await order.locator('button[type=submit]').click()
    await payOnSquare(tab, customer.email, customer)
    await paidFor(tab, 90_000)
    await expect(tab.locator('.thanks')).toContainText(`${total} USD`)
  })
})

When('I open the payment from {someone} on the {string} form', async ({ page, notes }, name: string, form: string) => {
  await openEntries(page, notes.text(form))
  await entry(page, notes.person(name).full).first().getByRole('button', { name: 'View' }).click()
  await expect(payment(page)).toBeVisible()
  await settled(page)
})

Then('the payment of {string} is {string}', async ({ page }, amount: string, status: string) => {
  await expect(payment(page)).toContainText(amount)
  await expect(payment(page).locator('.badge')).toHaveText(status)
})

Then('there is no {string} button', async ({ page }, name: string) => {
  await expect(page.getByRole('button', { name, exact: true })).toHaveCount(0)
})

When("I note the payment's id", async ({ page, notes }) => {
  const id = (await payment(page).locator('code').innerText()).trim()
  expect(id, "Square's id for the payment").not.toBe('')
  notes.keep('payment', id)
})

When('I click {string} and think better of it', async ({ page }, button: string) => {
  page.once('dialog', (dialog) => dialog.dismiss())
  await page.getByRole('button', { name: button, exact: true }).click()
})

When(/^I click "([^"]+)" and confirm(?: "([^"]+)")?$/, async ({ page }, button: string, question?: string) => {
  let asked = ''
  page.once('dialog', (dialog) => {
    asked = dialog.message()
    return dialog.accept()
  })
  await page.getByRole('button', { name: button, exact: true }).click()
  if (question) expect(asked).toMatch(said(question))
})

/** Square finishes a refund a moment after it is asked, so either is right. */
Then('Square has been asked for the refund', async ({ page }) => {
  await payment(page).locator('summary').click()
  await landed(page, () => expect(payment(page).locator('.steps')).toContainText(/Refunded|Refund asked for/, { timeout: 30_000 }))
})

// ---------- with the stand-in ----------

const pretend = createBdd(squareTest)

pretend.When('I buy a ticket on the {string} form as {someone}, for {string}', async ({ browser, baseURL, rand, square, notes }, form: string, name: string, price: string) => {
  const device = await visitor(browser, baseURL, rand)
  await square.serveCheckout(device)
  const tab = await device.newPage()
  await open(tab, `/f/${slugFor(notes.text(form))}`)
  const order = tab.locator('form.card')
  await expect(order).toContainText(price)
  await fill(tab, order, { 'Your name': notes.person(name).full })
  await order.locator('button[type=submit]').click()
  await expect(tab.getByRole('heading', { name: 'Workshop ticket' })).toBeVisible()
  await tab.getByRole('link', { name: 'Pay' }).click()
  await paidFor(tab, 45_000)
  await settled(tab)
  await device.close()
})

pretend.Then('Square has been asked for no refunds', ({ square }) => { expect(square.refunds).toEqual([]) })

pretend.Then('Square has been asked for one refund of {float} {word}', ({ square }, amount: number, currency: string) => {
  expect(square.refunds).toEqual([{ amount: Math.round(amount * 100), currency }])
})
