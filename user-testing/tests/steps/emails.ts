// Writing an email from a record to several people, and who it is from:
// Setup › Email's From addresses and sending as oneself, by profile. A
// server that keeps its email (lib/inbox.ts) shows what actually went.
import type { Locator, Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { createBdd } from 'playwright-bdd'
import { Then, When } from '../../lib/bdd.ts'
import { expect, mailTest } from '../../lib/fixtures.ts'
import type { Notes } from '../../lib/notes.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'
import { box, escapeRegex, landed, open, saveWith } from '../../lib/ui/basics.ts'

const emails = (page: Page) => page.locator('.card', { has: page.locator('.section-title', { hasText: /^Emails/ }) })
const fromBox = (page: Page) => emails(page).locator('select[id$="-from"]')
/** A box of chips, by the name of its input: To, Cc or Bcc. */
const chips = (page: Page, line: string): Locator => emails(page).locator('.recipients', { has: page.getByRole('combobox', { name: line, exact: true }) })

// ---------- Setup › Email ----------

When('I add the From address {string}, named {string}, sent through {string}, for the {string} profile',
  async ({ page, notes }, address: string, name: string, account: string, profile: string) => {
    await open(page, '/admin/email')
    await page.getByRole('button', { name: 'New from address' }).click()
    const form = page.locator('.address-form')
    await box(form, 'From address').fill(notes.text(address))
    await box(form, 'From name').fill(notes.text(name))
    await box(form, 'Sent through').selectOption({ label: account })
    await form.getByLabel(profile, { exact: true }).check()
    await saveWith(page, 'Save', `Saved ${notes.text(address)}`)
    await expect(page.locator('tr', { hasText: notes.text(address) })).toContainText(profile)
    await checkA11y(page)
  })

When('I let the {string} profile send as themselves through {string}', async ({ page }, profile: string, account: string) => {
  await open(page, '/admin/email')
  const accounts = page.locator('.card', { has: page.locator('.section-title', { hasText: /^Accounts$/ }) })
  await accounts.locator('tr', { has: page.getByRole('cell', { name: account, exact: true }) }).getByRole('button', { name: 'Change' }).click()
  const form = page.locator('.card', { hasText: `Change ${account}` })
  await form.getByLabel('People may send as themselves').check()
  await form.locator('.field', { hasText: 'Profiles that may send as themselves' }).getByLabel(profile, { exact: true }).check()
  await saveWith(page, 'Save', `Saved ${account}`)
})

// ---------- writing ----------

// "I start an email from the open record" is in markdown-toolbar.ts.

/** The choices in From, leaving out the empty one that asks for a choice. */
Then('I can send it from:', async ({ page, notes }, table: DataTable) => {
  const options = (await fromBox(page).locator('option').allInnerTexts()).map((text) => text.trim()).filter((text) => text !== 'Choose who it’s from')
  expect(options.sort()).toEqual(table.raw().map(([one]) => notes.text(one)).sort())
})

When('I send it from {string}', async ({ page, notes }, from: string) => {
  const option = fromBox(page).locator('option', { hasText: notes.text(from) })
  await fromBox(page).selectOption(await option.getAttribute('value') ?? '')
})

async function showCopies(page: Page) {
  const more = emails(page).getByRole('button', { name: 'Add Cc or Bcc' })
  if (await more.isVisible()) await more.click()
}

/** Typing part of their name offers each of their addresses; this picks
 *  the one asked for. */
async function addPerson(page: Page, line: string, search: string, address: string) {
  if (line !== 'To') await showCopies(page)
  const input = chips(page, line).getByRole('combobox')
  await input.fill(search)
  await emails(page).getByRole('option', { name: new RegExp(escapeRegex(address), 'i') }).click()
  await expect(chips(page, line).locator(`.recipient[title="${address}" i]`)).toBeVisible()
}

When(/^I add \{(\w+)\} to (To|Cc|Bcc), found by their surname$/, async ({ page, notes }, name: string, line: string) => {
  const p = notes.person(name)
  await addPerson(page, line, p.last, p.email)
})

When(/^I add "([^"]+)" to (To|Cc|Bcc), found by typing "([^"]+)"$/, async ({ page, notes }, address: string, line: string, typed: string) => {
  await addPerson(page, line, notes.text(typed), notes.text(address))
})

/** What the matches say about each address: which field it is. */
Then('typing {string} in To offers {string}, as their {string}', async ({ page, notes }, typed: string, address: string, field: string) => {
  const input = chips(page, 'To').getByRole('combobox')
  await input.fill(notes.text(typed))
  const match = emails(page).getByRole('option', { name: new RegExp(escapeRegex(notes.text(address)), 'i') })
  await expect(match).toBeVisible()
  await expect(match.locator('.recipient-match-field')).toHaveText(field)
  await input.fill('')
})

When(/^I type "([^"]+)" in (To|Cc|Bcc)$/, async ({ page, notes }, address: string, line: string) => {
  if (line !== 'To') await showCopies(page)
  const input = chips(page, line).getByRole('combobox')
  await input.fill(notes.text(address))
  await input.press('Enter')
  await expect(chips(page, line).locator(`.recipient[title="${notes.text(address)}" i]`)).toBeVisible()
})

