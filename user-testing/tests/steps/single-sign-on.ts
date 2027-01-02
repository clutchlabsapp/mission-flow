// Signing in with the organization's identity provider, a stand-in on this
// machine (lib/idp-stand-in.ts), beside the password form.
import { createBdd } from 'playwright-bdd'
import { expect, ssoTest } from '../../lib/fixtures.ts'
import { CLIENT_ID, CLIENT_SECRET, ISSUER } from '../../lib/idp-stand-in.ts'
import { ADMIN } from '../../lib/server.ts'
import { code } from '../../lib/phone.ts'
import { landed, open, settled } from '../../lib/ui/basics.ts'
import { turnOnTwoStep } from '../../lib/ui/square.ts'

const { When, Then } = createBdd(ssoTest)

When('I add the identity provider {string}, giving {string} the profile {string}', async ({ page }, name: string, group: string, profile: string) => {
  await turnOnTwoStep(page, ADMIN.email, ADMIN.password)
  await open(page, '/admin/single-sign-on')
  await page.getByRole('button', { name: 'Add a provider' }).click()
  await page.locator('#sso-name').fill(name)
  await page.locator('#sso-issuer').fill(ISSUER)
  await page.locator('#sso-client').fill(CLIENT_ID)
  await page.locator('#sso-secret').fill(CLIENT_SECRET)
  const groups = page.getByLabel('Groups for rule 1')
  await groups.fill(group)
  await groups.press('Enter')
  await page.getByLabel('Profile for rule 1').selectOption({ label: profile })
  // The default starts as the bottom rule's profile.
  await expect(page.locator('#sso-default option:checked')).toHaveText(profile)
  await page.getByLabel('Enabled').check()
  await page.locator('#sso-password').fill(ADMIN.password)
  await page.locator('#sso-code').fill(await code(new URL(page.url()).origin, ADMIN.email))
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await landed(page, () => expect(page.locator('.alert-success')).toContainText(`Saved ${name}.`, { timeout: 30_000 }))
})

Then('the sign-in page offers {string} beside the email and password', async ({ page }, button: string) => {
  await open(page, '/login')
  const form = page.locator('form', { has: page.locator('input[type=password]') })
  await expect(form.locator('input[type=email]')).toBeVisible()
  await expect(form.getByRole('link', { name: button })).toBeVisible()
})

When('I click {string} as {string}, in the group {string}', async ({ page, idp }, button: string, email: string, group: string) => {
  await idp.serveSignIn(page.context())
  idp.signsIn({ sub: `sub-${email}`, email, name: 'Val Unteer', groups: [group] })
  await open(page, '/login')
  await page.getByRole('link', { name: button }).click()
  await expect(page.getByRole('heading', { name: 'Sign in to Example IdP' })).toBeVisible()
  await page.getByRole('link', { name: 'Continue' }).click()
  await page.waitForURL((url) => url.pathname === '/login')
  await settled(page)
})

Then('no one is signed in', async ({ page }) => {
  expect((await page.context().cookies()).filter((c) => c.name === 'mf_session')).toEqual([])
  expect((await page.request.get('/api/auth/me')).status()).toBe(401)
})

Then('the audit log has a failed sign-in for {string}', async ({ page }, email: string) => {
  await open(page, '/admin/audit')
  await page.locator('#audit-action').selectOption('auth')
  await landed(page, () => expect(page.locator('tbody tr', { hasText: 'Sign-in failed' }).filter({ hasText: email }).first()).toBeVisible())
})
