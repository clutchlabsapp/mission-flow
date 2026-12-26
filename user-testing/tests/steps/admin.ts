// What an administrator changes in Setup during a scenario: access rules,
// profiles, forms and email.
import { createForm } from '../../lib/admin/forms.ts'
import { addAccessRule, saveObject } from '../../lib/admin/objects.ts'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { slugFor } from '../../lib/notes.ts'
import { type FormSpec, worksEntries } from '../../lib/spec.ts'
import { card, landed, open } from '../../lib/ui/basics.ts'
import { FRONT_DESK_GROUP } from '../../models/arts-center/spec.ts'

When('I open the access rules of the {object} object', async ({ page, model }, label: string) => {
  await open(page, `/admin/objects/${model.object(label).apiName}`)
  await expect(card(page, 'Access rules')).toBeVisible()
})

Then('the access rule {string} is listed', async ({ page }, rule: string) => {
  await expect(card(page, 'Access rules').locator('table tbody tr', { hasText: rule })).toHaveCount(1)
})

Then('the access rule {string} shares records {string} with {string}', async ({ page }, rule: string, which: string, group: string) => {
  const row = card(page, 'Access rules').locator('table tbody tr', { hasText: rule })
  await expect(row).toContainText(which)
  await expect(row).toContainText(group)
})

When(/^I edit the access rule "([^"]+)" to turn it (on|off)$/, async ({ page }, rule: string, state: string) => {
  const row = card(page, 'Access rules').locator('table tbody tr', { hasText: rule })
  await row.getByRole('button', { name: 'Edit' }).click()
  const edit = card(page, 'Edit access rule')
  await expect(edit.locator('#access-rule-label')).toHaveValue(rule)
  await edit.locator('.field').filter({ hasText: 'Active' }).locator('input[type=checkbox]').setChecked(state === 'on')
  await edit.getByRole('button', { name: 'Apply' }).click()
  await saveObject(page)
  await expect(row.locator('td').nth(4)).toHaveText(state === 'on' ? 'Yes' : 'No')
})

When('I add the access rule {string}, which lets the group {string} read', async ({ page, notes }, label: string, group: string) => {
  await addAccessRule(page, { label: notes.text(label), groups: [group], access: 'Read only' })
  await saveObject(page)
})

When('I edit the profile {string} to allow {string}', async ({ page }, profile: string, permission: string) => {
  await open(page, '/admin/profiles')
  await page.locator('tr', { has: page.getByRole('cell', { name: profile, exact: true }) }).getByRole('button', { name: 'Edit permissions' }).click()
  await expect(page.locator('#profile-editor h1')).toHaveText(profile)
  await page.getByLabel(permission).check()
  await page.locator('.page-header').getByRole('button', { name: 'Save profile' }).click()
  await landed(page, () => expect(page.locator('.alert-primary')).toContainText('Profile saved.'))
})

Then('the send log has {string} to {someone}', async ({ page, notes }, subject: string, name: string) => {
  if (new URL(page.url()).pathname !== '/admin/email') await open(page, '/admin/email')
  await expect(card(page, 'Send log').locator('tbody tr', { hasText: notes.person(name).email }).filter({ hasText: subject }).first()).toBeVisible()
})

// ---------- the arts center's extra forms, which the front desk works through ----------

const FORMS: Record<string, (price?: string) => Omit<FormSpec, 'name' | 'slug' | 'entryAccess'>> = {
  // The amount to pay is worked out from the item's price, in a question
  // nobody sees: the server works it out again, so the customer can't
  // change what they pay.
  'order form for the shop': () => ({
    title: 'Order from the gift shop',
    questions: [
      { label: 'Your name', name: 'customerName', type: 'text', required: true },
      { label: 'Email', name: 'email', type: 'email', required: true },
      { label: 'Item', name: 'item', type: 'reference', lookupOf: 'shopItem', required: true, lookupShows: ['Item name', 'Price'], lookupReads: ['Price'] },
      { label: 'How many', name: 'quantity', type: 'number', required: true },
      { label: 'Total', name: 'total', type: 'formula', formula: 'quantity * item.price', shownAs: 'Amount of money' },
      { label: 'Amount to pay', name: 'amountToPay', type: 'currency', hidden: true, defaultFormula: 'quantity * item.price' },
    ],
    statuses: ['New', 'Logged'],
    payment: { plugin: 'Square', currency: 'USD', description: 'Gift shop order', amountQuestion: 'Amount to pay' },
  }),
  'ticket form': (price) => ({
    title: 'Workshop ticket',
    questions: [{ label: 'Your name', name: 'who', type: 'text', required: true }],
    statuses: ['New', 'Done'],
    payment: { plugin: 'Square', currency: 'USD', description: 'Workshop ticket', amount: price },
  }),
  'form for studio visits': () => ({
    title: 'Visit a studio',
    questions: [
      { label: 'Your name', name: 'visitor', type: 'text', required: true },
      { label: 'Which studio?', name: 'studio', type: 'picklist', options: ['Ceramics', 'Printing', 'Dance'], required: true },
      { label: 'How many of you?', name: 'people', type: 'number' },
    ],
    statuses: ['New', 'Done'],
  }),
}

When(/^I create a new (order form for the shop|ticket form|form for studio visits), "([^"]+)"(?:, at ([\d.]+) a ticket)?$/, async ({ page, notes }, kind: string, said: string, price?: string) => {
  const name = notes.text(said)
  await createForm(page, { ...FORMS[kind](price), name, slug: slugFor(name), entryAccess: [worksEntries(FRONT_DESK_GROUP)] })
})