When(/^I take "([^"]+)" out of (To|Cc|Bcc)$/, async ({ page, notes }, address: string, line: string) => {
  const chip = chips(page, line).locator(`.recipient[title="${notes.text(address)}" i]`)
  await chip.getByRole('button').click()
  await expect(chip).toHaveCount(0)
})

When('I write the subject {string} and a short message', async ({ page, notes }, subject: string) => {
  await emails(page).getByLabel('Subject').fill(notes.text(subject))
  await emails(page).getByLabel('Message').fill('Thank you for coming.\n\nSee you **soon**.')
})

Then("Send is off, as To has nobody in it", async ({ page }) => {
  await expect(chips(page, 'To').locator('.recipient')).toHaveCount(0)
  await expect(emails(page).getByRole('button', { name: 'Send' })).toBeDisabled()
  await checkA11y(page)
})

When('I send it', async ({ page, notes }) => {
  const subject = await emails(page).getByLabel('Subject').inputValue()
  await emails(page).getByRole('button', { name: 'Send' }).click()
  await landed(page, () => expect(emails(page).locator('.email-subject', { hasText: subject })).toBeVisible())
  notes.keep('subject', subject)
  await checkA11y(page)
})

/** Each line names what the record's copy of the email shows: From, To,
 *  Cc or Bcc, holding these addresses. */
Then("the open record's email {string} shows:", async ({ page, notes }, subject: string, table: DataTable) => {
  const row = emails(page).locator('.email', { has: page.locator('.email-subject', { hasText: notes.text(subject) }) }).first()
  if (await row.locator('.email-open').count() === 0) await row.locator('.email-row').click()
  for (const [line, want] of table.raw().map(([line, cell]) => [line, notes.text(cell)])) {
    const where = { From: row.locator('.email-from'), To: row.locator('.email-row .muted'), Cc: row.locator('.email-cc'), Bcc: row.locator('.email-bcc') }[line]
    expect(where, `a line ${line}`).toBeTruthy()
    if (want === '—') await expect(where!).toHaveCount(0)
    else for (const address of want.split(/,\s*/)) await expect(where!).toContainText(address, { ignoreCase: true })
  }
})

// ---------- what went ----------

const went = (notes: Notes, cell: string) => notes.text(cell).toLowerCase().split(/,\s*/).filter(Boolean).sort()

/** The email as it went, to the first address in To. A line left out is
 *  checked too: nobody, for Cc and Bcc. */
createBdd(mailTest).Then('the email {string} went out as:', async ({ inbox, notes }, subject: string, table: DataTable) => {
  const want = Object.fromEntries(table.raw()) as Record<string, string>
  const letter = await inbox.newestTo(notes.text(want.To.split(',')[0]))
  expect(letter.subject).toBe(notes.text(subject))
  expect(letter.from.toLowerCase()).toBe(notes.text(want.From).toLowerCase())
  expect(letter.to.toLowerCase().split(/,\s*/).sort()).toEqual(went(notes, want.To))
  expect((letter.cc ?? []).map((one) => one.toLowerCase()).sort()).toEqual(went(notes, want.Cc ?? ''))
  expect((letter.bcc ?? []).map((one) => one.toLowerCase()).sort()).toEqual(went(notes, want.Bcc ?? ''))
  // Written in markdown, sent with its words as they read.
  expect(letter.body).toContain('Thank you for coming.')
})
