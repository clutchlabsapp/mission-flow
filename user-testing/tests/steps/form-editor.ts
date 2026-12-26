// Changing a public form in Setup.
import type { Page } from '@playwright/test'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { fromMenu, landed, settled } from '../../lib/ui/basics.ts'

const questions = (page: Page) => page.locator('.question')

async function edit(page: Page, form: string) {
  await fromMenu(page, 'Forms')
  await page.getByRole('main').getByRole('link', { name: form, exact: true }).click()
  await expect(page.getByRole('heading', { level: 1, name: form })).toBeVisible()
  await expect(questions(page).first()).toBeVisible()
  await settled(page)
}

async function save(page: Page) {
  await page.locator('.page-header').getByRole('button', { name: 'Save', exact: true }).click()
  await landed(page, () => expect(page.locator('.alert-success', { hasText: 'Saved.' })).toBeVisible())
}

When('I add the question {string} to the {string} form, with the choices {string}', async ({ page, model }, question: string, form: string, choices: string) => {
  await edit(page, form)
  await expect(questions(page)).toHaveCount(model.form(form).questions.length)
  await page.getByRole('button', { name: 'Add a question' }).first().click()
  const added = questions(page).last()
  await added.locator('input[id$="-label"]').first().fill(question)
  await added.locator('select[id$="-type"]').first().selectOption({ label: 'Pick one' })
  const box = added.locator('input[id$="-choices"]').first()
  await box.fill(choices)
  await box.blur()
  await settled(page)
  await save(page)
})

When('I remove the last question from the {string} form', async ({ page, model }, form: string) => {
  const { length } = model.form(form).questions
  await edit(page, form)
  await expect(questions(page)).toHaveCount(length + 1)
  await questions(page).last().getByRole('button', { name: 'Remove', exact: true }).last().click()
  await expect(questions(page)).toHaveCount(length)
  await save(page)
})

When('I give the question {string} of the {string} form a default value', async ({ page, model }, question: string, form: string) => {
  await edit(page, form)
  const index = model.form(form).questions.findIndex((q) => q.label === question)
  await questions(page).nth(index).getByLabel('Default', { exact: true }).selectOption({ label: 'Value' })
})

Then("the form isn't saved", async ({ page }) => {
  await page.waitForLoadState('networkidle')
  await expect(page.locator('.alert-success')).toHaveCount(0)
})

Then('the form is saved', ({ page }) => expect(page.locator('.alert-success')).toBeVisible())
