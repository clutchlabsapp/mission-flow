// An API token, made in Setup and used by another tool.
import type { APIRequest } from '@playwright/test'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { fromMenu, landed, settled } from '../../lib/ui/basics.ts'

/** What a tool gets back for an address: only the token, no sign-in. */
async function ask(request: APIRequest, baseURL: string | undefined, token: string, path: string) {
  const tool = await request.newContext({ baseURL, extraHTTPHeaders: { Authorization: `Bearer ${token}` } })
  const answer = await tool.get(path)
  const out = { status: answer.status(), body: await answer.text() }
  await tool.dispose()
  return out
}

When(/^I create a new API token, "([^"]+)", that acts as (the [a-z ]+) until (.+)$/, async ({ page, notes, model }, said: string, who: string, until: string) => {
  notes.keep('tokenName', notes.text(said))
  await fromMenu(page, 'API Tokens')
  await page.getByRole('button', { name: 'New Token' }).click()
  await page.locator('#token-name').fill(notes.text(said))
  const person = (await page.locator('#token-acts-as option').allInnerTexts()).find((t) => t.includes(model.staff(who).email))!
  await page.locator('#token-acts-as').selectOption({ label: person.trim() })
  await page.locator('#token-expires').fill(notes.value(until))
  await settled(page)
  await page.getByRole('button', { name: 'Create token' }).click()
})

Then('the token is shown once, and never again', async ({ page, notes }) => {
  const name = notes.text('{tokenName}')
  const shown = page.getByLabel(`The token “${name}”`)
  await landed(page, () => expect(shown).toBeVisible())
  const token = await shown.inputValue()
  expect(token).toMatch(/^mf_\S{20,}$/)
  notes.keep('token', token)
  await settled(page)
  await page.getByRole('button', { name: 'Done' }).click()
  await expect(shown).toHaveCount(0)
  await expect(page.locator('tbody tr', { hasText: name })).toHaveCount(1)
  await expect(page.locator('body')).not.toContainText(token)
})

Then('the tool can read youth profiles, such as {string}', async ({ playwright, baseURL, notes }, name: string) => {
  const { status, body } = await ask(playwright.request, baseURL, notes.text('{token}'), '/api/records/youthProfile')
  expect(status).toBe(200)
  expect(body).toContain(name)
})

Then(/^(the tool|a tool with the wrong token) gets the answer (\d+) from "([^"]+)"$/, async ({ playwright, baseURL, notes }, tool: string, status: string, path: string) => {
  const token = notes.text('{token}') + (tool === 'the tool' ? '' : 'x')
  expect((await ask(playwright.request, baseURL, token, path)).status).toBe(Number(status))
})

When(/^I (add|clear) the tick that makes the token active$/, async ({ page, notes }, change: string) => {
  const saving = page.waitForResponse((r) => r.request().method() === 'PATCH')
  await page.getByLabel(`${notes.text('{tokenName}')} is active`).setChecked(change === 'add')
  expect((await saving).ok()).toBe(true)
})

When('I remove the token with {string}', async ({ page, notes }, button: string) => {
  const row = page.locator('tbody tr', { hasText: notes.text('{tokenName}') })
  page.once('dialog', (d) => d.accept())
  await row.getByRole('button', { name: button }).click()
  await expect(row).toHaveCount(0)
})
