// Taking payments through Square's sandbox: an administrator turns on
// two-step sign-in and saves the sandbox keys, and a customer pays on
// Square's own checkout page with Square's test card.
//
// Square's checkout page is Square's, not MissionFlow's, so its labels can
// change without notice. If paying fails, look there first.
import { type Page, expect } from '@playwright/test'
import { hasKey, saveKey, code } from '../phone.ts'
import { landed, open } from './basics.ts'

/** Square's sandbox test card, which always goes through. */
export const TEST_CARD = { number: '4111 1111 1111 1111', expiry: '12/30', cvv: '111', postal: '94103' }

/** The keys from the environment, or nothing when they aren't set. */
export function squareKeys(): { token: string; location?: string } | undefined {
  const token = process.env.SQUARE_SANDBOX_TOKEN?.trim()
  if (!token) return undefined
  return { token, location: process.env.SQUARE_SANDBOX_LOCATION?.trim() || undefined }
}

/** Turns on two-step sign-in from the person's Account screen, unless
 *  their phone already has a key for this app. */
export async function turnOnTwoStep(page: Page, email: string, password: string) {
  const origin = new URL(page.url()).origin
  if (hasKey(origin, email)) return
  await open(page, '/account')
  await page.getByRole('button', { name: 'Set up', exact: true }).click()
  await page.locator('#account-password').fill(password)
  await page.getByRole('button', { name: 'Continue' }).click()
  saveKey(origin, email, (await page.getByLabel('Your setup key').innerText()).trim())
  await page.locator('#mfa-setup-code').fill(await code(origin, email))
  await page.getByRole('button', { name: 'Turn on' }).click()
  await page.getByLabel('I have saved my recovery codes').check()
  await page.getByRole('button', { name: 'Done' }).click()
  await expect(page.getByText('Two-step sign-in is on.')).toBeVisible()
}

/** Saves Square's sandbox keys under Setup › Plugins › Square ›
 *  Connections, then turns Square on. */
export async function connectSquare(page: Page, email: string, password: string, keys: { token: string; location?: string }) {
  await open(page, '/admin/plugins')
  const row = page.locator('tbody tr').filter({ has: page.locator('td').first().filter({ hasText: /^\s*Square/ }) }).first()
  await row.getByRole('button', { name: 'Connections' }).click()
  await page.locator('#square-mode').selectOption('sandbox')
  await page.locator('#square-accessToken').fill(keys.token)
  if (keys.location) await page.locator('#square-locationId').fill(keys.location)
  await page.locator('#connection-password').fill(password)
  await page.locator('#connection-code').fill(await code(new URL(page.url()).origin, email))
  await page.getByRole('button', { name: 'Save keys' }).click()
  // Square checks the keys first. Keys for a different account than last
  // time ask to confirm the switch.
  const saved = page.getByText(/Connected to/).first()
  // Not the button at the top that switches to the dark theme.
  const switching = page.getByRole('button', { name: /^Switch to (?!the (dark|light) theme)/ })
  await landed(page, () => expect(saved.or(switching)).toBeVisible({ timeout: 30_000 }))
  if (await switching.isVisible()) {
    await switching.click()
    await landed(page, () => expect(saved).toBeVisible({ timeout: 30_000 }))
  }
  const turnOn = row.getByRole('button', { name: 'Turn on' })
  if (await turnOn.isVisible()) {
    await turnOn.click()
    await expect(page.locator('.alert-success').filter({ hasText: 'Turned Square on.' })).toBeVisible()
  }
}

/** Pays on Square's sandbox checkout page with the test card, and waits to
 *  be sent back to MissionFlow. */
export async function payOnSquare(tab: Page, email: string, name: { first: string; last: string }) {
  await tab.waitForURL(/square(up)?(sandbox)?\.(link|com)/, { timeout: 60_000 })
  await tab.waitForLoadState('networkidle')
  // Square's sandbox now sends a payment link to a testing panel in place of
  // the checkout page: Next, then Test Payment, then the link back to us.
  const panel = tab.getByText('Checkout API Sandbox Testing Panel')
  if (await panel.isVisible().catch(() => false)) {
    await tab.getByRole('button', { name: 'Next', exact: true }).click()
    await tab.getByRole('button', { name: 'Test Payment', exact: true }).click()
    // The link back opens a new tab, so the customer follows it in this one.
    const back = tab.getByRole('row', { name: /Customer redirected to/ }).getByRole('link')
    await tab.goto((await back.getAttribute('href', { timeout: 60_000 }))!)
    await tab.waitForURL(/\/api\/forms\/.+\/payments\/|\/f\//, { timeout: 90_000 })
    return
  }
  // The contact boxes it asks for, when it asks.
  const maybe = async (label: RegExp, value: string) => {
    const box = tab.getByLabel(label).first()
    if (await box.isVisible().catch(() => false)) await box.fill(value)
  }
  await maybe(/^Email/i, email)
  await maybe(/^First name/i, name.first)
  await maybe(/^Last name/i, name.last)
  // The card boxes sit in Square's own frame.
  const card = tab.frameLocator('iframe[name^="sq-card"], iframe.sq-card-component, iframe[title*="card" i]').first()
  await card.locator('#cardNumber, input[name="cardNumber"]').first().fill(TEST_CARD.number)
  await card.locator('#expirationDate, input[name="expirationDate"]').first().fill(TEST_CARD.expiry)
  await card.locator('#cvv, input[name="cvv"]').first().fill(TEST_CARD.cvv)
  const postal = card.locator('#postalCode, input[name="postalCode"]').first()
  if (await postal.isVisible().catch(() => false)) await postal.fill(TEST_CARD.postal)
  await tab.getByRole('button', { name: /^(Pay|Place order)/i }).first().click()
  await tab.waitForURL(/\/api\/forms\/.+\/payments\/|\/f\//, { timeout: 90_000 })
}
