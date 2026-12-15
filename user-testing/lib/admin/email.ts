// Setup › Email: an account staff can send from. Test runs log email
// instead of delivering it (EMAIL_DELIVERY=log), so the server is made up.
import type { Page } from '@playwright/test'
import { box, open, saveWith } from '../ui/basics.ts'
import type { EmailAccountSpec } from '../spec.ts'

export async function createEmailAccount(page: Page, account: EmailAccountSpec) {
  await open(page, '/admin/email')
  await page.getByRole('button', { name: 'New Account' }).click()
  const form = page.locator('.card', { hasText: 'New email account' })
  await box(form, 'Name').fill(account.name)
  await box(form, 'From address').fill(account.fromAddress)
  await box(form, 'From name').fill(account.fromName)
  await box(form, 'Provider').selectOption({ label: 'SMTP server' })
  await box(form, 'Server').fill(account.server)
  for (const profile of account.profiles) await form.getByLabel(profile, { exact: true }).check()
  await saveWith(page, 'Save', `Saved ${account.name}`)
}
