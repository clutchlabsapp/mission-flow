// The buttons above a markdown box: here, an email's message.
import { type Page } from '@playwright/test'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { landed } from '../../lib/ui/basics.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'

const emails = (page: Page) => page.locator('.card', { has: page.locator('.section-title', { hasText: /^Emails/ }) })
const message = (page: Page) => emails(page).getByRole('textbox', { name: /^Message\b/ })
const toolbar = (page: Page) => emails(page).getByRole('toolbar', { name: 'Formatting' })
/** Written in a feature, \n is a new line. */
const lines = (said: string) => said.replace(/\\n/g, '\n')

When('I start an email from the open record', async ({ page }) => {
  await emails(page).getByRole('button', { name: 'Write an email' }).click()
  await expect(toolbar(page)).toBeVisible()
  await checkA11y(page)
})

When('I type {string} in the message', async ({ page }, text: string) => {
  await message(page).fill(lines(text))
})

When('I type {string} at the end of the message', async ({ page }, text: string) => {
  await message(page).focus()
  await message(page).press('ControlOrMeta+End')
  // Typed as a person does, a line at a time, so the box sees each key.
  for (const [i, line] of lines(text).split('\n').entries()) {
    if (i) await message(page).press('Enter')
    if (line) await message(page).pressSequentially(line)
  }
})

When('I type {string} where the cursor is', async ({ page }, text: string) => {
  await page.keyboard.type(text)
})

/** Selects words in the message as dragging over them would. */
async function select(page: Page, words: string) {
  const at = (await message(page).inputValue()).indexOf(words)
  expect(at, `the message has "${words}"`).toBeGreaterThanOrEqual(0)
  await message(page).evaluate((box: HTMLTextAreaElement, [from, to]) => { box.focus(); box.setSelectionRange(from, to) }, [at, at + words.length])
}

When('I select {string} in the message and click {string}', async ({ page }, words: string, button: string) => {
  await select(page, lines(words))
  await toolbar(page).getByRole('button', { name: button, exact: true }).click()
})

When('I click {string} above the message', async ({ page }, button: string) => {
  await toolbar(page).getByRole('button', { name: button, exact: true }).click()
})

/** The message's words, and what is selected in them. */
const state = (page: Page) => message(page).evaluate((box: HTMLTextAreaElement) =>
  ({ text: box.value, selected: box.value.slice(box.selectionStart, box.selectionEnd), at: box.selectionStart, focused: document.activeElement === box }))

Then('the message reads {string}, with {string} selected', async ({ page }, text: string, selected: string) => {
  await expect.poll(() => state(page).then((s) => s.text)).toBe(lines(text))
  const now = await state(page)
  expect(now.selected).toBe(lines(selected))
  // The cursor is back in the box, so typing carries on there.
  expect(now.focused).toBe(true)
})

Then('the message reads {string}, with the cursor where the address goes', async ({ page }, text: string) => {
  await expect.poll(() => state(page).then((s) => s.text)).toBe(lines(text))
  const now = await state(page)
  expect(now.selected).toBe('')
  expect(now.text.slice(now.at - 2, now.at + 1)).toBe('](' + ')')
  expect(now.focused).toBe(true)
})

Then('the preview shows {string} in bold, {string} linking to {string}, and a list of {string} and {string}',
  async ({ page }, bold: string, linked: string, address: string, first: string, second: string) => {
    const preview = emails(page).locator('.preview')
    await expect(preview.locator('strong', { hasText: bold })).toBeVisible()
    await expect(preview.getByRole('link', { name: linked })).toHaveAttribute('href', address)
    await expect(preview.locator('li')).toHaveText([first, second])
  })

When('I send the email with the subject {string}', async ({ page, notes }, subject: string) => {
  await emails(page).getByLabel('Subject').fill(notes.text(subject))
  await emails(page).getByRole('button', { name: 'Send' }).click()
})

Then('the email {string} is listed on the open record', async ({ page, notes }, subject: string) => {
  await landed(page, () => expect(emails(page).locator('.email-subject', { hasText: notes.text(subject) })).toBeVisible())
})
